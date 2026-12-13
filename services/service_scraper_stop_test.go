package services

import "testing"

func TestStopAtBlockCnt(t *testing.T) {
	tests := []struct {
		name           string
		next, stop     uint64
		blockCnt, want int
		done           bool
	}{
		{"far from the stop", 1000, 2269848, 2000, 2000, false},
		{"round would pass the stop", 2269000, 2269848, 2000, 849, false},
		{"one block left", 2269848, 2269848, 2000, 1, false},
		{"stop reached", 2269849, 2269848, 2000, 0, true},
		{"long past the stop", 3000000, 2269848, 2000, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, done := stopAtBlockCnt(tt.next, tt.stop, tt.blockCnt)
			if got != tt.want || done != tt.done {
				t.Errorf("stopAtBlockCnt(%d, %d, %d) = %d, %v; want %d, %v", tt.next, tt.stop, tt.blockCnt, got, done, tt.want, tt.done)
			}
		})
	}
}

func TestSetChainStopAt(t *testing.T) {
	s := NewScrapeService(nil, "none", []string{"mainnet", "gnosis"}, 14, 2000)
	s.SetChainStopAt("mainnet", 2269848)
	if s.stopAt["mainnet"] != 2269848 {
		t.Errorf("mainnet stop = %d", s.stopAt["mainnet"])
	}
	if _, ok := s.stopAt["gnosis"]; ok {
		t.Error("gnosis has a stop")
	}
}
