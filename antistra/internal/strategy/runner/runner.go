package runner

import (
	"antistra/internal/alerts"
	"antistra/internal/market"
	"antistra/internal/models"
	"antistra/internal/store"
	"antistra/internal/strategy/dag"
	"antistra/internal/strategy/runtime"
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

type Runner struct {
	strategyStore store.StrategyStore
	marketStore   store.MarketStore
	alertManager  *alerts.AlertManager
	runtimes      map[string]*runtime.Runtime
}

func NewRunner(s store.StrategyStore, m store.MarketStore, a *alerts.AlertManager) *Runner {
	return &Runner{
		strategyStore: s,
		marketStore:   m,
		alertManager:  a,
		runtimes:      make(map[string]*runtime.Runtime),
	}
}

// Start runs the main loop
func (r *Runner) Start(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second) // Check every 10s for demo
	defer ticker.Stop()

	log.Println("Strategy Runner started...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Strategy Runner stopping...")
			return
		case <-ticker.C:
			if err := r.runCycle(ctx); err != nil {
				log.Printf("Error in runner cycle: %v", err)
			}
		}
	}
}

func (r *Runner) runCycle(ctx context.Context) error {
	strategies, err := r.strategyStore.List(ctx)
	if err != nil {
		return fmt.Errorf("failed to list strategies: %w", err)
	}

	for _, strat := range strategies {
		if strat.Status != models.StrategyStatusActive {
			continue
		}

		if err := r.processStrategy(ctx, strat); err != nil {
			log.Printf("Failed to process strategy %s: %v", strat.ID, err)
		}
	}
	return nil
}

func (r *Runner) processStrategy(ctx context.Context, strat *models.Strategy) error {
	// 1. Get Runtime (or create)
	rt, exists := r.runtimes[strat.ID]
	if !exists {
		var err error
		rt, err = runtime.NewRuntime(strat.ID, strat.DAG)
		if err != nil {
			return err
		}
		r.runtimes[strat.ID] = rt
	}

	// 2. Identify required symbols from Input nodes
	inputs := findInputNodes(strat.DAG)
	if len(inputs) == 0 {
		return nil
	}

	for _, input := range inputs {
		symbol, ok := input.Params["symbol"].(string)
		if !ok {
			symbol = "BTCUSDT"
		}

		// 3. Fetch latest 100 bars (Warmup + Latest)
		// We fetch more bars to ensure we have enough after resampling
		bars, err := r.marketStore.GetRecentBars(ctx, symbol, 100)
		if err != nil {
			log.Printf("Failed to get bars for %s: %v", symbol, err)
			continue
		}

		if len(bars) == 0 {
			continue
		}

		// 4. Handle Resampling if strategy has a specific timeframe
		var evalBars []models.Bar
		if strat.Timeframe != "" && strat.Timeframe != "1m" {
			tf, err := parseTimeframe(strat.Timeframe)
			if err != nil {
				log.Printf("Invalid strategy timeframe %s: %v", strat.Timeframe, err)
				evalBars = bars // Fallback to 1m
			} else {
				resampler := market.NewResampler(tf)
				for _, b := range bars {
					// Convert models.Bar to market.Bar for the resampler
					resampler.Push(market.Bar{
						Symbol:    b.Symbol,
						Open:      b.Open,
						High:      b.High,
						Low:       b.Low,
						Close:     b.Close,
						Volume:    b.Volume,
						Timestamp: b.Timestamp,
					})
				}
				// Get closed bars and currently forming bar
				for {
					select {
					case b := <-resampler.ClosedBarChan:
						evalBars = append(evalBars, models.Bar{
							Symbol:    b.Symbol,
							Open:      b.Open,
							High:      b.High,
							Low:       b.Low,
							Close:     b.Close,
							Volume:    b.Volume,
							Timestamp: b.Timestamp,
						})
					default:
						// No more closed bars, get the forming one
						if forming := resampler.Flush(); forming != nil {
							evalBars = append(evalBars, models.Bar{
								Symbol:    forming.Symbol,
								Open:      forming.Open,
								High:      forming.High,
								Low:       forming.Low,
								Close:     forming.Close,
								Volume:    forming.Volume,
								Timestamp: forming.Timestamp,
							})
						}
						goto ResampleDone
					}
				}
			ResampleDone:
			}
		} else {
			evalBars = bars
		}

		if len(evalBars) == 0 {
			continue
		}

		// 5. Warmup (Silent) - Use all but the last bar
		for i := 0; i < len(evalBars)-1; i++ {
			tick := barToTick(evalBars[i])
			rt.Evaluate(tick)
		}

		// 6. Real Eval (Latest)
		latestBar := evalBars[len(evalBars)-1]
		tick := barToTick(latestBar)

		signal, err := rt.Evaluate(tick)
		if err != nil {
			continue
		}

		if signal != nil {
			signal.StrategyID = strat.ID
			signal.Symbol = symbol
			signal.Timestamp = time.Now()

			// Process Alert
			if err := r.alertManager.ProcessSignal(ctx, *signal); err != nil {
				log.Printf("Failed to process alert: %v", err)
			}
		}
	}

	return nil
}

func findInputNodes(g *dag.Graph) []*dag.Node {
	var inputs []*dag.Node
	for _, n := range g.Nodes {
		if n.Type == dag.NodeTypeInput {
			inputs = append(inputs, n)
		}
	}
	return inputs
}

func barToTick(b models.Bar) models.Tick {
	return models.Tick{
		Symbol:    b.Symbol,
		Price:     b.Close,
		Volume:    b.Volume,
		Timestamp: b.Timestamp,
	}
}

func parseTimeframe(tf string) (time.Duration, error) {
	tf = strings.ToLower(tf)
	if strings.HasSuffix(tf, "m") {
		d, err := time.ParseDuration(tf)
		if err == nil {
			return d, nil
		}
	} else if strings.HasSuffix(tf, "h") {
		d, err := time.ParseDuration(tf)
		if err == nil {
			return d, nil
		}
	} else if strings.HasSuffix(tf, "d") {
		// time.ParseDuration doesn't support "d"
		val := strings.TrimSuffix(tf, "d")
		var days int
		if _, err := fmt.Sscanf(val, "%d", &days); err == nil {
			return time.Duration(days) * 24 * time.Hour, nil
		}
	}
	return 0, fmt.Errorf("unsupported timeframe: %s", tf)
}
