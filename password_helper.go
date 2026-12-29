package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func readHiddenPassword(prompt string) string {
	// Buat Nonce acak 8-byte untuk sesi autentikasi ini
	nonceBytes := make([]byte, 8)
	rand.Read(nonceBytes)
	nonceHex := hex.EncodeToString(nonceBytes)

	fmt.Printf("%s [Session Nonce: %s]: ", prompt, nonceHex)

	// Matikan tampilan ketikan di terminal (stty -echo)
	cmdOff := exec.Command("stty", "-echo")
	cmdOff.Stdin = os.Stdin
	cmdOff.Run()

	var pass string
	fmt.Scanln(&pass)

	// Nyalakan kembali tampilan terminal (stty echo)
	cmdOn := exec.Command("stty", "echo")
	cmdOn.Stdin = os.Stdin
	cmdOn.Run()

	// Tampilkan mask bintang di layar agar password asli tidak terlihat
	fmt.Println(strings.Repeat("*", len(pass)))
	return pass
}
