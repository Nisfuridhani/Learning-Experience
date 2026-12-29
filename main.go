package main

import (
	"fmt"
	"log"

	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

func main() {
	fmt.Println("=== Nusantara Chain (NST) - Tahap 1: Wallet ===")

	w, err := wallet.NewWallet()
	if err != nil {
		log.Fatal("Gagal membuat dompet:", err)
	}

	fmt.Println("Alamat Dompet (Address) :", w.Address)
	fmt.Println("Kunci Publik (Public)   :", w.PublicKey[:32]+"...")
	fmt.Println("Kunci Privat (Private)  :", w.PrivateKey[:6]+"..."+w.PrivateKey[len(w.PrivateKey)-6:][:6]+"..."+w.PrivateKey[:6]+"..."+w.PrivateKey[len(w.PrivateKey)-6:][len(w.PrivateKey[:6]+"..."+w.PrivateKey[len(w.PrivateKey)-6:])-6:])

	err = w.SaveToFile("genesis.wallet")
	if err != nil {
		log.Fatal("Gagal menyimpan dompet:", err)
	}

	fmt.Println("\n[SUKSES] Dompet tersimpan aman di 'genesis.wallet' (tidak akan di-push ke GitHub).")
}
