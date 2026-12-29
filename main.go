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
	NodeKeystore = "node_founder.keystore"
)

var (
	bc           *blockchain.Blockchain
	nodeWallet   *wallet.Wallet
	nodePassword string
)

func main() {
	if _, err := os.Stat(NodeKeystore); os.IsNotExist(err) {
		fmt.Println("=== Nusantara Chain: Inisialisasi Fair Launch (0 Pre-mine) ===")
		nodePassword = readHiddenPassword("Buat Password Dompet Penambang/Validator (min. 6 karakter)")
		w, _ := wallet.NewWallet()
		w.SaveEncrypted(NodeKeystore, nodePassword)
		nodeWallet = w

		bc = blockchain.NewFairLaunchBlockchain()
		bc.SaveToFile(DataFile)
		fmt.Printf("\n[OK] Blok #0 tercipta dengan 0 NST. Alamat Anda: %s\n", nodeWallet.Address)
		fmt.Println("[INFO] Jaringan dimulai pada ERA PoW. Tambang hingga 100.000 NST untuk membuka Era Staking (PoS)!")
	} else {
		nodePassword = readHiddenPassword("Masukkan Password Dompet Node")
		w, err := wallet.LoadEncrypted(NodeKeystore, nodePassword)
		if err != nil {
			log.Fatal(err)
		}
		nodeWallet = w
		bc, err = blockchain.LoadBlockchainFromFile(DataFile)
		if os.IsNotExist(err) {
			bc = blockchain.NewFairLaunchBlockchain()
			if err := bc.SaveToFile(DataFile); err != nil {
				log.Fatal(err)
			}
			fmt.Println("[OK] chain_data.json baru dibuat dari genesis v2 (0 NST, era PoW).")
		} else if err != nil {
			log.Fatal(err)
		}
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "web/dashboard.html")
	})

	http.HandleFunc("/wallet/new", func(w http.ResponseWriter, r *http.Request) {
		pass := r.URL.Query().Get("password")
		if len(pass) < 6 {
			http.Error(w, "Password dompet baru minimal 6 karakter!", http.StatusBadRequest)
			return
		}
		newW, _ := wallet.NewWallet()
		encKey, _ := wallet.EncryptPrivateKey(newW.PrivateKey, pass)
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
			"valid":             bc.IsChainValid(),
			"length":            len(bc.Chain),
			"consensus_mode":    bc.CurrentConsensusMode(),
			"total_circulating": bc.TotalCirculating,
			"transition_target": blockchain.PoWTransitionSupply,
			"max_supply":        int64(blockchain.MaxSupply),
			"chain":             bc.Chain,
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
			"address":           addr,
			"active_balance":    bc.Balances[addr],
			"staked_balance":    staked,
			"est_apr_reward":    bc.CalculateStakeReward(addr, time.Now().Unix()),
			"consensus_mode":    bc.CurrentConsensusMode(),
			"total_circulating": bc.TotalCirculating,
			"tokens":            tokenHoldings,
		})
	})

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
			privHex, err := wallet.DecryptPrivateKey(req.EncryptedKey, req.Password)
			if err != nil {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}
			senderWallet, _ = wallet.WalletFromPrivateKey(privHex)
		} else {
			if req.Password != nodePassword {
				http.Error(w, "Password dompet salah!", http.StatusUnauthorized)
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

		nonce := bc.NextNonce(senderWallet.Address)
		payload := blockchain.TransactionPayload(senderWallet.Address, req.To, req.Amount, req.Type, nonce, req.ContractAddress, req.TokenName, req.TokenSymbol)
		sig, _ := senderWallet.SignData(payload)

		_, err := bc.AddTransaction(senderWallet.Address, req.To, req.Amount, req.Type, senderWallet.PublicKey, sig, req.ContractAddress, req.TokenName, req.TokenSymbol, nonce)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Auto-Mine otomatis di Era PoS agar transaksi langsung dikonfirmasi 1 klik
		msg := "Transaksi masuk ke Mempool!"
		if bc.CurrentConsensusMode() == "PoS" {
			if block, errMine := bc.MineOrValidateBlock(nodeWallet.Address); errMine == nil {
				msg = fmt.Sprintf("Transaksi SUKSES & langsung sah di Blok #%d!", block.Index)
			}
		}
		bc.SaveToFile(DataFile)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "success",
			"message": msg,
		})
	})

	http.HandleFunc("/mine", func(w http.ResponseWriter, r *http.Request) {
		prevMode := bc.CurrentConsensusMode()
		block, err := bc.MineOrValidateBlock(nodeWallet.Address)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		bc.SaveToFile(DataFile)
		newMode := bc.CurrentConsensusMode()

		msg := fmt.Sprintf("Blok #%d (%s) berhasil dicetak!", block.Index, block.Consensus)
		if prevMode == "PoW" && newMode == "PoS" {
			msg = "THE MERGE TERCAPAI! Target 100.000 NST terpenuhi. PoW dihentikan permanen -> Beralih ke Proof of Stake (PoS)!"
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "success",
			"message": msg,
			"mode":    newMode,
			"block":   block,
		})
	})

	fmt.Println("=== Nusantara Chain (NST) Hybrid PoW -> PoS Aktif ===")
	fmt.Println("Buka di Browser HP: http://localhost:8081")
	log.Fatal(http.ListenAndServe("127.0.0.1:8081", nil))
}
