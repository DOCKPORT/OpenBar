package main

import "testing"

func replayRiskFixture(t *testing.T) *application {
	t.Helper()
	a := testApp()
	a.bars = fakeBars(50, 3600000)
	for i := range a.bars {
		b := &a.bars[i]
		b.O, b.H, b.L, b.C = 100, 101, 99, 100
	}
	a.bars[33].H, a.bars[33].C = 106, 105
	a.bars[35].H, a.bars[35].C = 121, 120
	a.cutAt(30)
	a.replayOrder(1)
	if len(a.replay.sim.Positions) != 1 {
		t.Fatal("missing replay position")
	}
	return a
}

func TestReplayRewindPeak(t *testing.T) {
	a := replayRiskFixture(t)
	sim := &a.replay.sim
	a.replayStep(3)
	peak := sim.PeakEquity
	a.replayStep(4)
	if sim.PeakEquity <= peak {
		t.Fatal("did not reach a higher peak")
	}
	a.replayStep(-4)
	if sim.PeakEquity != peak || sim.Marks[""] != 105 {
		t.Fatalf("at bar 33 got peak %v and marks %v, want %v at 105", sim.PeakEquity, sim.Marks, peak)
	}
}
