package main

import (
	"runtime"

	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"candle/lang"
)

// fullScreenKey toggles full screen. The Mac's F11 is the system's Show
// Desktop, so the Mac uses ⌃⌘F like its menu.
var fullScreenKey = func() fixedKey {
	if runtime.GOOS == "darwin" {
		return fixedKey{name: "全屏", keys: []ui.KeyShortcut{chord(ui.Ctrl|ui.Super, ui.KeyF)}}
	}
	return fixedKey{name: "全屏", keys: []ui.KeyShortcut{chord(0, ui.KeyF11)}}
}()

// fullHinted is whether a full-screen tip was shown once this run.
var fullHinted bool

var (
	// fullScreenIcon is the four outer corners (⛶), exitFullIcon pulls them in.
	fullScreenIcon = svg("<path d='M2 5.5V2h3.5M10.5 2H14v3.5M14 10.5V14h-3.5M5.5 14H2v-3.5' stroke-width='1.6'/>")
	exitFullIcon   = svg("<path d='M5.5 2v3.5H2M14 5.5h-3.5V2M10.5 14v-3.5H14M2 10.5h3.5V14' stroke-width='1.6'/>")
)

// systemBarsSetHidden and systemBarsSetStyle are swapped out in tests. On
// phones and tablets SetFullScreen on a window is a stub, so full screen
// hides the status bar and navigation bar with mygo.SystemBars instead.
var (
	systemBarsSetHidden = func(h bool) { mygo.SystemBars.SetHidden(h) }
	systemBarsSetStyle  = func(s mygo.BarStyle) { mygo.SystemBars.SetStyle(s) }
)

// watchWindowFullScreen binds a desktop window's OS full-screen callbacks
// once it has an os window. The OS is the truth: the green traffic light,
// the menu or a window manager's own key all report there. Mobile full
// screen is the app's own state (system bars hidden), not an OS window flag.
func (a *application) watchWindowFullScreen(w *chartWindow) {
	if a.mobile {
		return
	}
	hasOS := modelValue(a, func() bool { return w.os != nil })
	ui.DynamicOn(hasOS.Get, func(ok bool) {
		if !ok || w.osWatch {
			return
		}
		w.osWatch = true
		w.fullScreen = w.os.IsFullScreen()
		on := func(full bool) {
			sync := func() {
				w.fullScreen = full
				if full {
					a.showFullHint()
				}
				a.publishUI()
				if runtime.GOOS == "darwin" && w == a.mainWindow() {
					a.setMenu()
				}
			}
			if a.postModel != nil {
				a.postModel(sync)
			} else if a.post != nil {
				a.post(sync)
			} else {
				sync()
			}
		}
		offEnter := w.os.OnEnterFullScreen(func() { on(true) })
		offLeave := w.os.OnLeaveFullScreen(func() { on(false) })
		ui.OnCleanup(func() {
			offEnter()
			offLeave()
			w.osWatch = false
		})
	})
}

func (a *application) showFullHint() {
	if !fullHinted {
		fullHinted = true
		a.notify(lang.F("已进入全屏，按 %s 退出", fullScreenKey.String()), "")
	}
}

// toggleFullScreen switches full screen of the window at hand: the OS
// window on desktop, the system bars on mobile.
func (a *application) toggleFullScreen() {
	w := a.chartWindow
	if w == nil {
		return
	}
	if a.mobile {
		w.fullScreen = !w.fullScreen
		if w.fullScreen {
			a.applyMobileFullScreen()
		} else {
			systemBarsSetStyle(mygo.BarStyleAuto)
			systemBarsSetHidden(false)
		}
		a.publishUI()
		return
	}
	if w.os != nil {
		w.os.ToggleFullScreen()
	}
}

// leaveFullScreen leaves OS full screen of the window at hand.
func (a *application) leaveFullScreen() {
	w := a.chartWindow
	if w == nil {
		return
	}
	if w.os != nil && w.os.IsFullScreen() {
		w.os.SetFullScreen(false)
	}
	w.fullScreen = false
	a.publishUI()
}

// resumeFullScreen runs when the app comes back to the foreground on a
// device: the system may have brought its bars back or changed appearance.
func (a *application) resumeFullScreen() {
	w := a.chartWindow
	if a.mobile && w != nil && w.fullScreen {
		a.applyMobileFullScreen()
	}
}

