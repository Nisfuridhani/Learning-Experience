package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Nisfuridhani/Learning-Experience/wallet"
)

const (
	CoinName            = "Nusantara"
	CoinSymbol          = "NST"
	NetworkName         = "Nusantara Mainnet"
	ProtocolVersion     = 2
	NSTUnit             = 1000000
	ChainID             = "NST-2"
	GenesisTimestamp    = 1735689600
	MaxSupply           = 1000000000000000
	PoWTransitionSupply = 1000000000000
	PoWBlockReward      = 100000000
	PoSBlockReward      = 2000000
	MinStake            = 100000000
	StakeLockDuration   = 7 * 24 * 3600
	AnnualAPRPercent    = 10
	SecondsInYear       = 365 * 24 * 3600
	DeployTokenFee      = 100000
	TransferTokenFee    = 1000
	TransferFee         = 1000
	SwapFeeBps          = 50
	MinTokenReserve     = 5000000
	TokenUnit           = 1000000
	TokenSupply         = 1000000000000
	PoWDifficultyPrefix = "000"
	MinBlockInterval    = 10
	PoSSlotDuration     = 15
	MaxTxPerBlock       = 100
)

type Transaction struct {
	ID              string `json:"id"`
	From            string `json:"from"`
	To              string `json:"to"`
	Amount          int64  `json:"amount"`
	MinOut          int64  `json:"min_out,omitempty"`
	Type            string `json:"type"`
	Timestamp       int64  `json:"timestamp"`
	Nonce           int64  `json:"nonce"`
	PublicKey       string `json:"public_key"`
	Signature       string `json:"signature"`
	ContractAddress string `json:"contract_address,omitempty"`
	TokenName       string `json:"token_name,omitempty"`
	TokenSymbol     string `json:"token_symbol,omitempty"`
}

type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	PrevHash     string        `json:"prev_hash"`
	Hash         string        `json:"hash"`
	Nonce        int64         `json:"nonce"`
	Consensus    string        `json:"consensus"`
	Validator    string        `json:"validator"`
}

type StakeInfo struct {
	Amount         int64 `json:"amount"`
	StartTime      int64 `json:"start_time"`
	UnlockTime     int64 `json:"unlock_time"`
	LastRewardTime int64 `json:"last_reward_time"`
}

type TokenContract struct {
	ContractAddress string           `json:"contract_address"`
	Name            string           `json:"name"`
	Symbol          string           `json:"symbol"`
	TotalSupply     int64            `json:"total_supply"`
	Creator         string           `json:"creator"`
	ReserveNST      int64            `json:"reserve_nst"`
	Balances        map[string]int64 `json:"balances"`
}

type Blockchain struct {
	Chain            []Block                   `json:"chain"`
	PendingTxs       []Transaction             `json:"pending_txs"`
	Balances         map[string]int64          `json:"balances"`
	Stakes           map[string]StakeInfo      `json:"stakes"`
	Contracts        map[string]*TokenContract `json:"contracts"`
	Nonces           map[string]int64          `json:"nonces"`
	TotalCirculating int64                     `json:"total_circulating"`
	PoSActivated     bool                      `json:"pos_activated"`
}

func TransactionPayload(from, to string, amount int64, txType string, nonce int64, contract, tokenName, tokenSymbol string, minOut int64) string {
	return fmt.Sprintf("%s|%s|%s|%d|%s|%d|%s|%s|%s|%d", ChainID, from, to, amount, txType, nonce, contract, tokenName, tokenSymbol, minOut)
}

func txID(tx Transaction) string {
	h := sha256.Sum256([]byte(TransactionPayload(tx.From, tx.To, tx.Amount, tx.Type, tx.Nonce, tx.ContractAddress, tx.TokenName, tx.TokenSymbol, tx.MinOut) + "|" + tx.Signature))
	return "tx_" + hex.EncodeToString(h[:16])
}

func GenerateContractAddress(creator string, nonce int64) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|contract|%s|%d", ChainID, creator, nonce)))
	return "NSTC" + hex.EncodeToString(h[:20])
}

