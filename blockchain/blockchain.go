package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const (
	MaxSupply int64 = 10000000000
	MinStake  int64 = 10
)

type Transaction struct {
	ID        string `json:"id"`
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    int64  `json:"amount"`
	Type      string `json:"type"`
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
	Chain               []Block          `json:"chain"`
	PendingTransactions []Transaction    `json:"pending_transactions"`
	Balances            map[string]int64 `json:"balances"`
}

func CalculateHash(b Block) string {
	record := fmt.Sprintf("%d%d%v%s%s", b.Index, b.Timestamp, b.Transactions, b.Validator, b.PrevHash)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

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

	balances := make(map[string]int64)
	balances[genesisAddress] = MaxSupply

	return &Blockchain{
		Chain:               []Block{genesisBlock},
		PendingTransactions: []Transaction{},
		Balances:            balances,
	}
}

func (bc *Blockchain) AddTransaction(from, to string, amount int64, txType string) error {
	if amount <= 0 {
		return errors.New("jumlah transaksi harus lebih dari 0")
	}
	if from != "SYSTEM" && bc.Balances[from] < amount {
		return fmt.Errorf("saldo %s tidak mencukupi (saldo: %d NST)", from, bc.Balances[from])
	}

	tx := Transaction{
		ID:        fmt.Sprintf("tx_%d_%d", len(bc.Chain), len(bc.PendingTransactions)+1),
		From:      from,
		To:        to,
		Amount:    amount,
		Type:      txType,
		Timestamp: time.Now().Unix(),
	}

	bc.PendingTransactions = append(bc.PendingTransactions, tx)
	return nil
}

func (bc *Blockchain) CreateNewBlock(validatorAddress string) (*Block, error) {
	if len(bc.PendingTransactions) == 0 {
		return nil, errors.New("tidak ada transaksi tertunda untuk diproses")
	}

	if bc.Balances[validatorAddress] < MinStake {
		return nil, fmt.Errorf("validator membutuhkan minimal %d NST untuk memvalidasi blok", MinStake)
	}

	prevBlock := bc.Chain[len(bc.Chain)-1]
	newBlock := Block{
		Index:        prevBlock.Index + 1,
		Timestamp:    time.Now().Unix(),
		Transactions: bc.PendingTransactions,
		Validator:    validatorAddress,
		PrevHash:     prevBlock.Hash,
	}
	newBlock.Hash = CalculateHash(newBlock)

	for _, tx := range bc.PendingTransactions {
		if tx.From != "SYSTEM" {
			bc.Balances[tx.From] -= tx.Amount
		}
		bc.Balances[tx.To] += tx.Amount
	}

	bc.Chain = append(bc.Chain, newBlock)
	bc.PendingTransactions = []Transaction{}

	return &newBlock, nil
}

func (bc *Blockchain) ToJSON() string {
	bytes, _ := json.MarshalIndent(bc.Chain, "", "  ")
	return string(bytes)
}
