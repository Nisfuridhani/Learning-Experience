package main

import (
	"fmt"
	"log"

	"github.com/Nisfuridhani/Learning-Experience/blockchain"
	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

func main() {
	fmt.Println("=== Nusantara Chain (NST) - Tahap 5: Proof of Stake & Reward ===")

	genesisWallet, err := wallet.LoadFromFile("genesis.wallet")
	if err != nil {
		log.Fatal("Gagal memuat genesis.wallet:", err)
	}

	validatorWallet, _ := wallet.NewWallet()
	userB, _ := wallet.NewWallet()

	bc := blockchain.NewBlockchain(genesisWallet.Address)

	// Agar Genesis bisa memvalidasi Blok #1, Genesis melakukan staking awal
	bc.StakedBalances[genesisWallet.Address] = 100
	bc.Balances[genesisWallet.Address] -= 100

	// 1. Genesis kirim 500 NST ke calon validator baru & kunci 50 NST sebagai Stake
	p1 := blockchain.TransactionPayload(genesisWallet.Address, validatorWallet.Address, 500, "TRANSFER")
	s1, _ := genesisWallet.SignData(p1)
	bc.AddTransaction(genesisWallet.Address, validatorWallet.Address, 500, "TRANSFER", genesisWallet.PublicKey, s1)

	_, err = bc.CreateNewBlock(genesisWallet.Address)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("[BLOK #1] Genesis mengirim 500 NST ke Validator Baru.")

	// 2. Validator Baru mengunci (STAKE) 50 NST
	pStake := blockchain.TransactionPayload(validatorWallet.Address, validatorWallet.Address, 50, "STAKE")
	sStake, _ := validatorWallet.SignData(pStake)
	bc.AddTransaction(validatorWallet.Address, validatorWallet.Address, 50, "STAKE", validatorWallet.PublicKey, sStake)

	_, err = bc.CreateNewBlock(genesisWallet.Address)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("[BLOK #2] Validator Baru mengunci 50 NST untuk menjadi validator sah.")

	// 3. Validator Baru memproses transaksi User dan memvalidasi Blok #3 sendiri!
	pTx := blockchain.TransactionPayload(validatorWallet.Address, userB.Address, 20, "TRANSFER")
	sTx, _ := validatorWallet.SignData(pTx)
	bc.AddTransaction(validatorWallet.Address, userB.Address, 20, "TRANSFER", validatorWallet.PublicKey, sTx)

	_, err = bc.CreateNewBlock(validatorWallet.Address)
	if err != nil {
		log.Fatal("Gagal validasi blok oleh validator baru:", err)
	}
	fmt.Println("[BLOK #3] Validator Baru berhasil memvalidasi blok & mendapat Reward +5 NST!")

	// 4. Tampilkan Ringkasan Saldo Aktif & Saldo Staking
	fmt.Printf("\n--- Ringkasan Validator Baru (%s) ---\n", validatorWallet.Address[:12]+"...")
	fmt.Printf("Saldo Aktif  : %d NST (500 - 50 stake - 20 transfer + 5 reward)\n", bc.Balances[validatorWallet.Address])
	fmt.Printf("Saldo Staked : %d NST\n", bc.StakedBalances[validatorWallet.Address])
	fmt.Printf("Status Chain : %v\n", bc.IsChainValid())
}