func (b *Block) CalculateHash() string {
	data, _ := json.Marshal(b.Transactions)
	record := fmt.Sprintf("%s|%d|%d|%s|%s|%d|%s|%s", ChainID, b.Index, b.Timestamp, b.PrevHash, string(data), b.Nonce, b.Consensus, b.Validator)
	h := sha256.Sum256([]byte(record))
	return hex.EncodeToString(h[:])
}

func genesisBlock() Block {
	b := Block{Index: 0, Timestamp: GenesisTimestamp, Transactions: []Transaction{}, PrevHash: "0", Consensus: "GENESIS", Validator: "NUSANTARA"}
	b.Hash = b.CalculateHash()
	return b
}

func NewFairLaunchBlockchain() *Blockchain {
	return &Blockchain{
		Chain: []Block{genesisBlock()}, PendingTxs: []Transaction{},
		Balances: map[string]int64{"NST0d5b1224dcf47fcd5c7bbea81b7a48ce465e2081": 899895000000, "NSTdf0c3cf14cd38343cdd12b0454f01a1321b7f4f2": 3000000, "NST6646d2ec738df6978d725ad6a933227f3977f696": 10000000}, Stakes: map[string]StakeInfo{"NST0d5b1224dcf47fcd5c7bbea81b7a48ce465e2081": {Amount: 100100000000, StartTime: GenesisTimestamp, UnlockTime: GenesisTimestamp + StakeLockDuration, LastRewardTime: GenesisTimestamp}},
		Contracts: map[string]*TokenContract{}, Nonces: map[string]int64{}, TotalCirculating: 1000008000000, PoSActivated: true,
	}
}

func (bc *Blockchain) CurrentConsensusMode() string {
	if bc.PoSActivated || bc.TotalCirculating >= PoWTransitionSupply {
		return "PoS"
	}
	return "PoW"
}

func (bc *Blockchain) NextNonce(address string) int64 {
	n := bc.Nonces[address]
	for _, tx := range bc.PendingTxs {
		if tx.From == address && tx.Nonce >= n {
			n = tx.Nonce + 1
		}
	}
	return n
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
		bc.Balances = map[string]int64{}
	}
	if bc.Stakes == nil {
		bc.Stakes = map[string]StakeInfo{}
	}
	if bc.Contracts == nil {
		bc.Contracts = map[string]*TokenContract{}
	}
	if bc.Nonces == nil {
		bc.Nonces = map[string]int64{}
	}
	if bc.PendingTxs == nil {
		bc.PendingTxs = []Transaction{}
	}
	if !bc.IsChainValid() {
		return nil, errors.New("chain_data tidak valid untuk NST v2")
	}
	return &bc, nil
}

func (bc *Blockchain) CalculateStakeReward(address string, currentTime int64) int64 {
	info, ok := bc.Stakes[address]
	if !ok || info.Amount <= 0 {
		return 0
	}
	since := info.LastRewardTime
	if since == 0 {
		since = info.StartTime
	}
	duration := currentTime - since
	if duration <= 0 {
		return 0
	}
	return info.Amount * AnnualAPRPercent * duration / (100 * SecondsInYear)
}

func chooseValidator(s *state, prevHash string, slot int64) string {
	var eligible []string
	var totalStake int64
	for addr, info := range s.stakes {
		if info.Amount >= MinStake {
			eligible = append(eligible, addr)
			totalStake += info.Amount
		}
	}
	if len(eligible) == 0 || totalStake == 0 {
		return ""
	}
	sort.Strings(eligible)
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|validator|%s|%d", ChainID, prevHash, slot)))
	var n int64
	for i := 0; i < 8; i++ {
		n = (n << 8) | int64(h[i])
	}
	if n < 0 {
		n = -n
	}
	pick := n % totalStake
	for _, addr := range eligible {
		pick -= s.stakes[addr].Amount
		if pick < 0 {
			return addr
		}
	}
	return eligible[len(eligible)-1]
}

