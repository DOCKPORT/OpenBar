package main

import (
	"testing"
	"time"
)

// Each way of the replay bar's menu starts the replay where it says, and 回放
// starts the next one the way last picked.
func TestReplayStartModes(t *testing.T) {
	a := savedApp(t)
	tt := newTester(a, false)
	n := len(a.bars)
	r := &a.replay
	pick := func(mode string) {
		t.Helper()
		click(t, tt, "回放起点")
		click(t, tt, mode)
	}
	click(t, tt, "回放")
	shot(t, tt, "modes-picking")
	pick("最早可用日期")
	if !r.active || r.picking || r.cut != 0 || len(r.full) != n {
		t.Fatalf("first: active %v, picking %v, cut %d of %d", r.active, r.picking, r.cut, len(r.full))
	}
	pick("随机 K 线")
	if !r.active || r.picking || r.atEnd() {
		t.Fatalf("random: active %v, picking %v, cut %d", r.active, r.picking, r.cut)
	}
	click(t, tt, "退出回放")
	a.set = loadSettings(a.file)
	click(t, tt, "回放")
	if a.set.ReplayMode != replayRandom || !r.active || r.picking {
		t.Fatalf("回放 again in %q: active %v, picking %v", a.set.ReplayMode, r.active, r.picking)
	}
	click(t, tt, "回放起点")
	shot(t, tt, "modes-menu")
	click(t, tt, "选择日期")
	a.gotoText = time.UnixMilli(r.full[300].T + 60_000).In(a.set.Chart.loc()).Format(gotoLayouts[0])
	shot(t, tt, "modes-date")
	click(t, tt, "开始回放")
	if a.gotoOpen || r.restoring() || r.cut != 300 || len(a.bars) != 301 {
		t.Fatalf("date: open %v, restoring %v, cut %d, %d bars", a.gotoOpen, r.restoring(), r.cut, len(a.bars))
	}
	shot(t, tt, "modes-bar")
	pick("选择 K 线")
	if !r.picking || a.set.ReplayMode != "" {
		t.Fatalf("bar: picking %v, mode %q", r.picking, a.set.ReplayMode)
	}
}
