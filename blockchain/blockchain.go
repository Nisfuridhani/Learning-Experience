package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

const (
	MaxSupply uint64 = 10_000_000_000 // 10 Miliar NST
	MinStake  uint64 = 10             // Minimal 10 NST untuk menjadi validator
)

type Transaction struct {
	ID        string `json:"id"`
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    uint64 `json:"amount"`
	Type      string `json:"type"` // "GENESIS", "TRANSFER", "STAKE"
	Timestamp int64  `json:"timestamp"`
}

type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	Validator    string        `json:"validator"`
	PrevHash     string        `json:"prev_hash"`
	Hash         string        `json:"hash"`
}

type Blockchain struct {
	Chain      []Block           `json:"chain"`
	Balances   map[string]uint64 `json:"balances"`
	Validators map[string]uint64 `json:"validators"` // Alamat Validator -> Jumlah Stake
}

// CalculateHash menghitung hash SHA-256 dari sebuah blok
func CalculateHash(b Block) string {
	record := fmt.Sprintf("%d%d%v%s%s", b.Index, b.Timestamp, b.Transactions, b.Validator, b.PrevHash)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

// NewBlockchain menginisialisasi jaringan dengan Genesis Block (10 Miliar NST)
func NewBlockchain(genesisAddress string) *Blockchain {
	now := time.Now().Unix()

	genesisTx := Transaction{
		ID:        "tx_genesis_0",
		From:      "SYSTEM",
		To:        genesisAddress,
		Amount:    MaxSupply,
		Type:      "GENESIS",
		Timestamp: now,
	}

	genesisBlock := Block{
		Index:        0,
		Timestamp:    now,
		Transactions: []Transaction{genesisTx},
		Validator:    genesisAddress,
		PrevHash:     "0000000000000000000000000000000000000000000000000000000000000000",
	}
	genesisBlock.Hash = CalculateHash(genesisBlock)

	bc := &Blockchain{
		Chain:      []Block{genesisBlock},
		Balances:   make(map[string]uint64),
		Validators: make(map[string]uint64),
	}

	// Mencetak seluruh MaxSupply ke dompet Genesis
	bc.Balances[genesisAddress] = MaxSupply
	return bc
}

// ToJSON mencetak struktur blockchain agar mudah dibaca
func (bc *Blockchain) ToJSON() string {
	bytes, _ := json.MarshalIndent(bc.Chain[0], "", "  ")
	return string(bytes)
}
