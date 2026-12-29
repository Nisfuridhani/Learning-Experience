package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

const (
	MaxSupply           int64  = 10000000000 // Batas akhir 10 Miliar NST
	PoWTransitionSupply int64  = 5000000     // Batas transisi PoW -> PoS (5 Juta NST)
	PoWBlockReward      int64  = 500000      // Hadiah mining PoW (500 Ribu NST/blok)
	PoWDifficultyPrefix string = "000"       // Tingkat kesulitan hash PoW
	MinStake            int64  = 10          // Minimal stake di era PoS
	PoSBlockReward      int64  = 5           // Hadiah validasi blok di era PoS
	AnnualAPRPercent    int64  = 12          // Bunga staking 12% per tahun
	SecondsInYear       int64  = 31536000
	MinStakeDuration    int64  = 604800      // Minimal kunci 7 hari
	DeployContractFee   int64  = 2
	TokenTransferFee    int64  = 1
)

type StakeInfo struct {
	Amount    int64 `json:"amount"`
	StartTime int64 `json:"start_time"`
}

type TokenContract struct {
	ContractAddress string           `json:"contract_address"`
	Name            string           `json:"name"`
	Symbol          string           `json:"symbol"`
	TotalSupply     int64            `json:"total_supply"`
	Creator         string           `json:"creator"`
	Balances        map[string]int64 `json:"balances"`
}

type Transaction struct {
	ID              string `json:"id"`
	From            string `json:"from"`
	To              string `json:"to"`
	Amount          int64  `json:"amount"`
	Type            string `json:"type"`
	Timestamp       int64  `json:"timestamp"`
	PublicKey       string `json:"public_key,omitempty"`
	Signature       string `json:"signature,omitempty"`
	ContractAddress string `json:"contract_address,omitempty"`
	TokenName       string `json:"token_name,omitempty"`
	TokenSymbol     string `json:"token_symbol,omitempty"`
}

type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Consensus    string        `json:"consensus"` // "GENESIS", "PoW", atau "PoS"
	Nonce        int64         `json:"nonce"`
	Transactions []Transaction `json:"transactions"`
	Validator    string        `json:"validator"`
	PrevHash     string        `json:"prev_hash"`
	Hash         string        `json:"hash"`
}

type Blockchain struct {
	Chain               []Block                   `json:"chain"`
	PendingTransactions []Transaction             `json:"pending_transactions"`
	Balances            map[string]int64          `json:"balances"`
	Stakes              map[string]*StakeInfo     `json:"stakes"`
	Contracts           map[string]*TokenContract `json:"contracts"`
	TotalCirculating    int64                     `json:"total_circulating"`
}

func TransactionPayload(from, to string, amount int64, txType string) string {
	return fmt.Sprintf("%s:%s:%d:%s", from, to, amount, txType)
}

func GenerateContractAddress(creator, symbol string, timestamp int64) string {
	raw := fmt.Sprintf("CONTRACT:%s:%s:%d", creator, symbol, timestamp)
	hash := sha256.Sum256([]byte(raw))
	return "0xNST" + hex.EncodeToString(hash[:18])
}