func (bc *Blockchain) MineOrValidateBlock(validator string) (Block, error) {
	if len(bc.Chain) == 0 {
		return Block{}, errors.New("chain kosong")
	}
	prev := bc.Chain[len(bc.Chain)-1]
	now := time.Now().Unix()
	if now < prev.Timestamp+MinBlockInterval {
		return Block{}, fmt.Errorf("terlalu cepat, tunggu %d detik lagi", prev.Timestamp+MinBlockInterval-now)
	}
	mode := bc.CurrentConsensusMode()
	s := bc.cloneState()
	txs := bc.PendingTxs
	if len(txs) > MaxTxPerBlock {
		txs = txs[:MaxTxPerBlock]
	}
	if mode == "PoS" && len(txs) == 0 {
		return Block{}, errors.New("era PoS butuh minimal 1 transaksi")
	}
	for _, tx := range txs {
		if err := s.applyTx(tx, now, validator); err != nil {
			return Block{}, fmt.Errorf("transaksi %s ditolak: %w", tx.ID, err)
		}
	}
	if mode == "PoS" {
		slot := now / PoSSlotDuration
		if slot == prev.Timestamp/PoSSlotDuration {
			return Block{}, errors.New("slot PoS ini sudah terisi")
		}
		expected := chooseValidator(s, prev.Hash, slot)
		if expected == "" {
			return Block{}, errors.New("belum ada validator dengan stake cukup")
		}
		if validator != expected {
			return Block{}, fmt.Errorf("bukan giliran validator ini, giliran %s", expected)
		}
	}
	reward := int64(PoWBlockReward)
	if mode == "PoS" {
		reward = PoSBlockReward
	}
	if s.total+reward > MaxSupply {
		reward = MaxSupply - s.total
	}
	if reward < 0 {
		reward = 0
	}
	s.balances[validator] += reward
	s.total += reward
	if s.total >= PoWTransitionSupply {
		s.posActive = true
	}
	block := Block{
		Index: prev.Index + 1, Timestamp: now,
		Transactions: append([]Transaction{}, txs...),
		PrevHash:     prev.Hash, Consensus: mode, Validator: validator,
	}
	if block.Transactions == nil {
		block.Transactions = []Transaction{}
	}
	block.Hash = block.CalculateHash()
	if mode == "PoW" {
		for !strings.HasPrefix(block.Hash, PoWDifficultyPrefix) {
			block.Nonce++
			block.Hash = block.CalculateHash()
		}
	}
	bc.Balances, bc.Stakes, bc.Contracts, bc.Nonces = s.balances, s.stakes, s.contracts, s.nonces
	bc.TotalCirculating, bc.PoSActivated = s.total, s.posActive
	bc.Chain = append(bc.Chain, block)
	bc.PendingTxs = append([]Transaction{}, bc.PendingTxs[len(txs):]...)
	return block, nil
}

func replayChain(chain []Block) (*state, bool) {
	if len(chain) == 0 {
		return nil, false
	}
	genesis := genesisBlock()
	if chain[0].Hash != genesis.Hash || chain[0].CalculateHash() != genesis.Hash {
		return nil, false
	}
	fresh := NewFairLaunchBlockchain()
	s := fresh.cloneState()
	for i := 1; i < len(chain); i++ {
		block := chain[i]
		prev := chain[i-1]
		if block.Index != prev.Index+1 || block.PrevHash != prev.Hash {
			return nil, false
		}
		if block.Timestamp < prev.Timestamp+MinBlockInterval {
			return nil, false
		}
		if block.CalculateHash() != block.Hash {
			return nil, false
		}
		if len(block.Transactions) > MaxTxPerBlock {
			return nil, false
		}
		mode := "PoW"
		if s.posActive || s.total >= PoWTransitionSupply {
			mode = "PoS"
		}
		if block.Consensus != mode {
			return nil, false
		}
		if mode == "PoW" && !strings.HasPrefix(block.Hash, PoWDifficultyPrefix) {
			return nil, false
		}
		if mode == "PoS" && len(block.Transactions) == 0 {
			return nil, false
		}
		for _, tx := range block.Transactions {
			if tx.ID != txID(tx) {
				return nil, false
			}
			if err := s.applyTx(tx, block.Timestamp, block.Validator); err != nil {
				return nil, false
			}
		}
		if mode == "PoS" {
			slot := block.Timestamp / PoSSlotDuration
			if slot == prev.Timestamp/PoSSlotDuration {
				return nil, false
			}
			if chooseValidator(s, prev.Hash, slot) != block.Validator {
				return nil, false
			}
		}
		reward := int64(PoWBlockReward)
		if mode == "PoS" {
			reward = PoSBlockReward
		}
		if s.total+reward > MaxSupply {
			reward = MaxSupply - s.total
		}
		if reward < 0 {
			reward = 0
		}
		s.balances[block.Validator] += reward
		s.total += reward
		if s.total >= PoWTransitionSupply {
			s.posActive = true
		}
	}
	return s, true
}

