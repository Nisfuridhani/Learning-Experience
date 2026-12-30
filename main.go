package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Nisfuridhani/Learning-Experience/blockchain"
	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

var (
	DataFile     = envOr("DATA_FILE", "chain_data.json")
	NodeKeystore = envOr("KEYSTORE", "node_founder.keystore")
	BindAddr     = envOr("BIND", "127.0.0.1:8081")
)

var (
	bcMu         sync.Mutex
	bc           *blockchain.Blockchain
	nodeWallet   *wallet.Wallet
	nodePassword string
)

// syncFromPeers menarik /chain dari peer dan mengadopsinya
// jika lebih panjang dan valid. Peer dari env PEERS,
// pisahkan koma, contoh: PEERS=http://192.168.1.5:8081

// broadcastTx meneruskan transaksi bertanda tangan ke /tx/submit peer,
// supaya node validator bisa memasukkannya ke blok.
func broadcastTx(tx blockchain.Transaction) bool {
	peers := os.Getenv("PEERS")
	if peers == "" {
		return false
	}
	body, _ := json.Marshal(tx)
	ok := false
	client := &http.Client{Timeout: 10 * time.Second}
	for _, p := range strings.Split(peers, ",") {
		resp, err := client.Post(strings.TrimSpace(p)+"/tx/submit", "application/json", bytes.NewReader(body))
		if err != nil {
			log.Printf("gossip ke %s gagal: %v", p, err)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			ok = true
		} else {
			log.Printf("gossip ke %s ditolak: %s", p, resp.Status)
		}
	}
	return ok
}

func syncFromPeers() {
	peers := os.Getenv("PEERS")
	if peers == "" {
		return
	}
	client := &http.Client{Timeout: 10 * time.Second}
	for {
		bcMu.Lock()
		ready := bc != nil
		bcMu.Unlock()
		if !ready {
			time.Sleep(2 * time.Second)
			continue
		}
		for _, peer := range strings.Split(peers, ",") {
			peer = strings.TrimSpace(peer)
			resp, err := client.Get(peer + "/chain")
			if err != nil {
				log.Println("[sync] peer tidak terjangkau:", peer, err)
				continue
			}
			var payload struct {
				Chain []blockchain.Block `json:"chain"`
			}
			err = json.NewDecoder(resp.Body).Decode(&payload)
			resp.Body.Close()
			if err != nil {
				log.Println("[sync] respons peer rusak:", peer, err)
				continue
			}
			bcMu.Lock()
			if bc.TryAdoptChain(payload.Chain) {
				bc.SaveToFile(DataFile)
				log.Printf("[sync] rantai diadopsi dari %s: %d blok, suplai %d", peer, len(bc.Chain), bc.TotalCirculating)
			}
			bcMu.Unlock()
		}
		time.Sleep(15 * time.Second)
	}
}

func main() {
	go syncFromPeers()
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
		bcMu.Lock()
		defer bcMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(bc.Contracts)
	})

	http.HandleFunc("/chain", func(w http.ResponseWriter, r *http.Request) {
		bcMu.Lock()
		defer bcMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"valid":             bc.IsChainValid(),
			"length":            len(bc.Chain),
			"consensus_mode":    bc.CurrentConsensusMode(),
			"total_circulating": bc.TotalCirculating,
			"transition_target": int64(blockchain.PoWTransitionSupply),
			"max_supply":        int64(blockchain.MaxSupply),
			"chain":             bc.Chain,
		})
	})

	http.HandleFunc("/balance", func(w http.ResponseWriter, r *http.Request) {
		bcMu.Lock()
		defer bcMu.Unlock()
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
		bcMu.Lock()
		defer bcMu.Unlock()
		var req struct {
			Password        string `json:"password"`
			EncryptedKey    string `json:"encrypted_key"`
			To              string `json:"to"`
			Amount          int64  `json:"amount"`
			Type            string `json:"type"`
			ContractAddress string `json:"contract_address"`
			TokenName       string `json:"token_name"`
			TokenSymbol     string `json:"token_symbol"`
			MinOut          int64  `json:"min_out"`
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
		payload := blockchain.TransactionPayload(senderWallet.Address, req.To, req.Amount, req.Type, nonce, req.ContractAddress, req.TokenName, req.TokenSymbol, req.MinOut)
		sig, _ := senderWallet.SignData(payload)

	tx, err := bc.AddTransaction(senderWallet.Address, req.To, req.Amount, req.Type, senderWallet.PublicKey, sig, req.ContractAddress, req.TokenName, req.TokenSymbol, nonce, req.MinOut)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Auto-Mine otomatis di Era PoS agar transaksi langsung dikonfirmasi 1 klik
		msg := "Transaksi masuk ke Mempool"
		mined := false
		if bc.CurrentConsensusMode() == "PoS" {
			if block, errMine := bc.MineOrValidateBlock(nodeWallet.Address); errMine == nil {
				msg = fmt.Sprintf("Transaksi SUKSES & langsung sah di Blok #%d!", block.Index)
				mined = true
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
		bc.SaveToFile(DataFile)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "success",
			"message": msg,
		})
	})

	http.HandleFunc("/nonce", func(w http.ResponseWriter, r *http.Request) {
		addr := r.URL.Query().Get("address")
		bcMu.Lock()
		defer bcMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"address": addr, "nonce": bc.NextNonce(addr), "chain_id": blockchain.ChainID,
		})
	})

	http.HandleFunc("/tx/submit", func(w http.ResponseWriter, r *http.Request) {
		bcMu.Lock()
		defer bcMu.Unlock()
		var req struct {
			From            string `json:"from"`
			To              string `json:"to"`
			Amount          int64  `json:"amount"`
			Type            string `json:"type"`
			Nonce           int64  `json:"nonce"`
			PublicKey       string `json:"public_key"`
			Signature       string `json:"signature"`
			ContractAddress string `json:"contract_address"`
			TokenName       string `json:"token_name"`
			TokenSymbol     string `json:"token_symbol"`
			MinOut          int64  `json:"min_out"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "JSON tidak valid", http.StatusBadRequest)
			return
		}
		if req.Type == "" {
			req.Type = "TRANSFER"
		}
		if req.To == "" {
			req.To = req.From
		}
		tx, err := bc.AddTransaction(req.From, req.To, req.Amount, req.Type, req.PublicKey, req.Signature, req.ContractAddress, req.TokenName, req.TokenSymbol, req.Nonce, req.MinOut)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		msg := "Transaksi masuk ke Mempool"
		mined := false
		if bc.CurrentConsensusMode() == "PoS" {
			if block, errMine := bc.MineOrValidateBlock(nodeWallet.Address); errMine == nil {
				msg = fmt.Sprintf("Transaksi SUKSES & langsung sah di Blok #%d!", block.Index)
				mined = true
			} else {
				log.Printf("auto-mine lokal gagal: %v", errMine)
			}
		}
		if !mined && broadcastTx(tx) {
			msg = "Transaksi diteruskan ke peer validator"
		}
		bc.SaveToFile(DataFile)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": msg})
	})

	http.HandleFunc("/mine", func(w http.ResponseWriter, r *http.Request) {
		bcMu.Lock()
		defer bcMu.Unlock()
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
	log.Fatal(http.ListenAndServe(BindAddr, nil))
}
