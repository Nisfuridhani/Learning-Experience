package wallet

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

type Wallet struct {
	PrivateKey string
	PublicKey  string
	Address    string
}

// NewWallet membuat pasangan kunci ECDSA baru dan alamat dompet NST
func NewWallet() (*Wallet, error) {
	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}

	privBytes := privKey.D.Bytes()
	privHex := hex.EncodeToString(privBytes)

	pubBytes := append(privKey.PublicKey.X.Bytes(), privKey.PublicKey.Y.Bytes()...)
	pubHex := hex.EncodeToString(pubBytes)

	// Membuat alamat dompet dari hash Public Key
	hash := sha256.Sum256(pubBytes)
	address := "NST" + hex.EncodeToString(hash[:20])

	return &Wallet{
		PrivateKey: privHex,
		PublicKey:  pubHex,
		Address:    address,
	}, nil
}

// SaveToFile menyimpan kunci privat ke file lokal (diabaikan oleh Git)
func (w *Wallet) SaveToFile(filename string) error {
	content := fmt.Sprintf("ADDRESS=%s\nPRIVATE_KEY=%s\nPUBLIC_KEY=%s\n", w.Address, w.PrivateKey, w.PublicKey)
	return os.WriteFile(filename, []byte(content), 0600)
}

// LoadFromFile memuat data dompet yang sudah tersimpan di file lokal
func LoadFromFile(filename string) (*Wallet, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	w := &Wallet{}
	var addr, priv, pub string
	fmt.Sscanf(string(data), "ADDRESS=%s\nPRIVATE_KEY=%s\nPUBLIC_KEY=%s\n", &addr, &priv, &pub)
	w.Address = addr
	w.PrivateKey = priv
	w.PublicKey = pub
	return w, nil
}
