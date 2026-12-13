package services

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/logger"
	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/types"
	sdk "github.com/TrueBlocks/trueblocks-sdk/v6"
)

// ScrapeService implements Servicer, Pauser, and Restarter interfaces
type ScrapeService struct {
	paused        bool
	logger        *slog.Logger
	initMode      string
	configTargets []string
	sleep         int
	blockCnt      int
	chainBlockCnt map[string]int
	stopAt        map[string]uint64
	stopped       map[string]bool
	ctx           context.Context
	cancel        context.CancelFunc
}

func NewScrapeService(logger *slog.Logger, initMode string, configTargets []string, sleep int, blockCnt int) *ScrapeService {
	ctx, cancel := context.WithCancel(context.Background())
	return &ScrapeService{
		logger:        initializeLogger(logger),
		initMode:      initMode,
		configTargets: configTargets,
		sleep:         sleep,
		blockCnt:      blockCnt,
		chainBlockCnt: map[string]int{},
		stopAt:        map[string]uint64{},
		stopped:       map[string]bool{},
		ctx:           ctx,
		cancel:        cancel,
	}
}

// SetChainBlockCnt makes the scraper scrape blockCnt blocks per round on chain,
// in place of the service-wide count.
func (s *ScrapeService) SetChainBlockCnt(chain string, blockCnt int) {
	s.chainBlockCnt[chain] = blockCnt
}

// SetChainStopAt makes the scraper stop scraping chain once it has indexed block stopAt.
// The other chains, and the service, keep running.
func (s *ScrapeService) SetChainStopAt(chain string, stopAt uint64) {
	s.stopAt[chain] = stopAt
}

// stopAtBlockCnt returns how many blocks to scrape this round when the next block to
// scrape is next and the scraper stops at block stop, and whether it has already passed stop.
func stopAtBlockCnt(next, stop uint64, blockCnt int) (int, bool) {
	if next > stop {
		return 0, true
	}
	return int(min(uint64(blockCnt), stop-next+1)), false
}

// blockCntFor returns the number of blocks to scrape per round on chain.
func (s *ScrapeService) blockCntFor(chain string) int {
	if cnt, ok := s.chainBlockCnt[chain]; ok {
		return cnt
	}
	return s.blockCnt
}

func (s *ScrapeService) Name() string {
	return "scraper"
}

func (s *ScrapeService) Initialize() error {
	s.logger.Info("Scraper initialization started")
	s.logger.Info("Initializing unchained index")

	if s.initMode != "none" {
		reports := make([]*scraperReport, 0, len(s.configTargets))
		for _, chain := range s.configTargets {
			if rep, err := s.initOneChain(chain); err != nil {
				if !strings.HasPrefix(err.Error(), "no record found in the Unchained Index") {
					s.logger.Warn("Warning", "msg", err)
				} else {
					s.logger.Warn("No record found in the Unchained Index for chain", "chain", chain)
				}
			} else {
				reports = append(reports, rep)
			}
		}

		for _, report := range reports {
			reportScrape(s.logger, report)
		}
	}
	s.logger.Info("Scraper initialization complete")
	return nil
}

func (s *ScrapeService) Process(ready chan bool) error {
	s.logger.Info("Starting scraper process", "sleep", s.sleep, "targets", s.configTargets)

	ready <- true
	runCount := 0

	for {
		select {
		case <-s.ctx.Done():
			s.logger.Info("Scrape service process stopping due to context cancellation")
			return nil
		default:
			if !s.IsPaused() {
				caughtUp := true
				for _, chain := range s.configTargets {
					if report, err := s.scrapeOneChain(chain); err != nil {
						s.logger.Warn("Error scraping chain", "chain", chain, "error", err)
						time.Sleep(1 * time.Second)
						continue
					} else if report == nil { // we may be paused
						continue
					} else {
						if report.Staged > (28 + 4) {
							caughtUp = false
						}
					}
				}
				if caughtUp {
					if runCount%5 == 0 || s.sleep > 10 {
						s.logger.Info("All chains caught up")
					}
					runCount++
					time.Sleep(time.Duration(s.sleep) * time.Second)
				} else {
					time.Sleep(1 * time.Second)
				}
			} else {
				time.Sleep(2 * time.Second)
			}
		}
	}
}

