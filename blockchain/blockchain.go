package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

const (
	MaxSupply   int64 = 10000000000
	MinStake    int64 = 10
	BlockReward int64 = 5
)

type Transaction struct {
	ID        string `json:"id"`
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    int64  `json:"amount"`
	Type      string `json:"type"`
	Timestamp int64  `json:"timestamp"`
	PublicKey string `json:"public_key,omitempty"`
	Signature string `json:"signature,omitempty"`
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
	StakedBalances      map[string]int64 `json:"staked_balances"`
}

func TransactionPayload(from, to string, amount int64, txType string) string {
	return fmt.Sprintf("%s:%s:%d:%s", from, to, amount, txType)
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
		StakedBalances:      make(map[string]int64),
	}
}

func (bc *Blockchain) AddTransaction(from, to string, amount int64, txType, pubKey, signature string) error {
	if amount <= 0 {
		return errors.New("jumlah transaksi harus lebih dari 0")
	}

	if from != "SYSTEM" {
		if txType == "UNSTAKE" {
			if bc.StakedBalances[from] < amount {
				return fmt.Errorf("saldo stake %s tidak mencukupi (staked: %d NST)", from, bc.StakedBalances[from])
			}
		} else {
			if bc.Balances[from] < amount {
				return fmt.Errorf("saldo aktif %s tidak mencukupi (saldo: %d NST)", from, bc.Balances[from])
			}
		}

		payload := TransactionPayload(from, to, amount, txType)
		valid, err := wallet.VerifySignature(from, pubKey, payload, signature)
		if err != nil {
			return fmt.Errorf("verifikasi tanda tangan gagal: %v", err)
		}
		if !valid {
			return errors.New("tanda tangan digital tidak valid! Transaksi ditolak")
		}
	}

	tx := Transaction{
		ID:        fmt.Sprintf("tx_%d_%d", len(bc.Chain), len(bc.PendingTransactions)+1),
		From:      from,
		To:        to,
		Amount:    amount,
		Type:      txType,
		Timestamp: time.Now().Unix(),
		PublicKey: pubKey,
		Signature: signature,
	}

	bc.PendingTransactions = append(bc.PendingTransactions, tx)
	return nil
}

// Tahap 5: Memvalidasi blok hanya jika validator memiliki saldo terkunci >= MinStake
func (bc *Blockchain) CreateNewBlock(validatorAddress string) (*Block, error) {
	if len(bc.PendingTransactions) == 0 {
		return nil, errors.New("tidak ada transaksi tertunda untuk diproses")
	}

	if bc.StakedBalances[validatorAddress] < MinStake {
		return nil, fmt.Errorf("validator wajib melakukan staking minimal %d NST (saat ini staked: %d NST)", MinStake, bc.StakedBalances[validatorAddress])
	}

	// Tambahkan transaksi imbalan (Block Reward) untuk validator
	rewardTx := Transaction{
		ID:        fmt.Sprintf("tx_%d_reward", len(bc.Chain)),
		From:      "SYSTEM",
		To:        validatorAddress,
		Amount:    BlockReward,
		Type:      "REWARD",
		Timestamp: time.Now().Unix(),
	}
	allTransactions := append(bc.PendingTransactions, rewardTx)

	prevBlock := bc.Chain[len(bc.Chain)-1]
	newBlock := Block{
		Index:        prevBlock.Index + 1,
		Timestamp:    time.Now().Unix(),
		Transactions: allTransactions,
		Validator:    validatorAddress,
		PrevHash:     prevBlock.Hash,
	}
	newBlock.Hash = CalculateHash(newBlock)

	// Eksekusi perubahan saldo berdasarkan jenis transaksi
	for _, tx := range allTransactions {
		switch tx.Type {
		case "STAKE":
			bc.Balances[tx.From] -= tx.Amount
			bc.StakedBalances[tx.From] += tx.Amount
		case "UNSTAKE":
			bc.StakedBalances[tx.From] -= tx.Amount
			bc.Balances[tx.From] += tx.Amount
		case "REWARD":
			bc.Balances[tx.To] += tx.Amount
		default: // TRANSFER
			if tx.From != "SYSTEM" {
				bc.Balances[tx.From] -= tx.Amount
			}
			bc.Balances[tx.To] += tx.Amount
		}
	}

	bc.Chain = append(bc.Chain, newBlock)
	bc.PendingTransactions = []Transaction{}

	return &newBlock, nil
}

func (bc *Blockchain) IsChainValid() bool {
	for i := 1; i < len(bc.Chain); i++ {
		currentBlock := bc.Chain[i]
		prevBlock := bc.Chain[i-1]

		if currentBlock.Hash != CalculateHash(currentBlock) {
			return false
		}
		if currentBlock.PrevHash != prevBlock.Hash {
			return false
		}
	}
	return true
}

func (bc *Blockchain) ToJSON() string {
	bytes, _ := json.MarshalIndent(bc.Chain, "", "  ")
	return string(bytes)
}
