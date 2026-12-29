package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Nisfuridhani/Learning-Experience/blockchain"
	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

const (
	DataFile     = "chain_data.json"
	KeystoreFile = "genesis.keystore"
)

var (
	bc           *blockchain.Blockchain
	nodeWallet   *wallet.Wallet
	nodePassword string
)

func main() {
	// Hapus file wallet lama yang tidak terenkripsi jika masih ada
	os.Remove("genesis.wallet")

	if _, err := os.Stat(KeystoreFile); os.IsNotExist(err) {
		fmt.Println("=== Buat Password Baru untuk Dompet Genesis ===")
		fmt.Print("Masukkan Password (minimal 6 karakter): ")
		fmt.Scanln(&nodePassword)

		newW, err := wallet.NewWallet()
		if err != nil {
			log.Fatal(err)
		}
		if err := newW.SaveEncrypted(KeystoreFile, nodePassword); err != nil {
			log.Fatal("Gagal mengenkripsi dompet:", err)
		}
		nodeWallet = newW
		// Reset chain_data.json agar selaras dengan alamat Genesis baru yang aman
		os.Remove(DataFile)
		fmt.Println("[AMAN] Dompet Genesis baru berhasil dibuat & dienkripsi AES-256!")
	} else {
		fmt.Print("Masukkan Password Dompet Genesis untuk membuka node: ")
		fmt.Scanln(&nodePassword)
		w, err := wallet.LoadEncrypted(KeystoreFile, nodePassword)
		if err != nil {
			log.Fatal(err)
		}
		nodeWallet = w
		fmt.Println("[OK] Dompet berhasil dibuka!")
	}

	var err error
	bc, err = blockchain.LoadBlockchainFromFile(DataFile)
	if err != nil {
		bc = blockchain.NewBlockchain(nodeWallet.Address)
		bc.Stakes[nodeWallet.Address] = &blockchain.StakeInfo{
			Amount:    100,
			StartTime: time.Now().Unix() - blockchain.MinStakeDuration,
		}
		bc.Balances[nodeWallet.Address] -= 100
		bc.SaveToFile(DataFile)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "web/index.html")
	})

	// Generate dompet baru terenkripsi dengan password
	http.HandleFunc("/wallet/new", func(w http.ResponseWriter, r *http.Request) {
		pass := r.URL.Query().Get("password")
		if len(pass) < 6 {
			http.Error(w, "Password dompet baru minimal 6 karakter!", http.StatusBadRequest)
			return
		}
		newW, _ := wallet.NewWallet()
		encKey, err := wallet.EncryptPrivateKey(newW.PrivateKey, pass)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"address":       newW.Address,
			"public_key":    newW.PublicKey,
			"encrypted_key": encKey,
		})
	})

	http.HandleFunc("/contracts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(bc.Contracts)
	})

	http.HandleFunc("/chain", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"valid":  bc.IsChainValid(),
			"length": len(bc.Chain),
			"chain":  bc.Chain,
		})
	})

	http.HandleFunc("/balance", func(w http.ResponseWriter, r *http.Request) {
		addr := r.URL.Query().Get("address")
		if addr == "" {
			addr = nodeWallet.Address
		}
		var staked int64 = 0
		if info, ok := bc.Stakes[addr]; ok {
			staked = info.Amount
		}
		tokenHoldings := []map[string]interface{}{}
		for _, c := range bc.Contracts {
			if bal, ok := c.Balances[addr]; ok && bal > 0 {
				tokenHoldings = append(tokenHoldings, map[string]interface{}{
					"contract_address": c.ContractAddress,
					"name":             c.Name,
					"symbol":           c.Symbol,
					"balance":          bal,
				})
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"address":        addr,
			"active_balance": bc.Balances[addr],
			"staked_balance": staked,
			"est_apr_reward": bc.CalculateStakeReward(addr, time.Now().Unix()),
			"tokens":         tokenHoldings,
		})
	})

	// Transaksi wajib menggunakan Password (bukan menampilkan Private Key)
	http.HandleFunc("/tx/send", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Password        string `json:"password"`
			EncryptedKey    string `json:"encrypted_key"`
			To              string `json:"to"`
			Amount          int64  `json:"amount"`
			Type            string `json:"type"`
			ContractAddress string `json:"contract_address"`
			TokenName       string `json:"token_name"`
			TokenSymbol     string `json:"token_symbol"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "JSON tidak valid", http.StatusBadRequest)
			return
		}

		var senderWallet *wallet.Wallet
		if req.EncryptedKey != "" {
			// Buka dompet user lain menggunakan keystore terenkripsi + passwordnya
			privHex, err := wallet.DecryptPrivateKey(req.EncryptedKey, req.Password)
			if err != nil {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}
			senderWallet, err = wallet.WalletFromPrivateKey(privHex)
			if err != nil {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}
		} else {
			// Verifikasi password untuk dompet node utama
			if req.Password != nodePassword {
				http.Error(w, "Password dompet salah! Transaksi ditolak.", http.StatusUnauthorized)
				return
			}
			senderWallet = nodeWallet
		}

		if req.Type == "" {
			req.Type = "TRANSFER"
		}
		if req.To == "" {
			req.To = senderWallet.Address
		}

		payload := blockchain.TransactionPayload(senderWallet.Address, req.To, req.Amount, req.Type)
		sig, _ := senderWallet.SignData(payload)

		err = bc.AddTransaction(senderWallet.Address, req.To, req.Amount, req.Type, senderWallet.PublicKey, sig, req.ContractAddress, req.TokenName, req.TokenSymbol)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		bc.SaveToFile(DataFile)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "success",
			"message": fmt.Sprintf("Tanda tangan terverifikasi untuk %s... Masuk Mempool!", senderWallet.Address[:12]),
		})
	})

	http.HandleFunc("/mine", func(w http.ResponseWriter, r *http.Request) {
		block, err := bc.CreateNewBlock(nodeWallet.Address)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		bc.SaveToFile(DataFile)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "success",
			"block":  block,
		})
	})

	fmt.Println("=== Nusantara Chain (NST) Mode Aman (Encrypted Keystore) ===")
	fmt.Println("Buka di Browser HP: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