func (s *ScrapeService) IsPausable() bool {
	return true
}

func (s *ScrapeService) IsPaused() bool {
	return s.paused
}

func (s *ScrapeService) Pause() bool {
	s.paused = true
	return s.paused
}

func (s *ScrapeService) Unpause() bool {
	s.paused = false
	return s.paused
}

func (s *ScrapeService) Cleanup() {
	s.cancel()
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.logger.Info("Scraper service cleanup completed")
}

func (s *ScrapeService) Logger() *slog.Logger {
	return s.logger
}

func (s *ScrapeService) initOneChain(chain string) (*scraperReport, error) {
	defer func() {
		logger.SetLoggerWriter(io.Discard)
		_ = os.Setenv("TB_SCRAPE_HEADLESS", "")
	}()
	logger.SetLoggerWriter(os.Stderr)
	_ = os.Setenv("TB_SCRAPE_HEADLESS", "true")

	opts := sdk.InitOptions{
		Globals: sdk.Globals{
			Chain: chain,
		},
	}

	var err error
	var meta *types.MetaData
	switch s.initMode {
	case "all":
		_, meta, err = opts.InitAll()
	case "blooms":
		_, meta, err = opts.Init()
	}

	if err != nil {
		logger.Warn("Error during initialization", "error", err)
		return nil, err
	}

	// Generate a scraper report using the metadata
	report := reportScrapeRun(meta, chain, s.blockCntFor(chain))
	logger.Info("Initialization completed", "report", report)

	return report, nil
}

func (s *ScrapeService) scrapeOneChain(chain string) (*scraperReport, error) {
	defer func() {
		logger.SetLoggerWriter(io.Discard)
		_ = os.Setenv("TB_SCRAPE_HEADLESS", "")
		_ = os.Setenv("TB_SCRAPE_STOP_AT", "")
	}()
	logger.SetLoggerWriter(os.Stderr)
	_ = os.Setenv("TB_SCRAPE_HEADLESS", "true")

	if s.IsPaused() {
		s.logger.Debug("Scraper is paused, skipping scraping step")
		return nil, nil
	}

	blockCnt := s.blockCntFor(chain)
	if stop, ok := s.stopAt[chain]; ok {
		meta, err := sdk.GetMetaData(chain)
		if err != nil {
			return nil, err
		}
		cnt, done := stopAtBlockCnt(uint64(meta.NextIndexHeight()), stop, blockCnt)
		if done {
			if !s.stopped[chain] {
				s.logger.Info("Reached the stop-at block; no longer scraping", "chain", chain, "stopAt", stop)
				s.stopped[chain] = true
			}
			return nil, nil
		}
		blockCnt = cnt
		// chifra's progress message counts toward this block, not the chain's head
		_ = os.Setenv("TB_SCRAPE_STOP_AT", strconv.FormatUint(stop, 10))
	}

	opts := sdk.ScrapeOptions{
		BlockCnt: uint64(blockCnt),
		Globals: sdk.Globals{
			Chain: chain,
		},
	}

	if msg, meta, err := opts.ScrapeRunOnce(); err != nil {
		return nil, err
	} else {
		if len(msg) > 0 {
			s.logger.Info(msg[0].String())
		}
		return reportScrapeRun(meta, chain, blockCnt), nil
	}
}

// Compile-time interface checks
var (
	_ Servicer  = (*ScrapeService)(nil)
	_ Restarter = (*ScrapeService)(nil)
	_ Pauser    = (*ScrapeService)(nil)
)
