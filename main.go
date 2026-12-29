package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Nisfuridhani/Learning-Experience/blockchain"
	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

func main() {
	fmt.Println("=== Nusantara Chain (NST) - Tahap 5.5: APR 12% & Lock-up 7 Hari ===")

	genesisWallet, err := wallet.LoadFromFile("genesis.wallet")
	if err != nil {
		log.Fatal("Gagal memuat genesis.wallet:", err)
	}

	validatorWallet, _ := wallet.NewWallet()
	bc := blockchain.NewBlockchain(genesisWallet.Address)

	// Genesis stake awal agar bisa validasi blok
	bc.Stakes[genesisWallet.Address] = &blockchain.StakeInfo{
		Amount:    100,
		StartTime: time.Now().Unix() - blockchain.MinStakeDuration,
	}
	bc.Balances[genesisWallet.Address] -= 100

	// 1. Kirim 1.000 NST ke Validator Baru
	p1 := blockchain.TransactionPayload(genesisWallet.Address, validatorWallet.Address, 1000, "TRANSFER")
	s1, _ := genesisWallet.SignData(p1)
	bc.AddTransaction(genesisWallet.Address, validatorWallet.Address, 1000, "TRANSFER", genesisWallet.PublicKey, s1)
	bc.CreateNewBlock(genesisWallet.Address)

	// 2. Validator mengunci (STAKE) 1.000 NST
	pStake := blockchain.TransactionPayload(validatorWallet.Address, validatorWallet.Address, 1000, "STAKE")
	sStake, _ := validatorWallet.SignData(pStake)
	bc.AddTransaction(validatorWallet.Address, validatorWallet.Address, 1000, "STAKE", validatorWallet.PublicKey, sStake)
	bc.CreateNewBlock(genesisWallet.Address)
	fmt.Println("[STAKE] Validator mengunci 1.000 NST (APR 12%/tahun, Lock-up minimal 7 hari).")

	// 3. Uji Coba UNSTAKE Dini (Harus ditolak karena belum 7 hari)
	pUnstake := blockchain.TransactionPayload(validatorWallet.Address, validatorWallet.Address, 1000, "UNSTAKE")
	sUnstake, _ := validatorWallet.SignData(pUnstake)
	err = bc.AddTransaction(validatorWallet.Address, validatorWallet.Address, 1000, "UNSTAKE", validatorWallet.PublicKey, sUnstake)
	if err != nil {
		fmt.Printf("[DITOLAK] %v\n", err)
	}

	// 4. Simulasi Waktu Berlalu 1 Tahun (365 Hari)
	fmt.Println("\n[SIMULASI] Mempercepat waktu stake menjadi 1 tahun (365 hari)...")
	bc.Stakes[validatorWallet.Address].StartTime -= blockchain.SecondsInYear

	estimasiBunga := bc.CalculateStakeReward(validatorWallet.Address, time.Now().Unix())
	fmt.Printf("Estimasi Bunga APR 12%% selama 1 tahun dari 1.000 NST: +%d NST\n", estimasiBunga)

	// 5. Lakukan UNSTAKE setelah 1 tahun
	err = bc.AddTransaction(validatorWallet.Address, validatorWallet.Address, 1000, "UNSTAKE", validatorWallet.PublicKey, sUnstake)
	if err != nil {
		log.Fatal(err)
	}
	bc.CreateNewBlock(genesisWallet.Address)

	fmt.Printf("\nSaldo Akhir Validator (Pokok 1.000 + Bunga 120): %d NST\n", bc.Balances[validatorWallet.Address])
	fmt.Printf("Status Chain: %v\n", bc.IsChainValid())
}
