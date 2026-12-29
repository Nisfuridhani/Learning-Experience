package main

import (
	"fmt"
	"log"

	"github.com/Nisfuridhani/Learning-Experience/blockchain"
	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

func main() {
	fmt.Println("=== Nusantara Chain (NST) - Tahap 3: Transaksi & Blok Baru ===")

	genesisWallet, err := wallet.LoadFromFile("genesis.wallet")
	if err != nil {
		log.Fatal("Gagal memuat genesis.wallet:", err)
	}

	userWallet, err := wallet.NewWallet()
	if err != nil {
		log.Fatal("Gagal membuat dompet user:", err)
	}

	bc := blockchain.NewBlockchain(genesisWallet.Address)

	fmt.Printf("\nMengirim 500 NST dari %s ke %s...\n", genesisWallet.Address, userWallet.Address)
	err = bc.AddTransaction(genesisWallet.Address, userWallet.Address, 500, "TRANSFER")
	if err != nil {
		log.Fatal("Transaksi gagal:", err)
	}

	_, err = bc.CreateNewBlock(genesisWallet.Address)
	if err != nil {
		log.Fatal("Gagal membuat blok baru:", err)
	}

	fmt.Printf("\nSaldo Akhir Genesis : %d NST\n", bc.Balances[genesisWallet.Address])
	fmt.Printf("Saldo Akhir User    : %d NST\n", bc.Balances[userWallet.Address])
	fmt.Println("\n--- Seluruh Rantai Nusantara Chain ---")
	fmt.Println(bc.ToJSON())
}
