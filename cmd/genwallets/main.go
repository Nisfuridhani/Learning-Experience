package main

import (
	"fmt"
	"os"

	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

func main() {
	pass := os.Getenv("WALLET_PASS")
	if pass == "" { panic("WALLET_PASS kosong") }
	names := []string{"node", "user1", "user2"}
	out, _ := os.Create("genesis_addrs.txt")
	defer out.Close()
	for _, n := range names {
		w, err := wallet.NewWallet()
		if err != nil { panic(err) }
		if err := w.SaveEncrypted(n+"_wallet.json", pass); err != nil { panic(err) }
		fmt.Fprintf(out, "%s %s valid=%v\n", n, w.Address, wallet.ValidAddress(w.Address))
		fmt.Println(n, w.Address, "valid=", wallet.ValidAddress(w.Address))
	}
}
