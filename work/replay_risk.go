package main

import "candle/market"

// Keep the previous risk figures only for bars that change them. Stepping
// back already stops at the newest trade, order or loop boundary.
type replayRisk struct {
	at   int64
	peak float64
	dd   float64
}

func (r *replayState) advanceAccount(b market.Bar) {
	before := replayRisk{at: b.T, peak: r.sim.PeakEquity, dd: r.sim.MaxDDPct}
	r.sim.onBar("", b)
	if r.sim.PeakEquity != before.peak || r.sim.MaxDDPct != before.dd {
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
		r.sim.PeakEquity, r.sim.MaxDDPct = prev.peak, prev.dd
		r.risk = r.risk[:i]
	}
	r.sim.mark("", b.C)
}
