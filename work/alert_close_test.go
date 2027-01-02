package main

import (
	"strings"
	"testing"
	"time"

	"candle/market"
	"candle/pine"
)

// Like Bitget, some live feeds signal a new bar without a separate close
// event for the old one. A Pine condition must still see the old bar close.
func TestPineAlertClosesOnStreamRollover(t *testing.T) {
	a, _ := customApp(t)
	a.bars = levelBars(hourMs)
	script, err := pine.Compile(`//@version=6
indicator("Close signal", overlay=true)
alertcondition(barstate.isconfirmed and close > 1010, "BUY", "BUY {{time}} {{close}}")`)
	if err != nil {
		t.Fatal(err)
	}
	kind := scriptKind("pine:Close signal", script, "", "")
	customs[kind.key] = &kind
	desk := deskOf(a)
	a.addAlert(priceAlert{Symbol: a.symbol, Interval: a.interval, Cond: "cond", IndKind: kind.key, NoSound: true})
	tt := newTester(a, true)
	start := a.bars[len(a.bars)-1].T
	stream(a, a.cell, a.bars, func(hear func(int, float64)) {
		hear(0, 1020)
		if len(*desk) != 0 {
			t.Fatalf("fired on open bar: %q", *desk)
		}
		hear(1, 1005)
		tt.Frame()
		if len(*desk) != 1 || !strings.Contains((*desk)[0], "BUY "+time.UnixMilli(start).UTC().Format(time.RFC3339)+" 1020.00") {
			t.Fatalf("expected one alert with the closed bar's time and price: %q", *desk)
		}
		hear(1, 1025)
		if len(*desk) != 1 {
			t.Fatalf("fired on open new bar: %q", *desk)
		}
		hear(2, 1000)
		if len(*desk) != 2 {
			t.Fatalf("second bar did not close exactly once: %q", *desk)
		}
	})
}

// closeAlertFixture sets up a synthetic chart and a Pine alert with no
// external notification or market traffic.
func closeAlertFixture(t *testing.T, code, cond string, once bool, extra alertAnds) (*application, *[]string) {
	t.Helper()
	a, _ := customApp(t)
	a.bars = levelBars(hourMs)
	script, err := pine.Compile("//@version=6\nindicator(\"Close fixture\", overlay=true)\n" + code)
	if err != nil {
		t.Fatal(err)
	}
	kind := scriptKind("pine:Close fixture", script, "", "")
	customs[kind.key] = &kind
	desk := deskOf(a)
	a.addAlert(priceAlert{Symbol: a.symbol, Interval: a.interval, Cond: cond, IndKind: kind.key, NoSound: true, Once: once, And: extra})
	return a, desk
}

func alertTick(a *application, state *streamAlertState, t int64, close float64, closed bool) {
	b := market.Bar{T: t, O: 1000, C: close, H: max(1000, close), L: min(1000, close), V: 1}
	a.bars, _ = merge(a.bars, []market.Bar{b})
	a.checkStreamIndicatorAlerts(a.symbol, a.interval, a.bars, t, closed, state)
}

func TestPineAlertExplicitCloseAndLateUpdate(t *testing.T) {
	a, desk := closeAlertFixture(t, `alertcondition(barstate.isconfirmed and close > 1010, "EXIT", "EXIT")`, "cond", false, alertAnds{})
	var state streamAlertState
	start := a.bars[len(a.bars)-1].T
	alertTick(a, &state, start, 1020, false)
	if len(*desk) != 0 {
		t.Fatal("open bar fired")
	}
	alertTick(a, &state, start, 1020, true)
	if len(*desk) != 1 {
		t.Fatalf("explicit close fired %d times", len(*desk))
	}
	alertTick(a, &state, start, 1020, true)
	alertTick(a, &state, start, 1021, false)
	alertTick(a, &state, start+hourMs, 1025, false)
	alertTick(a, &state, start, 1021, true)
	if len(*desk) != 1 {
		t.Fatalf("duplicate or late close fired: %q", *desk)
	}
	alertTick(a, &state, start+hourMs, 1025, true)
	if len(*desk) != 2 || a.set.Alerts[0].LastBarT != start+hourMs {
		t.Fatalf("next explicit close lost: %q", *desk)
	}
}

func TestPineAlertRolloverDoesNotReplayHistory(t *testing.T) {
	a, desk := closeAlertFixture(t, `alertcondition(barstate.isconfirmed and close > 1010, "BUY", "BUY")`, "cond", false, alertAnds{})
	var state streamAlertState
	start := a.bars[len(a.bars)-1].T
	a.bars[len(a.bars)-1].C = 1020
	// No observed open update for the historical bar on a fresh connection.
	alertTick(a, &state, start+hourMs, 1020, false)
	if len(*desk) != 0 {
		t.Fatal("historical bar fired on connection")
	}
	state = streamAlertState{} // reconnect after history refresh
	alertTick(a, &state, start+2*hourMs, 1020, false)
	if len(*desk) != 0 {
		t.Fatal("previous connection's bar fired after reconnect")
	}
	alertTick(a, &state, start+3*hourMs, 1000, false)
	if len(*desk) != 1 || a.set.Alerts[0].LastBarT != start+2*hourMs {
		t.Fatalf("observed bar did not close: %q", *desk)
	}
}

func TestPineAlertRolloverCallAndOnce(t *testing.T) {
	a, desk := closeAlertFixture(t, `if barstate.isconfirmed and close > 1010
    alert("ONCE", alert.freq_once_per_bar_close)`, "call", true, alertAnds{})
	var state streamAlertState
	start := a.bars[len(a.bars)-1].T
	alertTick(a, &state, start, 1020, false)
	if len(*desk) != 0 {
		t.Fatal("alert() fired before closure")
	}
	alertTick(a, &state, start+hourMs, 1025, false)
	if len(*desk) != 1 || !strings.Contains((*desk)[0], "ONCE") || a.set.Alerts[0].Active {
		t.Fatalf("one-shot close not delivered: %q", *desk)
	}
	alertTick(a, &state, start+2*hourMs, 1025, false)
	if len(*desk) != 1 {
		t.Fatal("one-shot fired again")
	}
}

func TestPineAlertIntrabarStillFires(t *testing.T) {
	a, desk := closeAlertFixture(t, `alertcondition(close > 1010, "BUY", "BUY")`, "cond", false, alertAnds{})
	var state streamAlertState
	start := a.bars[len(a.bars)-1].T
	alertTick(a, &state, start, 1020, false)
	if len(*desk) != 1 {
		t.Fatal("intrabar alert no longer fires")
	}
	alertTick(a, &state, start+hourMs, 1000, false)
	if len(*desk) != 1 {
		t.Fatal("intrabar alert repeated on inferred close")
	}
}

func TestPineAlertCombinedRollover(t *testing.T) {
	a, desk := closeAlertFixture(t, `alertcondition(barstate.isconfirmed and close > 1010, "BUY", "BUY")`, "cond", false, and(alertPart{Price: 1015, Cond: "above"}))
	var state streamAlertState
	start := a.bars[len(a.bars)-1].T
	alertTick(a, &state, start, 1020, false)
	if len(*desk) != 0 {
		t.Fatal("combined alert fired on open bar")
	}
	alertTick(a, &state, start+hourMs, 1000, false)
	if len(*desk) != 1 || a.set.Alerts[0].LastBarT != start {
		t.Fatalf("combined alert missed prior close: %q", *desk)
	}
}
