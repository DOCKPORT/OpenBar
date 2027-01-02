package main

import (
	"path/filepath"
	"testing"
)

// LockScaleRatio zooms the price axis with the time axis, but only when the
// axis is held by hand: an automatic one goes on fitting the bars in sight,
// and ratioZoom takes it as it is rather than fixing it.
func TestLockScaleRatioZoomsBothAxes(t *testing.T) {
	a := testApp()
	a.plotH = 400
	a.axis = axis{h: 400, top: 0.1, bottom: 0.9}
	a.set.Chart.LockScaleRatio = true

	// Before a frame has shown prices, nothing is held by hand.
	a.scale = prices{}
	a.ratioZoom(0.5, a.plotH/2)
	if a.scale != (prices{}) {
		t.Fatalf("an axis with nothing shown was zoomed: %+v", a.scale)
	}

	// Prices on screen must not turn an automatic axis into a held-by-hand
	// one: this is the case the first version of this missed.
	a.scale = prices{}
	a.shown = prices{lo: 100, hi: 200}
	a.ratioZoom(0.5, a.plotH/2)
	if a.scale.manual || a.scale != (prices{}) {
		t.Fatalf("an automatic axis was held by hand by ratioZoom: %+v", a.scale)
	}

	// Held by hand, the price range narrows about the price under the pointer.
	a.scale = prices{manual: true, lo: 100, hi: 200}
	a.shown = prices{lo: 100, hi: 200}
	before := a.scale
	a.ratioZoom(0.5, a.plotH/2)
	if a.scale == before {
		t.Fatalf("a manual scale was not zoomed by ratioZoom")
	}
	if !(a.scale.lo > before.lo && a.scale.hi < before.hi) {
		t.Fatalf("zoomed to lo %v hi %v, want both ends inside", a.scale.lo, a.scale.hi)
	}

	// Off, the price axis is left to its own.
	a.set.Chart.LockScaleRatio = false
	held := a.scale
	a.ratioZoom(0.25, a.plotH/2)
	if a.scale != held {
		t.Fatalf("ratioZoom zoomed with LockScaleRatio off: %+v, want %+v", a.scale, held)
	}
}

// 锁定价格标尺比率 and 自动缩放价格 are inverses: turning one on turns the
// other off.
func TestLockScaleRatioIsInverseOfAutoScale(t *testing.T) {
	a := testApp()
	a.file = filepath.Join(t.TempDir(), "settings.json")
	a.shown = prices{lo: 100, hi: 200}

	// 自动缩放价格 on: an automatic axis, the ratio's lock off.
	a.setAutoScale(true)
	if a.scale.manual {
		t.Fatalf("自动缩放价格 on left the axis held: %+v", a.scale)
	}
	if a.set.Chart.LockScaleRatio {
		t.Fatal("自动缩放价格 on left 锁定价格标尺比率 on")
	}

	// Turning the ratio's lock on holds the axis, so auto is off.
	a.setLockScaleRatio(true)
	if !a.set.Chart.LockScaleRatio {
		t.Fatal("锁定价格标尺比率 did not turn on")
	}
	if !a.scale.manual {
		t.Fatalf("锁定价格标尺比率 on left 自动缩放价格 on: %+v", a.scale)
	}

	// Turning auto back on releases the axis and clears the lock.
	a.setAutoScale(true)
	if a.scale.manual {
		t.Fatalf("自动缩放价格 on left the axis held: %+v", a.scale)
	}
	if a.set.Chart.LockScaleRatio {
		t.Fatal("自动缩放价格 on left 锁定价格标尺比率 on")
	}

	// 自动缩放价格 off holds the axis, which keeps the ratio's own move legal.
	a.setAutoScale(false)
	if !a.scale.manual {
		t.Fatalf("自动缩放价格 off left an automatic axis: %+v", a.scale)
	}
}
