package main

import (
	"fmt"
	"log"

	"github.com/Nisfuridhani/Learning-Experience/blockchain"
	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

func main() {
	fmt.Println("=== Nusantara Chain (NST) - Tahap 2: Genesis Block ===")

	// Memuat dompet Genesis yang sudah dibuat di Tahap 1
	w, err := wallet.LoadFromFile("genesis.wallet")
	if err != nil {
		log.Fatal("Gagal memuat genesis.wallet:", err)
	}

	// Membuat jaringan & Genesis Block
	bc := blockchain.NewBlockchain(w.Address)

	fmt.Printf("Max Suplai      : %d NST\n", blockchain.MaxSupply)
	fmt.Printf("Minimal Stake   : %d NST\n", blockchain.MinStake)
	fmt.Printf("Dompet Genesis  : %s\n", w.Address)
	fmt.Printf("Saldo Genesis   : %d NST\n\n", bc.Balances[w.Address])
	fmt.Println("--- Detail Genesis Block (Blok #0) ---")
	fmt.Println(bc.ToJSON())
}
