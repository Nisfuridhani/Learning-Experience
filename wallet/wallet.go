package wallet

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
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
	address := AddressFromHash(hash)

	return &Wallet{
		PrivateKey: privHex,
		PublicKey:  pubHex,
		Address:    address,
	}, nil
}

func WalletFromPrivateKey(privHex string) (*Wallet, error) {
	privBytes, err := hex.DecodeString(privHex)
	if err != nil || len(privBytes) == 0 {
		return nil, errors.New("format Private Key tidak valid")
	}

	privKey := new(ecdsa.PrivateKey)
	privKey.PublicKey.Curve = elliptic.P256()
	privKey.D = new(big.Int).SetBytes(privBytes)
	privKey.PublicKey.X, privKey.PublicKey.Y = privKey.PublicKey.Curve.ScalarBaseMult(privBytes)

	pubBytes := append(privKey.PublicKey.X.Bytes(), privKey.PublicKey.Y.Bytes()...)
	pubHex := hex.EncodeToString(pubBytes)

	hash := sha256.Sum256(pubBytes)
	address := AddressFromHash(hash)

	return &Wallet{
		PrivateKey: privHex,
		PublicKey:  pubHex,
		Address:    address,
	}, nil
}

// Tahap 7.6: Enkripsi Private Key dengan AES-256 menggunakan Password
func EncryptPrivateKey(privHex, password string) (string, error) {
	if len(password) < 6 {
		return "", errors.New("password minimal 6 karakter")
	}
	key := sha256.Sum256([]byte(password))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(privHex), nil)
	return hex.EncodeToString(ciphertext), nil
}

// Tahap 7.6: Dekripsi Private Key menggunakan Password
func DecryptPrivateKey(encryptedHex, password string) (string, error) {
	data, err := hex.DecodeString(encryptedHex)
	if err != nil {
		return "", errors.New("data keystore rusak")
	}
	key := sha256.Sum256([]byte(password))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("data keystore tidak valid")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", errors.New("password salah! Gagal membuka kunci dompet")
	}
	return string(plaintext), nil
}

func (w *Wallet) SaveEncrypted(filename, password string) error {
	encPriv, err := EncryptPrivateKey(w.PrivateKey, password)
	if err != nil {
		return err
	}
	content := fmt.Sprintf("ADDRESS=%s\nPUBLIC_KEY=%s\nENCRYPTED_KEY=%s\n", w.Address, w.PublicKey, encPriv)
	return os.WriteFile(filename, []byte(content), 0600)
}

func LoadEncrypted(filename, password string) (*Wallet, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var addr, pub, encPriv string
	fmt.Sscanf(string(data), "ADDRESS=%s\nPUBLIC_KEY=%s\nENCRYPTED_KEY=%s\n", &addr, &pub, &encPriv)

	privHex, err := DecryptPrivateKey(encPriv, password)
	if err != nil {
		return nil, err
	}
	return &Wallet{
		Address:    addr,
		PublicKey:  pub,
		PrivateKey: privHex,
	}, nil
}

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

	sigBytes := make([]byte, 64)
	rBytes := r.Bytes()
	sBytes := s.Bytes()
	copy(sigBytes[32-len(rBytes):32], rBytes)
	copy(sigBytes[64-len(sBytes):64], sBytes)
	return hex.EncodeToString(sigBytes), nil
}

func VerifySignature(expectedAddress, pubKeyHex, data, sigHex string) (bool, error) {
	pubBytes, err := hex.DecodeString(pubKeyHex)
	if err != nil || len(pubBytes) != 64 {
		return false, errors.New("format public key tidak valid")
	}
	addrHash := sha256.Sum256(pubBytes)
	derivedAddress := AddressFromHash(addrHash)
	if derivedAddress != expectedAddress {
		return false, errors.New("public key tidak cocok dengan alamat dompet pengirim")
	}

	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil || len(sigBytes) != 64 {
		return false, errors.New("format signature tidak valid")
	}
	x := new(big.Int).SetBytes(pubBytes[:32])
	y := new(big.Int).SetBytes(pubBytes[32:])
	pubKey := &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
	r := new(big.Int).SetBytes(sigBytes[:32])
	s := new(big.Int).SetBytes(sigBytes[32:])
	hash := sha256.Sum256([]byte(data))

	return ecdsa.Verify(pubKey, hash[:], r, s), nil
}

// AddressFromHash: NST + 36 hex isi + 4 hex checksum
func AddressFromHash(hash [32]byte) string {
	body := hash[:18]
	chk := sha256.Sum256(body)
	return "NST" + hex.EncodeToString(body) + hex.EncodeToString(chk[:2])
}
func ValidAddress(a string) bool {
	if len(a) != 43 || !strings.HasPrefix(a, "NST") {
		return false
	}
	raw, err := hex.DecodeString(a[3:])
	if err != nil || len(raw) != 20 {
		return false
	}
	chk := sha256.Sum256(raw[:18])
	return chk[0] == raw[18] && chk[1] == raw[19]
}
