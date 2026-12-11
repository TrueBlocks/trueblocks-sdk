package services

import "testing"

func TestScrapeServiceChainBlockCnt(t *testing.T) {
	s := NewScrapeService(nil, "none", []string{"mainnet", "gnosis"}, 300, 2000)
	s.SetChainBlockCnt("gnosis", 10000)
	if got := s.blockCntFor("mainnet"); got != 2000 {
		t.Errorf("mainnet = %d, want 2000", got)
	}
	if got := s.blockCntFor("gnosis"); got != 10000 {
		t.Errorf("gnosis = %d, want 10000", got)
	}
}
