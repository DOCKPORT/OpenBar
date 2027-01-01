package main

import "candle/market"

// Keep the old high-water mark only for bars that change it. Stepping
// back already stops at the newest trade, order or loop boundary.
type replayRisk struct {
	at   int64
	peak float64
}

func (r *replayState) advanceAccount(b market.Bar) {
	before := replayRisk{at: b.T, peak: r.sim.PeakEquity}
	r.sim.onBar("", b)
	if r.sim.PeakEquity != before.peak {
		r.risk = append(r.risk, before)
	}
}

func (r *replayState) rewindAccount(b market.Bar) {
	for len(r.risk) > 0 {
		i := len(r.risk) - 1
		prev := r.risk[i]
		if prev.at <= b.T {
			break
		}
		r.sim.PeakEquity = prev.peak
		r.risk = r.risk[:i]
	}
	r.sim.mark("", b.C)
}