func (bc *Blockchain) IsChainValid() bool {
	s, ok := replayChain(bc.Chain)
	if !ok {
		return false
	}
	if s.total != bc.TotalCirculating || s.posActive != bc.PoSActivated {
		return false
	}
	if len(s.balances) != len(bc.Balances) || len(s.nonces) != len(bc.Nonces) {
		return false
	}
	for k, v := range s.balances {
		if bc.Balances[k] != v {
			return false
		}
	}
	for k, v := range s.nonces {
		if bc.Nonces[k] != v {
			return false
		}
	}
	return true
}

// TryAdoptChain mengganti rantai lokal dengan rantai peer
// hanya jika lebih panjang dan lolos replay penuh.
func (bc *Blockchain) TryAdoptChain(chain []Block) bool {
	if len(chain) <= len(bc.Chain) {
		return false
	}
	s, ok := replayChain(chain)
	if !ok {
		return false
	}
	bc.Chain = chain
	bc.Balances, bc.Stakes, bc.Contracts, bc.Nonces = s.balances, s.stakes, s.contracts, s.nonces
	bc.TotalCirculating, bc.PoSActivated = s.total, s.posActive
	bc.PendingTxs = []Transaction{}
	return true
}

type state struct {
	balances  map[string]int64
	stakes    map[string]StakeInfo
	contracts map[string]*TokenContract
	nonces    map[string]int64
	total     int64
	posActive bool
}

func (bc *Blockchain) cloneState() *state {
	s := &state{
		balances: map[string]int64{}, stakes: map[string]StakeInfo{},
		contracts: map[string]*TokenContract{}, nonces: map[string]int64{},
		total: bc.TotalCirculating, posActive: bc.PoSActivated,
	}
	for k, v := range bc.Balances {
		s.balances[k] = v
	}
	for k, v := range bc.Stakes {
		s.stakes[k] = v
	}
	for k, v := range bc.Nonces {
		s.nonces[k] = v
	}
	for k, c := range bc.Contracts {
		nc := *c
		nc.Balances = map[string]int64{}
		for a, b := range c.Balances {
			nc.Balances[a] = b
		}
		s.contracts[k] = &nc
	}
	return s
}

func (s *state) payFee(validator string, fee int64) {
	if validator != "" {
		s.balances[validator] += fee
	} else {
		s.total -= fee
	}
}

func curveOut(reserveIn, amountIn, reserveOut int64) int64 {
	num := new(big.Int).Mul(big.NewInt(reserveOut), big.NewInt(amountIn))
	den := big.NewInt(reserveIn + amountIn)
	return new(big.Int).Div(num, den).Int64()
}

