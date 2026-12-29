package wallet

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"os"
)

type Wallet struct {
	PrivateKey string
	PublicKey  string
	Address    string
}

func NewWallet() (*Wallet, error) {
	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}

	privBytes := privKey.D.Bytes()
	privHex := hex.EncodeToString(privBytes)

	pubBytes := append(privKey.PublicKey.X.Bytes(), privKey.PublicKey.Y.Bytes()...)
	pubHex := hex.EncodeToString(pubBytes)

	hash := sha256.Sum256(pubBytes)
	address := "NST" + hex.EncodeToString(hash[:20])

	return &Wallet{
		PrivateKey: privHex,
		PublicKey:  pubHex,
		Address:    address,
	}, nil
}

func (w *Wallet) SaveToFile(filename string) error {
	content := fmt.Sprintf("ADDRESS=%s\nPRIVATE_KEY=%s\nPUBLIC_KEY=%s\n", w.Address, w.PrivateKey, w.PublicKey)
	return os.WriteFile(filename, []byte(content), 0600)
}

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

// Tahap 4: Menandatangani string data menggunakan Private Key dompet
func (w *Wallet) SignData(data string) (string, error) {
	privBytes, err := hex.DecodeString(w.PrivateKey)
	if err != nil {
		return "", err
	}

	privKey := new(ecdsa.PrivateKey)
	privKey.PublicKey.Curve = elliptic.P256()
	privKey.D = new(big.Int).SetBytes(privBytes)
	privKey.PublicKey.X, privKey.PublicKey.Y = privKey.PublicKey.Curve.ScalarBaseMult(privBytes)

	hash := sha256.Sum256([]byte(data))
	r, s, err := ecdsa.Sign(rand.Reader, privKey, hash[:])
	if err != nil {
		return "", err
	}

	// Gabungkan r dan s menjadi ukuran tetap 64 byte (32 byte masing-masing)
	sigBytes := make([]byte, 64)
	rBytes := r.Bytes()
	sBytes := s.Bytes()
	copy(sigBytes[32-len(rBytes):32], rBytes)
	copy(sigBytes[64-len(sBytes):64], sBytes)

	return hex.EncodeToString(sigBytes), nil
}

// Tahap 4: Memverifikasi tanda tangan digital & kecocokan alamat pengirim
func VerifySignature(expectedAddress, pubKeyHex, data, sigHex string) (bool, error) {
	pubBytes, err := hex.DecodeString(pubKeyHex)
	if err != nil || len(pubBytes) != 64 {
		return false, errors.New("format public key tidak valid")
	}

	// Pastikan Public Key benar-benar menghasilkan Address pengirim
	addrHash := sha256.Sum256(pubBytes)
	derivedAddress := "NST" + hex.EncodeToString(addrHash[:20])
	if derivedAddress != expectedAddress {
		return false, errors.New("public key tidak cocok dengan alamat dompet pengirim")
	}

	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil || len(sigBytes) != 64 {
		return false, errors.New("format signature tidak valid")
	}

	x := new(big.Int).SetBytes(pubBytes[:32])
	y := new(big.Int).SetBytes(pubBytes[32:])
	pubKey := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     x,
		Y:     y,
	}

	r := new(big.Int).SetBytes(sigBytes[:32])
	s := new(big.Int).SetBytes(sigBytes[32:])
	hash := sha256.Sum256([]byte(data))

	return ecdsa.Verify(pubKey, hash[:], r, s), nil
}
