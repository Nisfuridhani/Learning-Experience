package blockchain

import "testing"

func TestTryAdoptChain(t *testing.T) {
	full, err := LoadBlockchainFromFile("../chain_data.json")
	if err != nil {
		t.Skip("chain_data.json tidak ada:", err)
	}
	if len(full.Chain) < 3 {
		t.Skip("rantai terlalu pendek")
	}
	// Node lokal ketinggalan: cuma punya 2 blok pertama
	local := &Blockchain{
		Chain:      append([]Block{}, full.Chain[:2]...),
		Balances:   map[string]int64{},
		Stakes:     map[string]StakeInfo{},
		Contracts:  map[string]*TokenContract{},
		Nonces:     map[string]int64{},
		PendingTxs: []Transaction{},
	}
	s, ok := replayChain(local.Chain)
	if !ok {
		t.Fatal("replay 2 blok gagal")
	}
	local.Balances, local.Stakes, local.Contracts, local.Nonces = s.balances, s.stakes, s.contracts, s.nonces
	local.TotalCirculating, local.PoSActivated = s.total, s.posActive

	if local.TryAdoptChain(full.Chain[:2]) {
		t.Fatal("rantai sama panjang tidak boleh diadopsi")
	}
	tampered := append([]Block{}, full.Chain...)
	tampered[len(tampered)-1].Validator = "NSTpenipu"
	if local.TryAdoptChain(tampered) {
		t.Fatal("rantai hasil utak-atik tidak boleh diadopsi")
	}
	if !local.TryAdoptChain(full.Chain) {
		t.Fatal("rantai peer yang valid dan lebih panjang harus diadopsi")
	}
	if !local.IsChainValid() {
		t.Fatal("setelah adopsi rantai harus valid")
	}
	if local.TotalCirculating != full.TotalCirculating {
		t.Fatalf("suplai beda: %d vs %d", local.TotalCirculating, full.TotalCirculating)
	}
	t.Logf("adopsi OK: %d blok, suplai %d", len(local.Chain), local.TotalCirculating)
}