func (s *state) applyTx(tx Transaction, effectiveTime int64, validator string) error {
	if tx.Amount <= 0 || tx.Amount > MaxSupply {
		return errors.New("amount harus lebih dari 0")
	}
	if tx.From == "" || tx.PublicKey == "" || tx.Signature == "" {
		return errors.New("transaksi tidak lengkap")
	}
	if !wallet.ValidAddress(tx.From) {
		return errors.New("alamat pengirim tidak valid")
	}
	if tx.Nonce != s.nonces[tx.From] {
		return fmt.Errorf("nonce tidak valid: diharapkan %d, diterima %d", s.nonces[tx.From], tx.Nonce)
	}
	payload := TransactionPayload(tx.From, tx.To, tx.Amount, tx.Type, tx.Nonce, tx.ContractAddress, tx.TokenName, tx.TokenSymbol, tx.MinOut)
	valid, err := wallet.VerifySignature(tx.From, tx.PublicKey, payload, tx.Signature)
	if err != nil || !valid {
		return errors.New("tanda tangan tidak valid")
	}
	switch tx.Type {
	case "TRANSFER":
		if !wallet.ValidAddress(tx.To) || tx.To == tx.From {
			return errors.New("penerima tidak valid")
		}
		if s.balances[tx.From] < tx.Amount+TransferFee {
			return errors.New("saldo tidak cukup")
		}
		s.balances[tx.From] -= tx.Amount + TransferFee
		s.balances[tx.To] += tx.Amount
		s.payFee(validator, TransferFee)
	case "STAKE":
		if s.balances[tx.From] < tx.Amount {
			return errors.New("saldo tidak cukup untuk stake")
		}
		s.balances[tx.From] -= tx.Amount
		info := s.stakes[tx.From]
		if info.Amount == 0 {
			info.StartTime = effectiveTime
			info.LastRewardTime = effectiveTime
			info.UnlockTime = effectiveTime + StakeLockDuration
		} else {
			total := info.Amount + tx.Amount
			info.UnlockTime = (info.UnlockTime*info.Amount + (effectiveTime+StakeLockDuration)*tx.Amount) / total
		}
		info.Amount += tx.Amount
		s.stakes[tx.From] = info
	case "UNSTAKE":
		info, ok := s.stakes[tx.From]
		if !ok || info.Amount < tx.Amount {
			return errors.New("stake tidak cukup")
		}
		unlock := info.UnlockTime
		if unlock == 0 {
			unlock = info.StartTime + StakeLockDuration
		}
		if effectiveTime < unlock {
			return errors.New("stake masih terkunci")
		}
		since := info.LastRewardTime
		if since == 0 {
			since = info.StartTime
		}
		reward := int64(0)
		if effectiveTime > since {
			reward = tx.Amount * AnnualAPRPercent * (effectiveTime - since) / (100 * SecondsInYear)
		}
		if s.total+reward > MaxSupply {
			reward = MaxSupply - s.total
		}
		info.Amount -= tx.Amount
		info.LastRewardTime = effectiveTime
		if info.Amount == 0 {
			delete(s.stakes, tx.From)
		} else {
			s.stakes[tx.From] = info
		}
		s.balances[tx.From] += tx.Amount + reward
		s.total += reward
	case "DEPLOY_TOKEN":
		if tx.TokenName == "" || tx.TokenSymbol == "" {
			return errors.New("nama dan simbol token wajib diisi")
		}
		if tx.Amount < MinTokenReserve {
			return errors.New("reserve awal minimal 5 NST")
		}
		if s.balances[tx.From] < tx.Amount+DeployTokenFee {
			return errors.New("saldo tidak cukup untuk deploy")
		}
		addr := GenerateContractAddress(tx.From, tx.Nonce)
		if tx.ContractAddress != "" && tx.ContractAddress != addr {
			return errors.New("contract address tidak cocok")
		}
		if _, exists := s.contracts[addr]; exists {
			return errors.New("kontrak sudah ada")
		}
		s.balances[tx.From] -= tx.Amount + DeployTokenFee
		s.payFee(validator, DeployTokenFee)
		s.contracts[addr] = &TokenContract{
			ContractAddress: addr,
			Name:            tx.TokenName, Symbol: tx.TokenSymbol,
			TotalSupply: TokenSupply, Creator: tx.From,
			ReserveNST: tx.Amount,
			Balances:   map[string]int64{addr: TokenSupply},
		}
	case "TRANSFER_TOKEN":
		if !wallet.ValidAddress(tx.To) || tx.To == tx.From {
			return errors.New("penerima tidak valid")
		}
		contract, ok := s.contracts[tx.ContractAddress]
		if !ok {
			return errors.New("kontrak token tidak ditemukan")
		}
		if contract.Balances[tx.From] < tx.Amount {
			return errors.New("saldo token tidak cukup")
		}
		if s.balances[tx.From] < TransferTokenFee {
			return errors.New("saldo tidak cukup untuk fee transfer token")
		}
		contract.Balances[tx.From] -= tx.Amount
		contract.Balances[tx.To] += tx.Amount
		s.balances[tx.From] -= TransferTokenFee
		s.payFee(validator, TransferTokenFee)

	case "SWAP_TOKEN":
		contract, ok := s.contracts[tx.ContractAddress]
		if !ok {
			return errors.New("kontrak token tidak ditemukan")
		}
		pool := contract.Balances[contract.ContractAddress]
		if tx.Amount <= 0 || pool <= 0 || contract.ReserveNST <= 0 {
			return errors.New("swap tidak valid")
		}
		if tx.To == "BUY" {
			if s.balances[tx.From] < tx.Amount {
				return errors.New("saldo tidak cukup")
			}
			fee := tx.Amount * SwapFeeBps / 10000
			net := tx.Amount - fee
			out := new(big.Int).Div(new(big.Int).Mul(big.NewInt(pool), big.NewInt(net)), big.NewInt(contract.ReserveNST+net)).Int64()
			if out <= 0 || out >= pool || out < tx.MinOut {
				return errors.New("output swap di bawah minimum")
			}
			s.balances[tx.From] -= tx.Amount
			contract.ReserveNST += net
			contract.Balances[contract.ContractAddress] -= out
			contract.Balances[tx.From] += out
			s.payFee(validator, fee)
		} else if tx.To == "SELL" {
			if contract.Balances[tx.From] < tx.Amount {
				return errors.New("saldo token tidak cukup")
			}
			gross := new(big.Int).Div(new(big.Int).Mul(big.NewInt(contract.ReserveNST), big.NewInt(tx.Amount)), big.NewInt(pool+tx.Amount)).Int64()
			fee := gross * SwapFeeBps / 10000
			out := gross - fee
			if out <= 0 || out < tx.MinOut {
				return errors.New("output swap di bawah minimum")
			}
			contract.Balances[tx.From] -= tx.Amount
			contract.Balances[contract.ContractAddress] += tx.Amount
			contract.ReserveNST -= gross
			s.balances[tx.From] += out
			s.payFee(validator, fee)
		} else {
			return errors.New("arah swap harus BUY atau SELL")
		}
	default:
		return errors.New("tipe transaksi tidak dikenal")
	}
	s.nonces[tx.From]++
	if s.total >= PoWTransitionSupply {
		s.posActive = true
	}
	return nil
}

func (bc *Blockchain) AddTransaction(from, to string, amount int64, txType, pubKey, signature, contractAddr, tokenName, tokenSymbol string, nonce, minOut int64) (Transaction, error) {
	if len(bc.PendingTxs) >= MaxTxPerBlock {
		return Transaction{}, errors.New("mempool penuh")
	}
	tx := Transaction{
		From: from, To: to, Amount: amount, Type: txType,
		Timestamp: time.Now().Unix(), Nonce: nonce,
		PublicKey: pubKey, Signature: signature,
		ContractAddress: contractAddr, TokenName: tokenName, TokenSymbol: tokenSymbol, MinOut: minOut,
	}
	tx.ID = txID(tx)
	s := bc.cloneState()
	for _, pending := range bc.PendingTxs {
		if err := s.applyTx(pending, pending.Timestamp, ""); err != nil {
			return Transaction{}, fmt.Errorf("mempool tidak valid: %w", err)
		}
	}
	if err := s.applyTx(tx, tx.Timestamp, ""); err != nil {
		return Transaction{}, err
	}
	bc.PendingTxs = append(bc.PendingTxs, tx)
	return tx, nil
}