func CalculateHash(b Block) string {
	record := fmt.Sprintf("%d%d%s%d%v%s%s", b.Index, b.Timestamp, b.Consensus, b.Nonce, b.Transactions, b.Validator, b.PrevHash)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

// Blok #0 dimulai dengan 0 Koin (Fair Launch tanpa Pre-mine)
func NewFairLaunchBlockchain() *Blockchain {
	now := time.Now().Unix()
	genesisBlock := Block{
		Index:        0,
		Timestamp:    now,
		Consensus:    "GENESIS",
		Nonce:        0,
		Transactions: []Transaction{},
		Validator:    "SYSTEM",
		PrevHash:     "0000000000000000000000000000000000000000000000000000000000000000",
	}
	genesisBlock.Hash = CalculateHash(genesisBlock)

	return &Blockchain{
		Chain:               []Block{genesisBlock},
		PendingTransactions: []Transaction{},
		Balances:            make(map[string]int64),
		Stakes:              make(map[string]*StakeInfo),
		Contracts:           make(map[string]*TokenContract),
		TotalCirculating:    0,
	}
}

func (bc *Blockchain) CurrentConsensusMode() string {
	if bc.TotalCirculating < PoWTransitionSupply {
		return "PoW"
	}
	return "PoS"
}

func (bc *Blockchain) SaveToFile(filename string) error {
	data, err := json.MarshalIndent(bc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0600)
}

func LoadBlockchainFromFile(filename string) (*Blockchain, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var bc Blockchain
	if err := json.Unmarshal(data, &bc); err != nil {
		return nil, err
	}
	if bc.Balances == nil {
		bc.Balances = make(map[string]int64)
	}
	if bc.Stakes == nil {
		bc.Stakes = make(map[string]*StakeInfo)
	}
	if bc.Contracts == nil {
		bc.Contracts = make(map[string]*TokenContract)
	}
	return &bc, nil
}

func (bc *Blockchain) CalculateStakeReward(address string, currentTime int64) int64 {
	info, exists := bc.Stakes[address]
	if !exists || info.Amount <= 0 {
		return 0
	}
	duration := currentTime - info.StartTime
	if duration <= 0 {
		return 0
	}
	return (info.Amount * AnnualAPRPercent * duration) / (100 * SecondsInYear)
}

func (bc *Blockchain) AddTransaction(from, to string, amount int64, txType, pubKey, signature, contractAddr, tokenName, tokenSymbol string) error {
	now := time.Now().Unix()

	switch txType {
	case "STAKE":
		if bc.CurrentConsensusMode() == "PoW" {
			return fmt.Errorf("staking belum aktif! Tunggu suplai mencapai %d NST (saat ini: %d NST)", PoWTransitionSupply, bc.TotalCirculating)
		}
		if amount < MinStake {
			return fmt.Errorf("minimal stake adalah %d NST", MinStake)
		}
		if bc.Balances[from] < amount {
			return errors.New("saldo NST tidak mencukupi untuk staking")
		}
	case "UNSTAKE":
		info, exists := bc.Stakes[from]
		if !exists || info.Amount < amount {
			return errors.New("saldo stake tidak mencukupi")
		}
		elapsed := now - info.StartTime
		if elapsed < MinStakeDuration {
			sisaHari := float64(MinStakeDuration-elapsed) / 86400.0
			return fmt.Errorf("masa kunci stake belum selesai! Tersisa %.2f hari lagi", sisaHari)
		}
	case "DEPLOY_TOKEN":
		if amount <= 0 || tokenName == "" || tokenSymbol == "" {
			return errors.New("nama, simbol, dan suplai token wajib diisi")
		}
		if bc.Balances[from] < DeployContractFee {
			return fmt.Errorf("saldo NST tidak cukup untuk Gas Fee (%d NST)", DeployContractFee)
		}
	case "TRANSFER_TOKEN":
		contract, exists := bc.Contracts[contractAddr]
		if !exists {
			return errors.New("alamat smart contract token tidak ditemukan")
		}
		if contract.Balances[from] < amount {
			return fmt.Errorf("saldo token %s tidak mencukupi", contract.Symbol)
		}
		if bc.Balances[from] < TokenTransferFee {
			return fmt.Errorf("saldo NST tidak cukup untuk Gas Fee (%d NST)", TokenTransferFee)
		}
	default:
		if amount <= 0 {
			return errors.New("jumlah transaksi harus lebih dari 0")
		}
		if bc.Balances[from] < amount {
			return fmt.Errorf("saldo aktif %s tidak mencukupi", from)
		}
	}

	payload := TransactionPayload(from, to, amount, txType)
	valid, err := wallet.VerifySignature(from, pubKey, payload, signature)
	if err != nil || !valid {
		return errors.New("tanda tangan digital tidak valid")
	}

	if txType == "DEPLOY_TOKEN" && contractAddr == "" {
		contractAddr = GenerateContractAddress(from, tokenSymbol, now)
	}

	tx := Transaction{
		ID:              fmt.Sprintf("tx_%d_%d", len(bc.Chain), len(bc.PendingTransactions)+1),
		From:            from,
		To:              to,
		Amount:          amount,
		Type:            txType,
		Timestamp:       now,
		PublicKey:       pubKey,
		Signature:       signature,
		ContractAddress: contractAddr,
		TokenName:       tokenName,
		TokenSymbol:     tokenSymbol,
	}

	bc.PendingTransactions = append(bc.PendingTransactions, tx)
	return nil
}

// Proses pembuatan blok otomatis menyesuaikan Era PoW atau Era PoS
func (bc *Blockchain) MineOrValidateBlock(nodeAddress string) (*Block, error) {
	mode := bc.CurrentConsensusMode()
	now := time.Now().Unix()
	prevBlock := bc.Chain[len(bc.Chain)-1]

	var rewardAmount int64 = 0
	var rewardType string = ""

	if mode == "PoW" {
		// Di Era PoW, penambang boleh menambang blok kosong untuk mencetak koin awal
		rewardAmount = PoWBlockReward
		rewardType = "POW_MINING_REWARD"
	} else {
		// Di Era PoS, wajib ada transaksi tertunda & validator wajib punya Stake >= MinStake
		if len(bc.PendingTransactions) == 0 {
			return nil, errors.New("era PoS aktif: tidak ada transaksi tertunda untuk divalidasi")
		}
		var pendingStake int64 = 0
		for _, tx := range bc.PendingTransactions {
			if tx.Type == "STAKE" && tx.From == nodeAddress {
				pendingStake += tx.Amount
			}
		}
		var currentStake int64 = 0
		if stakeInfo, exists := bc.Stakes[nodeAddress]; exists {
			currentStake = stakeInfo.Amount
		}
		if currentStake+pendingStake < MinStake {
			return nil, fmt.Errorf("era PoS aktif: node wajib melakukan STAKE minimal %d NST sebelum memvalidasi blok", MinStake)
		}
		rewardAmount = PoSBlockReward
		rewardType = "POS_VALIDATOR_REWARD"
	}

	var totalGasCollected int64 = 0
	for _, tx := range bc.PendingTransactions {
		if tx.Type == "DEPLOY_TOKEN" {
			totalGasCollected += DeployContractFee
		} else if tx.Type == "TRANSFER_TOKEN" {
			totalGasCollected += TokenTransferFee
		}
	}

	// Cek batas maksimal suplai 10 Miliar NST
	if bc.TotalCirculating+rewardAmount > MaxSupply {
		rewardAmount = MaxSupply - bc.TotalCirculating
	}

	var allTransactions []Transaction
	allTransactions = append(allTransactions, bc.PendingTransactions...)

	if rewardAmount+totalGasCollected > 0 {
		rewardTx := Transaction{
			ID:        fmt.Sprintf("tx_%d_reward", len(bc.Chain)),
			From:      "SYSTEM",
			To:        nodeAddress,
			Amount:    rewardAmount + totalGasCollected,
			Type:      rewardType,
			Timestamp: now,
		}
		allTransactions = append(allTransactions, rewardTx)
	}

	newBlock := Block{
		Index:        prevBlock.Index + 1,
		Timestamp:    now,
		Consensus:    mode,
		Nonce:        0,
		Transactions: allTransactions,
		Validator:    nodeAddress,
		PrevHash:     prevBlock.Hash,
	}

	// Jika Era PoW, cari Nonce sampai Hash diawali "000"
	if mode == "PoW" {
		for {
			hash := CalculateHash(newBlock)
			if strings.HasPrefix(hash, PoWDifficultyPrefix) {
				newBlock.Hash = hash
				break
			}
			newBlock.Nonce++
		}
	} else {
		newBlock.Hash = CalculateHash(newBlock)
	}

	// Eksekusi perubahan saldo
	for _, tx := range allTransactions {
		switch tx.Type {
		case "STAKE":
			bc.Balances[tx.From] -= tx.Amount
			if bc.Stakes[tx.From] == nil {
				bc.Stakes[tx.From] = &StakeInfo{Amount: 0, StartTime: tx.Timestamp}
			}
			bc.Stakes[tx.From].Amount += tx.Amount
			bc.Stakes[tx.From].StartTime = tx.Timestamp
		case "UNSTAKE":
			aprReward := bc.CalculateStakeReward(tx.From, tx.Timestamp)
			if bc.TotalCirculating+aprReward > MaxSupply {
				aprReward = MaxSupply - bc.TotalCirculating
			}
			bc.Stakes[tx.From].Amount -= tx.Amount
			bc.Balances[tx.From] += (tx.Amount + aprReward)
			bc.TotalCirculating += aprReward
		case "DEPLOY_TOKEN":
			bc.Balances[tx.From] -= DeployContractFee
			tokenBalances := make(map[string]int64)
			tokenBalances[tx.From] = tx.Amount
			bc.Contracts[tx.ContractAddress] = &TokenContract{
				ContractAddress: tx.ContractAddress,
				Name:            tx.TokenName,
				Symbol:          tx.TokenSymbol,
				TotalSupply:     tx.Amount,
				Creator:         tx.From,
				Balances:        tokenBalances,
			}
		case "TRANSFER_TOKEN":
			bc.Balances[tx.From] -= TokenTransferFee
			contract := bc.Contracts[tx.ContractAddress]
			contract.Balances[tx.From] -= tx.Amount
			contract.Balances[tx.To] += tx.Amount
		case "POW_MINING_REWARD", "POS_VALIDATOR_REWARD":
			bc.Balances[tx.To] += tx.Amount
			bc.TotalCirculating += rewardAmount
		default:
			bc.Balances[tx.From] -= tx.Amount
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
		if currentBlock.Hash != CalculateHash(currentBlock) || currentBlock.PrevHash != prevBlock.Hash {
			return false
		}
	}
	return true
}
