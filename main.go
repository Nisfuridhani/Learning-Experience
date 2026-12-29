package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Nisfuridhani/Learning-Experience/blockchain"
	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

const DataFile = "chain_data.json"

var (
	bc         *blockchain.Blockchain
	nodeWallet *wallet.Wallet
)

func main() {
	var err error
	nodeWallet, err = wallet.LoadFromFile("genesis.wallet")
	if err != nil {
		log.Fatal("Gagal memuat genesis.wallet:", err)
	}

	// Muat data blockchain dari file jika sudah ada, jika belum buat baru
	bc, err = blockchain.LoadBlockchainFromFile(DataFile)
	if err != nil {
		fmt.Println("[INIT] Membuat database blockchain baru...")
		bc = blockchain.NewBlockchain(nodeWallet.Address)
		// Staking awal 100 NST agar node siap memvalidasi blok
		bc.Stakes[nodeWallet.Address] = &blockchain.StakeInfo{
			Amount:    100,
			StartTime: time.Now().Unix() - blockchain.MinStakeDuration,
		}
		bc.Balances[nodeWallet.Address] -= 100
		bc.SaveToFile(DataFile)
	} else {
		fmt.Printf("[LOADED] Berhasil memuat %d blok dari %s\n", len(bc.Chain), DataFile)
	}

	// Endpoint 1: Lihat seluruh rantai blok
	http.HandleFunc("/chain", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"valid":  bc.IsChainValid(),
			"length": len(bc.Chain),
			"chain":  bc.Chain,
		})
	})

	// Endpoint 2: Cek saldo aktif & stake berdasarkan address
	http.HandleFunc("/balance", func(w http.ResponseWriter, r *http.Request) {
		addr := r.URL.Query().Get("address")
		if addr == "" {
			addr = nodeWallet.Address
		}
		var staked int64 = 0
		if info, ok := bc.Stakes[addr]; ok {
			staked = info.Amount
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"address":        addr,
			"active_balance": bc.Balances[addr],
			"staked_balance": staked,
			"est_apr_reward": bc.CalculateStakeReward(addr, time.Now().Unix()),
		})
	})

	// Endpoint 3: Kirim transaksi (TRANSFER / STAKE / UNSTAKE) dari node wallet
	http.HandleFunc("/tx/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Gunakan metode POST", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			To     string `json:"to"`
			Amount int64  `json:"amount"`
			Type   string `json:"type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
			return
		}
		if req.Type == "" {
			req.Type = "TRANSFER"
		}
		if req.To == "" {
			req.To = nodeWallet.Address
		}

		payload := blockchain.TransactionPayload(nodeWallet.Address, req.To, req.Amount, req.Type)
		sig, err := nodeWallet.SignData(payload)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		err = bc.AddTransaction(nodeWallet.Address, req.To, req.Amount, req.Type, nodeWallet.PublicKey, sig)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		bc.SaveToFile(DataFile)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "success",
			"message": "Transaksi masuk ke Mempool. Panggil /mine untuk memvalidasi blok.",
		})
	})

	// Endpoint 4: Validasi transaksi tertunda menjadi Blok Baru
	http.HandleFunc("/mine", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Gunakan metode POST", http.StatusMethodNotAllowed)
			return
		}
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

	fmt.Println("=== Nusantara Chain (NST) Local Node Aktif ===")
	fmt.Printf("Validator Node : %s\n", nodeWallet.Address)
	fmt.Println("Akses Lokal    : http://localhost:8080/chain")
	fmt.Println("Cek Saldo      : http://localhost:8080/balance")
	fmt.Println("Tekan CTRL+C untuk menghentikan server.")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