// applyMobileFullScreen pushes the hidden state and icon style to the bars.
func (a *application) applyMobileFullScreen() {
	if !a.mobile || a.chartWindow == nil {
		return
	}
	dark := a.set.Chart.Theme == "dark" || a.set.Chart.Theme == "black"
	if a.uiTheme != nil {
		dark = a.uiTheme.Get().Dark
	}
	setFullScreenBarStyle(dark)
	systemBarsSetHidden(true)
}

func setFullScreenBarStyle(dark bool) {
	if dark {
		systemBarsSetStyle(mygo.BarStyleLight)
	} else {
		systemBarsSetStyle(mygo.BarStyleDark)
	}
}

// watchFullScreenBarTheme runs once from the main render on mobile: bar icon
// colors follow the effective UI theme (follow-system, preview, cancel,
// bundle and sync included), and revert to automatic on exit.
func (a *application) watchFullScreenBarTheme(c *ui.Context) {
	a.uiTheme = ui.NewMemo(c.Theme)
	if !a.mobile || a.barStyleWatch {
		return
	}
	a.barStyleWatch = true
	ui.Watch(func() bool { return ui.Current().Theme().Dark }, func(dark, _ bool) {
		if w := a.chartWindow; w != nil && w.fullScreen {
			setFullScreenBarStyle(dark)
		}
	})
}

// escLeavesFullScreen reports whether Esc on desktop has nothing else to do
// in this full-screen window: no dialog or popover, no text field, no
// half-done drawing. Mobile full screen exits from its button or menu.
func (a *application) escLeavesFullScreen() bool {
	w := a.chartWindow
	if a.mobile || w == nil || !w.fullScreen {
		return false
	}
	return !a.modalOpen() && !a.typing() && a.drag == dragNone &&
		w.menu == nil && !ui.Current().FocusTakesText() &&
		a.creating == nil && a.sel == 0 && a.indSel == 0 && a.tool == "" &&
		a.ruler.state == rulerOff && a.stratPick == nil && !a.replay.picking &&
		!a.layoutMenu && !a.tabMenu && !a.watchMenu && !a.ivMenu && !a.typeMenu &&
		!a.zoneMenu && !a.shotMenu && !a.toolsMenu
}

// windowShortcuts are the window-level full-screen keys: F11 (⌃⌘F on Mac)
// everywhere, and on desktop Esc to leave once nothing else takes Esc.
func (a *application) windowShortcuts() {
	w := a.chartWindow
	fullScreenKey.on(func() { a.in(w, a.toggleFullScreen) })
	if a.mobile {
		return
	}
	ui.Shortcut(0, ui.KeyEscape, func() {
		a.in(w, func() {
			if a.escLeavesFullScreen() {
				a.leaveFullScreen()
			}
		})
	})
}

// fullscreenButton is the ⛶ button that enters and leaves full screen on
// every terminal. Like the theme toggle it folds into the tools menu at the
// most compact width.
func (a *application) fullscreenButton(t *ui.Theme, k palette) {
	full := modelValue(a, func() bool { return a.chartWindow.fullScreen })
	ui.DynamicOn(full.Get, func(on bool) {
		label := "全屏"
		icon := fullScreenIcon
		if on {
			label, icon = "退出全屏", exitFullIcon
		}
		tip := lang.T(label)
		if !a.mobile {
			tip = withKey(tip, fullScreenKey.String())
		}
		b := ui.ButtonBase().Key("fullscreen-toggle").Style(mygostyle.Width(32), mygostyle.Height(32), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Radius(6), mygostyle.Cursor(mygostyle.CursorPointer)).Label(lang.T(label)).Tooltip(tip)
		if on {
			b.Style(mygostyle.Background(k.chosen))
		} else {
			b.Style(mygostyle.Hover(mygostyle.Background(k.hover)))
		}
		b.Children(func() {
			ink := t.Text
			if on {
				ink = k.accent
			}
			ui.Icon(icon).Style(mygostyle.Width(18), mygostyle.Height(18), mygostyle.TextColor(ink))
		}).OnClick(a.toggleFullScreen)
	})
}

func fullScreenMenuLabel(full bool) string {
	if full {
		return "退出全屏幕"
	}
	return "进入全屏幕"
}
