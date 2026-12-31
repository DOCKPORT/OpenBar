package main

import (
	"math/rand/v2"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"candle/lang"
)

// Where the replay starts, after TradingView's: at a bar clicked, a date
// typed, the first bar there is, or one at random. The way last picked is
// what 回放 and the replay bar's button do from then on.

const (
	replayDate   = "date"
	replayFirst  = "first"
	replayRandom = "random"
)

var diceIcon = svg("<rect x='2.5' y='2.5' width='11' height='11' rx='2'/><circle cx='5.6' cy='5.6' r='.9' fill='currentColor'/><circle cx='8' cy='8' r='.9' fill='currentColor'/><circle cx='10.4' cy='10.4' r='.9' fill='currentColor'/>")

// replayMode is a way to pick a replay's start, by its settings.ReplayMode,
// and what the replay's bar says of it.
type replayMode struct {
	key, name, button, tip string
	icon                   *ui.SVG
}

var replayModes = []replayMode{
	{"", "选择 K 线", "切到此处", "重新选一根K线开始回放", scissorIcon},
	{replayDate, "选择日期", "选择日期", "重新选起点开始回放", calendarIcon},
	{replayFirst, "最早可用日期", "最早可用日期", "重新选起点开始回放", flagLine},
	{replayRandom, "随机 K 线", "随机 K 线", "重新选起点开始回放", diceIcon},
}

// beginReplay starts the chart's replay the way mode says, or takes the one
// running to a new start, and keeps mode for the next.
func (a *application) beginReplay(mode string) {
	if len(a.live()) < 2 || a.replay.restoring() {
		return
	}
	if a.set.ReplayMode != mode {
		a.set.ReplayMode = mode
		a.save()
	}
	n := len(a.loaded())
	switch mode {
	case replayDate:
		if !a.replay.active { // the bar with the other ways stays if no date is given
			a.startPicking()
		}
		a.openDate(a.cell)
	case replayFirst:
		a.startPicking()
		a.cutAt(0)
	case replayRandom:
		a.startPicking()
		a.cutAt(rand.IntN(n * 9 / 10)) // the last tenth left to play
	default:
		a.startPicking()
	}
}

// readGoto is the time s names in the chart's zone. For a replay on bars of
// a day or longer it is that day's end: a session opens within its date.
func (a *application) readGoto(s string) (int64, bool) {
	s = strings.Join(strings.Fields(s), " ")
	for _, l := range gotoLayouts {
		if t, err := time.ParseInLocation(l, s, a.set.Chart.loc()); err == nil {
			if a.gotoReplay != nil && a.intervalMs() >= dayMs {
				t = t.AddDate(0, 0, 1).Add(-time.Millisecond)
			}
			return t.UnixMilli(), true
		}
	}
	return 0, false
}

// submitReplayDate starts the replay at the date typed.
func (a *application) submitReplayDate() {
	at, ok := a.readGoto(a.gotoText)
	if !ok {
		a.gotoErr = lang.T(gotoFormat)
		return
	}
	a.gotoOpen, a.gotoErr = false, ""
	a.replayAtTime(at)
}

// replayAtTime starts the replay at the bar holding at, or takes the one
// running there, older bars asked for as they are needed.
func (a *application) replayAtTime(at int64) {
	live := a.live()
	at = min(at, live[len(live)-2].T)
	a.replayFrom(&replayPending{at: at + 1, step: a.interval})
}

// replayModeButton opens the menu of the ways to pick the replay's start.
func (a *application) replayModeButton(t *ui.Theme, k palette, icon *ui.SVG, size float32) ui.Element {
	owner, r := a.cell, &a.replay
	b := ui.ButtonBase().Key("replay-mode").Style(mygostyle.Width(20), mygostyle.Height(30), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Radius(6), mygostyle.Cursor(mygostyle.CursorPointer), mygostyle.Hover(mygostyle.Background(k.hover))).
		Label(lang.T("回放起点")).Tooltip(lang.T("回放起点"))
	b.Children(func() {
		i := ui.Icon(icon).Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.TextColor(t.Text))
		if icon == chevronIcon {
			i.Style(mygostyle.Rotate(-90))
		}
	})
	b.OnClick(func() { a.setPopup(&r.modeMenu, !r.modeMenu) })
	a.popover(b, a.popup(&r.modeMenu), func(panel ui.Element, m *menuKeys) {
		ui.Column().Style(mygostyle.Width(190), mygostyle.Padding(4), mygostyle.Gap(2)).Children(func() {
			for _, mode := range replayModes {
				row := m.row(paperChoice(t, k, "replay-mode-"+mode.key, lang.T(mode.name), mode.key == a.set.ReplayMode, false))
				if a.phone {
					row.Style(mygostyle.Height(40))
				}
				row.OnClick(func() {
					a.setPopup(&r.modeMenu, false)
					a.on(owner, func() { a.beginReplay(mode.key) })
				})
			}
		})
	})
	return b
}
