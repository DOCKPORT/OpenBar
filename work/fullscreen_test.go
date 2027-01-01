package main

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"candle/lang"
)

func fullTestKey(tt *ui.Tester) {
	tt.Key(fullScreenKey.keys[0].Mods, fullScreenKey.keys[0].Key)
	tt.Frame()
	tt.Frame()
}

func (w *testWindow) osWatched() bool { return len(w.enterFn) > 0 && len(w.leaveFn) > 0 }

func mustFind(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("element %q not found", label)
	}
	return r
}

func assertNoOverlap(t *testing.T, a ui.Rect, b ui.Rect, what string) {
	t.Helper()
	overlapX := min(a.X+a.W, b.X+b.W) - max(a.X, b.X)
	overlapY := min(a.Y+a.H, b.Y+b.H) - max(a.Y, b.Y)
	if overlapX > 0 && overlapY > 0 {
		t.Fatalf("%s: rect %+v overlaps %+v", what, a, b)
	}
}

func assertNoLegacyModes(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for _, gone := range []string{"专注模式", "退出专注模式", "沉浸模式", "退出沉浸模式", "切换全屏", "Immersive Mode", "Zen Mode"} {
		if _, ok := tt.Find(gone); ok {
			t.Errorf("legacy mode %q is still rendered", gone)
		}
	}
}

// stubSystemBars records system bar icon styles and hidden flags without a
// device, and restores the stubs and fullHinted when the test ends.
type barRecorder struct {
	styles []mygo.BarStyle
	hidden []bool
}

func (r *barRecorder) lastHidden() (bool, bool) {
	if len(r.hidden) == 0 {
		return false, false
	}
	return r.hidden[len(r.hidden)-1], true
}

func (r *barRecorder) lastStyle() mygo.BarStyle {
	if len(r.styles) == 0 {
		return ""
	}
	return r.styles[len(r.styles)-1]
}

func stubSystemBars(t *testing.T) *barRecorder {
	t.Helper()
	r := &barRecorder{}
	oldHidden, oldStyle, oldHint := systemBarsSetHidden, systemBarsSetStyle, fullHinted
	t.Cleanup(func() {
		systemBarsSetHidden, systemBarsSetStyle, fullHinted = oldHidden, oldStyle, oldHint
	})
	fullHinted = true // keep test notifications quiet unless a test clears it
	systemBarsSetHidden = func(h bool) { r.hidden = append(r.hidden, h) }
	systemBarsSetStyle = func(s mygo.BarStyle) { r.styles = append(r.styles, s) }
	return r
}

// --- Desktop ---

func TestFullScreenKeyAndCallbacksFollowOS(t *testing.T) {
	stubSystemBars(t)
	fullHinted = false
	a := testApp()
	w := &testWindow{}
	a.mainWindow().os = w
	tt := newTester(a, false)
	t.Cleanup(tt.Close)
	a.publishUI()
	tt.Frame()
	if !w.osWatched() {
		t.Fatal("main window full screen callbacks were not bound")
	}
	fullTestKey(tt)
	if !w.full || !a.chartWindow.fullScreen {
		t.Fatalf("F11 did not enter full screen: os=%v state=%v", w.full, a.chartWindow.fullScreen)
	}
	fullTestKey(tt)
	if w.full || a.chartWindow.fullScreen {
		t.Fatalf("second F11 did not leave full screen: os=%v state=%v", w.full, a.chartWindow.fullScreen)
	}
	// The OS (green traffic light or WM shortcut) can enter and leave on its own.
	w.SetFullScreen(true)
	tt.Frame()
	if !a.mainWindow().fullScreen {
		t.Fatal("OS enter callback did not update window state")
	}
	w.SetFullScreen(false)
	tt.Frame()
	if a.mainWindow().fullScreen {
		t.Fatal("OS leave callback did not clear window state")
	}
}

func TestFullscreenToolbarButton(t *testing.T) {
	stubSystemBars(t)
	a := testApp()
	osw := &testWindow{}
	a.mainWindow().os = osw
	tt := newTester(a, true)
	t.Cleanup(tt.Close)

	click(t, tt, lang.T("全屏"))
	if !osw.full || !a.mainWindow().fullScreen {
		t.Fatal("toolbar 全屏 button did not enter full screen")
	}
	mustFind(t, tt, lang.T("退出全屏"))
	assertNoLegacyModes(t, tt)
	click(t, tt, lang.T("退出全屏"))
	if osw.full || a.mainWindow().fullScreen {
		t.Fatal("toolbar 退出全屏 button did not leave full screen")
	}

	// Chart context menu carries the single 全屏 item too.
	b := a.cells[0].chartEl.Bounds()
	tt.RightClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
	tt.Frame()
	if err := tt.ChooseMenuItem(lang.T("全屏")); err != nil {
		t.Fatal(err, tt.Menu())
	}
	if !osw.full {
		t.Fatal("context menu 全屏 did not enter full screen")
	}
	tt.RightClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
	tt.Frame()
	if err := tt.ChooseMenuItem(lang.T("全屏")); err != nil {
		t.Fatal(err, tt.Menu())
	}
	if osw.full {
		t.Fatal("context menu 全屏 did not leave full screen")
	}
}

func TestEscLeavesFullScreenOnlyWhenIdle(t *testing.T) {
	stubSystemBars(t)
	a := testApp()
	a.mainWindow().os = &testWindow{}
	tt := newTester(a, false)
	t.Cleanup(tt.Close)
	tt.Frame()

	fullTestKey(tt)
	if !a.mainWindow().fullScreen {
		t.Fatal("not in full screen")
	}
	// A dialog owns Esc: closing settings leaves full screen alone.
	a.openSettings()
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if a.modalOpen() {
		t.Fatal("Esc did not close the settings dialog")
	}
	if !a.mainWindow().fullScreen {
		t.Fatal("Esc closing a dialog also left full screen")
	}
	// A drawing tool gets Esc first to put itself down.
	a.pickTool("trend")
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if a.tool != "" || a.creating != nil {
		t.Fatal("Esc did not put the drawing tool down")
	}
	if !a.mainWindow().fullScreen {
		t.Fatal("Esc putting a tool down also left full screen")
	}
	// A popover owns Esc too: closing the tools menu stays in full screen.
	click(t, tt, lang.T("工具"))
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if a.toolsMenu {
		t.Fatal("Esc did not close the tools popover")
	}
	if !a.mainWindow().fullScreen {
		t.Fatal("Esc closing a popover also left full screen")
	}

	// Idle Esc now leaves full screen.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if a.mainWindow().fullScreen || a.mainWindow().os.IsFullScreen() {
		t.Fatal("idle Esc did not leave full screen")
	}
}

func TestFullScreenTargetsItsOwnWindow(t *testing.T) {
	stubSystemBars(t)
	a, main, opened := windowsApp(t, defaultSettings())
	t.Cleanup(main.Close)
	mainOS := &testWindow{}
	a.mainWindow().os = mainOS
	main.Frame()
	a.openChartInWindow(a.activeCell())
	childOS := opened["chart-1"]
	a.in(a.windows[1], func() { a.toggleFullScreen() })
	main.Frame()
	childOS.Frame()
	if !childOS.full || mainOS.full || !a.windows[1].fullScreen || a.mainWindow().fullScreen {
		t.Fatal("toggling another window's full screen changed the wrong window")
	}
}

func TestFullScreenKeyIsFixedAgainstRebind(t *testing.T) {
	a := testApp()
	for _, g := range fixedKeys {
		for _, f := range g.keys {
			for _, k := range f.keys {
				if a.keyTaken(0, k) == "" {
					t.Errorf("fixed key %s of %s can be rebound to another command", k, f.name)
				}
			}
		}
	}
	if got := a.keyTaken(cmdSearch, fullScreenKey.keys[0]); got == "" {
		t.Error("full screen key is not protected from rebinding another command over it")
	}
	if fullScreenMenuLabel(true) != "退出全屏幕" || fullScreenMenuLabel(false) != "进入全屏幕" {
		t.Error("macOS menu full screen label does not follow state")
	}
}

func TestDesktopNeverTouchesSystemBars(t *testing.T) {
	rec := stubSystemBars(t)
	a := testApp()
	a.mainWindow().os = &testWindow{}
	tt := newTester(a, false)
	t.Cleanup(tt.Close)
	a.applyMobileFullScreen()
	a.resumeFullScreen()
	a.toggleFullScreen() // full screen via OS window
	tt.Frame()
	tt.Frame()
	if len(rec.hidden) != 0 || len(rec.styles) != 0 {
		t.Fatalf("desktop touched system bars: hidden=%v styles=%v", rec.hidden, rec.styles)
	}
	assertNoLegacyModes(t, tt)
}

func TestLegacyModeStringsRemovedFromEnglish(t *testing.T) {
	lang.Set("en")
	t.Cleanup(func() { lang.Set("") })
	for _, k := range []string{"专注模式", "退出专注模式", "沉浸模式", "退出沉浸模式", "切换全屏", "已隐藏系统状态栏与导航栏"} {
		if got := lang.T(k); got != k {
			t.Errorf("removed string %q still translates to %q", k, got)
		}
	}
	if lang.T("全屏") != "Full Screen" || lang.T("退出全屏") != "Exit Full Screen" {
		t.Errorf("full screen translations missing: %q / %q", lang.T("全屏"), lang.T("退出全屏"))
	}
}

// --- Mobile & tablet: the same 全屏 button and label ---

func TestMobileFullScreenButtonAndMoreMenu(t *testing.T) {
	rec := stubSystemBars(t)
	a, tt := phoneApp(393, 759)
	defer tt.Close()
	osw := &testWindow{}
	a.chartWindow.os = osw

	// The 全屏 button sits left of 更多功能 (right of 图表类型 and 指标).
	fb := mustFind(t, tt, lang.T("全屏"))
	for _, neighbor := range []string{"图表类型", "指标"} {
		if nb, ok := tt.Find(neighbor); ok && fb.X <= nb.X {
			t.Errorf("fullscreen button %+v is not right of %s %+v", fb, neighbor, nb)
		}
	}
	if moreBtn, ok := tt.Find("更多功能"); ok && fb.X+fb.W > moreBtn.X+1 {
		t.Errorf("fullscreen button %+v is not left of 更多功能 %+v", fb, moreBtn)
	}
	// The same 全屏 button label and ⛶ toggle as desktop, right in the header.
	click(t, tt, lang.T("全屏"))
	if !a.chartWindow.fullScreen {
		t.Fatal("phone header 全屏 button did not enter full screen")
	}
	if osw.full {
		t.Fatal("mobile full screen touched the OS window full screen flag")
	}
	if h, ok := rec.lastHidden(); !ok || !h {
		t.Fatal("phone header 全屏 button did not hide system bars")
	}
	exitBtn := mustFind(t, tt, lang.T("退出全屏"))
	moreBtn := mustFind(t, tt, lang.T("更多功能"))
	assertNoOverlap(t, exitBtn, moreBtn, "phone 退出全屏")
	assertNoLegacyModes(t, tt)

	// Idle Esc on mobile never exits full screen; it exits from the button.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if !a.chartWindow.fullScreen {
		t.Fatal("idle Esc exited mobile full screen")
	}

	// 更多功能 stays clickable and offers the checked 全屏 item.
	click(t, tt, lang.T("更多功能"))
	if !tt.Checked(lang.T("全屏")) {
		t.Fatal("phone More menu 全屏 is not checked while in full screen")
	}
	click(t, tt, lang.T("全屏"))
	if a.chartWindow.fullScreen {
		t.Fatal("phone More menu did not leave full screen")
	}
	if h, _ := rec.lastHidden(); h {
		t.Fatal("leaving full screen did not restore system bars")
	}
	if rec.lastStyle() != mygo.BarStyleAuto {
		t.Fatalf("exit style = %v, want auto", rec.lastStyle())
	}

	// Repeated toggles via the header button stay consistent.
	for i, want := range []bool{true, false, true, false} {
		click(t, tt, lang.T(map[bool]string{true: "全屏", false: "退出全屏"}[i%2 == 0]))
		if a.chartWindow.fullScreen != want {
			t.Fatalf("toggle %d: fullScreen = %v, want %v", i, a.chartWindow.fullScreen, want)
		}
		if h, _ := rec.lastHidden(); h != want {
			t.Fatalf("toggle %d: hidden = %v, want %v", i, h, want)
		}
	}
	assertNoLegacyModes(t, tt)
}

func TestMobileFullScreenBarStyleFollowsEffectiveTheme(t *testing.T) {
	rec := stubSystemBars(t)
	applyTheme = func(string) {}

	a, tt := phoneApp(393, 759)
	defer tt.Close()
	a.set.Chart.Theme = "dark"
	tt.SetDark(true)
	a.toggleFullScreen()
	tt.Frame()
	if rec.lastStyle() != mygo.BarStyleLight {
		t.Fatalf("initial dark style = %v, want light", rec.lastStyle())
	}

	// Top-bar toggle and chooseTheme to light.
	a.chooseTheme("light")
	tt.SetDark(false)
	tt.Frame()
	tt.Frame()
	if rec.lastStyle() != mygo.BarStyleDark {
		t.Fatalf("light style = %v, want dark", rec.lastStyle())
	}

	// Follow-system: setting is "", style follows the effective theme in both directions.
	a.chooseTheme("")
	tt.SetDark(true)
	tt.Frame()
	tt.Frame()
	if rec.lastStyle() != mygo.BarStyleLight {
		t.Fatalf("follow-system dark style = %v, want light", rec.lastStyle())
	}
	tt.SetDark(false)
	tt.Frame()
	tt.Frame()
	if rec.lastStyle() != mygo.BarStyleDark {
		t.Fatalf("follow-system light style = %v, want dark", rec.lastStyle())
	}

	// Settings live preview followed by cancel: preview changes bars, cancel restores them.
	a.openSettings()
	tt.Frame()
	tt.Frame()
	a.chooseTheme("black")
	tt.SetDark(true)
	tt.Frame()
	tt.Frame()
	if rec.lastStyle() != mygo.BarStyleLight {
		t.Fatalf("preview black style = %v, want light", rec.lastStyle())
	}
	a.closeSettings(false)
	tt.SetDark(false)
	tt.Frame()
	tt.Frame()
	if !a.chartWindow.fullScreen || rec.lastStyle() != mygo.BarStyleDark {
		t.Fatalf("after settings cancel fullScreen=%v style=%v, want true/dark", a.chartWindow.fullScreen, rec.lastStyle())
	}

	// Paths that apply theme without chooseTheme (bundle import, sync).
	for _, path := range []struct {
		key  string
		dark bool
		want mygo.BarStyle
	}{{"dark", true, mygo.BarStyleLight}, {"light", false, mygo.BarStyleDark}, {"black", true, mygo.BarStyleLight}} {
		a.set.Chart.Theme = path.key
		applyTheme(a.set.Chart.Theme)
		tt.SetDark(path.dark)
		tt.Frame()
		tt.Frame()
		if rec.lastStyle() != path.want {
			t.Fatalf("non-chooseTheme path %s: style = %v, want %v", path.key, rec.lastStyle(), path.want)
		}
	}

	// Outside full screen, theme changes never push explicit icon styles.
	a.toggleFullScreen()
	tt.Frame()
	n := len(rec.styles)
	a.chooseTheme("light")
	tt.SetDark(false)
	tt.Frame()
	tt.Frame()
	if len(rec.styles) != n {
		t.Fatalf("theme change outside full screen pushed %v", rec.styles[n:])
	}
}

func TestMobileFullScreenOrientationAndSmallScreens(t *testing.T) {
	rec := stubSystemBars(t)
	for _, start := range [][2]float32{{393, 759}, {320, 568}} {
		t.Run(fmt.Sprint(start), func(t *testing.T) {
			a, tt := phoneApp(start[0], start[1])
			defer tt.Close()
			click(t, tt, lang.T("全屏"))
			for _, size := range [][2]float32{{start[0], start[1]}, {start[1], start[0]}, {375, 667}, {812, 375}, {start[0], start[1]}} {
				tt.Resize(size[0], size[1])
				for range 4 {
					tt.Frame()
				}
				if !a.chartWindow.fullScreen {
					t.Fatalf("resize to %v dropped full screen", size)
				}
				if h, _ := rec.lastHidden(); !h {
					t.Fatalf("resize to %v unhid system bars", size)
				}
				exitRect := mustFind(t, tt, lang.T("退出全屏"))
				moreRect := mustFind(t, tt, lang.T("更多功能"))
				assertNoOverlap(t, exitRect, moreRect, "phone exit button")
				click(t, tt, lang.T("更多功能"))
				click(t, tt, lang.T("全屏"))
				if a.chartWindow.fullScreen {
					t.Fatal("More menu 全屏 did not toggle off")
				}
				click(t, tt, lang.T("更多功能"))
				click(t, tt, lang.T("全屏"))
				if !a.chartWindow.fullScreen {
					t.Fatal("More menu 全屏 did not toggle back on")
				}
			}
		})
	}
}

func TestMobileFullScreenPhonePagesAndTools(t *testing.T) {
	stubSystemBars(t)
	a, tt := phoneApp(393, 759)
	defer tt.Close()
	click(t, tt, lang.T("全屏"))

	// Watchlist page has the same 全屏 button too.
	click(t, tt, "自选")
	if !a.phoneWatch {
		t.Fatal("bottom tab did not open phone watchlist")
	}
	watchExit := mustFind(t, tt, lang.T("退出全屏"))
	watchSearch := mustFind(t, tt, lang.T("打开品种搜索"))
	assertNoOverlap(t, watchExit, watchSearch, "watch page 退出全屏")
	click(t, tt, lang.T("退出全屏"))
	if a.chartWindow.fullScreen || !a.phoneWatch {
		t.Fatalf("watch page button exit: fullScreen=%v phoneWatch=%v", a.chartWindow.fullScreen, a.phoneWatch)
	}
	// Re-enter from the watch page's 全屏 button.
	click(t, tt, lang.T("全屏"))
	if !a.chartWindow.fullScreen || !a.phoneWatch {
		t.Fatal("watch page 全屏 button did not enter full screen")
	}
	click(t, tt, lang.T("打开品种搜索"))
	if !a.symSearch {
		t.Fatal("watch search did not open while in full screen")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if a.symSearch {
		t.Fatal("Esc did not close symbol search on phone")
	}
	if !a.chartWindow.fullScreen {
		t.Fatal("Esc closing symbol search exited full screen")
	}
	a.showPhoneWatch(false)
	tt.Frame()
	tt.Frame()

	// Context menu has the same 全屏 item and toggles full screen off and on.
	b := a.cells[0].chartEl.Bounds()
	tt.RightClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
	tt.Frame()
	mustFind(t, tt, lang.T("全屏"))
	click(t, tt, lang.T("全屏"))
	if a.chartWindow.fullScreen {
		t.Fatal("context menu 全屏 did not leave full screen")
	}
	tt.RightClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
	tt.Frame()
	click(t, tt, lang.T("全屏"))
	if !a.chartWindow.fullScreen {
		t.Fatal("context menu 全屏 did not enter full screen")
	}

	// Drawing row and replay stay unaffected by full screen.
	a.startPhoneDraw()
	tt.Frame()
	tt.Frame()
	if !a.chartWindow.fullScreen || !a.phoneDraw {
		t.Fatalf("full screen with phone draw row: full=%v draw=%v", a.chartWindow.fullScreen, a.phoneDraw)
	}
	a.stopPhoneDraw()
	tt.Frame()
	tt.Frame()
	if a.phoneDraw || !a.chartWindow.fullScreen {
		t.Fatalf("closing draw row changed full screen: draw=%v full=%v", a.phoneDraw, a.chartWindow.fullScreen)
	}

	a.beginReplay(a.set.ReplayMode, true)
	tt.Frame()
	tt.Frame()
	if !a.replay.active {
		t.Skip("replay did not start from available bars")
	}
	a.toggleFullScreen()
	tt.Frame()
	tt.Frame()
	if !a.replay.active {
		t.Fatal("toggling full screen exited replay")
	}
	a.exitReplay()
	tt.Frame()
	tt.Frame()
	if !a.chartWindow.fullScreen {
		t.Fatal("exiting replay left full screen")
	}
}

func TestMobileFullScreenDialogsAndEscape(t *testing.T) {
	stubSystemBars(t)
	a, tt := phoneApp(393, 759)
	defer tt.Close()
	click(t, tt, lang.T("全屏"))

	for _, open := range []struct {
		name string
		fn   func()
	}{
		{"settings", a.openSettings},
		{"symbol search", func() { a.openSymSearch("") }},
		{"indicators", func() { a.indList = true; a.publishUI() }},
		{"alerts", func() { a.openAlerts(0) }},
	} {
		open.fn()
		tt.Frame()
		tt.Frame()
		if !a.modalOpen() {
			t.Fatalf("%s did not open as a modal", open.name)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.Frame()
		if a.modalOpen() {
			t.Fatalf("%s: Esc did not close modal", open.name)
		}
		if !a.chartWindow.fullScreen {
			t.Fatalf("%s: Esc closing modal also exited full screen", open.name)
		}
		a.closeSettings(false)
		a.symSearch = false
		a.indList = false
		a.alertsOpen = false
		a.publishUI()
		tt.Frame()
		tt.Frame()
		click(t, tt, lang.T("退出全屏"))
		if a.chartWindow.fullScreen {
			t.Fatalf("after %s: header 退出全屏 button did not work", open.name)
		}
		a.toggleFullScreen()
		tt.Frame()
	}
}

func TestTabletFullScreenSurfacesAndRotation(t *testing.T) {
	rec := stubSystemBars(t)
	for _, size := range [][2]float32{{1210, 790}, {744, 1089}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			a, tt := phoneApp(size[0], size[1])
			defer tt.Close()
			for range 8 {
				tt.Frame()
			}
			if a.phone {
				t.Fatalf("%v laid out as phone, want tablet desktopShell", size)
			}
			// Same 全屏 button inline at the far right of the toolbar on tablets too.
			assertNoLegacyModes(t, tt)
			fb := mustFind(t, tt, lang.T("全屏"))
			for _, nbLabel := range []string{"自选列表的位置"} {
				if nb, ok := tt.Find(nbLabel); ok && fb.X <= nb.X {
					t.Errorf("%v: fullscreen button %+v not right of %s %+v", size, fb, nbLabel, nb)
				}
			}
			if gear, ok := tt.Find("图表设置"); ok && fb.X+fb.W > gear.X+1 {
				t.Errorf("%v: fullscreen button %+v not left of gear %+v", size, fb, gear)
			}
			click(t, tt, lang.T("全屏"))
			if !a.chartWindow.fullScreen {
				t.Fatal("tablet did not enter full screen")
			}
			if h, ok := rec.lastHidden(); !ok || !h {
				t.Fatal("tablet full screen did not hide system bars")
			}
			exitRect := mustFind(t, tt, lang.T("退出全屏"))
			for _, label := range []string{"工具", "图表设置", "选择布局", "图表截图"} {
				if nb, ok := tt.Find(label); ok {
					assertNoOverlap(t, exitRect, nb, "tablet 退出全屏 vs "+label)
				}
			}
			tt.Resize(size[1], size[0])
			for range 4 {
				tt.Frame()
			}
			if !a.chartWindow.fullScreen {
				t.Fatal("tablet rotation dropped full screen")
			}
			click(t, tt, lang.T("退出全屏"))
			if a.chartWindow.fullScreen {
				t.Fatal("tablet 退出全屏 after rotation did not leave full screen")
			}
			// Tools menu also lists 全屏 and can toggle it back on and off.
			click(t, tt, lang.T("工具"))
			click(t, tt, lang.T("全屏"))
			if !a.chartWindow.fullScreen {
				t.Fatal("tablet tools menu 全屏 did not turn full screen on")
			}
			click(t, tt, lang.T("工具"))
			click(t, tt, lang.T("全屏"))
			if a.chartWindow.fullScreen {
				t.Fatal("tablet tools menu 全屏 did not turn full screen off")
			}
			if h, _ := rec.lastHidden(); h {
				t.Fatal("tablet exit left bars hidden")
			}
		})
	}
}

func TestMobileFullScreenEnglishLocale(t *testing.T) {
	lang.Set("en")
	t.Cleanup(func() { lang.Set("") })

	t.Run("phone", func(t *testing.T) {
		stubSystemBars(t)
		a, tt := phoneApp(393, 759)
		defer tt.Close()
		click(t, tt, "Full Screen")
		if !a.chartWindow.fullScreen {
			t.Fatal("English Full Screen button did not enter full screen")
		}
		click(t, tt, "Exit Full Screen")
		if a.chartWindow.fullScreen {
			t.Fatal("English Exit Full Screen button did not leave full screen")
		}
		click(t, tt, lang.T("更多功能"))
		click(t, tt, "Full Screen")
		if !a.chartWindow.fullScreen {
			t.Fatal("English More menu Full Screen did not enter full screen")
		}
	})

	t.Run("desktop", func(t *testing.T) {
		stubSystemBars(t)
		desk := testApp()
		desk.mainWindow().os = &testWindow{}
		dtt := newTester(desk, false)
		defer dtt.Close()
		click(t, dtt, "Full Screen")
		if !desk.mainWindow().fullScreen {
			t.Fatal("English desktop Full Screen button did not enter full screen")
		}
		click(t, dtt, "Exit Full Screen")
		if desk.mainWindow().fullScreen {
			t.Fatal("English desktop Exit Full Screen button did not leave full screen")
		}
	})
}

func TestMobileFullScreenResumeAndSettingsClicks(t *testing.T) {
	rec := stubSystemBars(t)
	applyTheme = func(string) {}

	a, tt := phoneApp(393, 759)
	defer tt.Close()
	a.set.Chart.Theme = ""
	tt.SetDark(true)
	click(t, tt, lang.T("全屏"))
	if rec.lastStyle() != mygo.BarStyleLight {
		t.Fatalf("follow-system dark style = %v, want light", rec.lastStyle())
	}

	// While backgrounded the OS turned to light and revealed its bars; resume
	// re-hides them and switches their icons to dark in one pass.
	tt.SetDark(false)
	tt.Frame()
	tt.Frame()
	rec.hidden = nil
	a.resumeFullScreen()
	if h, ok := rec.lastHidden(); !ok || !h {
		t.Fatal("resumeFullScreen did not re-hide system bars")
	}
	if rec.lastStyle() != mygo.BarStyleDark {
		t.Fatalf("resume style after light change = %v, want dark", rec.lastStyle())
	}

	// Not in full screen: resume does nothing to bars.
	a.toggleFullScreen() // off
	tt.Frame()
	rec.hidden = nil
	a.resumeFullScreen()
	if len(rec.hidden) != 0 {
		t.Fatalf("resumeFullScreen touched bars outside full screen: %v", rec.hidden)
	}
	a.toggleFullScreen() // back on
	tt.Frame()

	// Open settings via the bottom tab (外观 page), click real theme options,
	// cancel restores both chart theme and bar icon style.
	click(t, tt, "设置")
	if !a.dialog {
		t.Fatal("bottom settings tab did not open settings")
	}
	click(t, tt, "跟随系统")
	click(t, tt, "浅色")
	tt.SetDark(false)
	tt.Frame()
	tt.Frame()
	if rec.lastStyle() != mygo.BarStyleDark {
		t.Fatalf("settings click 浅色 style = %v, want dark", rec.lastStyle())
	}
	click(t, tt, "取消")
	tt.Frame()
	tt.Frame()
	if a.dialog {
		t.Fatal("settings 取消 did not close dialog")
	}
	if a.set.Chart.Theme != "" {
		t.Fatalf("settings cancel kept theme %q, want follow-system", a.set.Chart.Theme)
	}
	if rec.lastStyle() != mygo.BarStyleDark {
		t.Fatalf("after cancel in follow-system light style = %v, want dark", rec.lastStyle())
	}

	// Settings confirm keeps the chosen theme and keeps full screen on.
	click(t, tt, "设置")
	click(t, tt, "跟随系统")
	click(t, tt, "深色")
	tt.SetDark(true)
	tt.Frame()
	tt.Frame()
	click(t, tt, "确认")
	tt.Frame()
	tt.Frame()
	if a.set.Chart.Theme != "dark" || !a.chartWindow.fullScreen || rec.lastStyle() != mygo.BarStyleLight {
		t.Fatalf("after settings confirm: theme=%s fullScreen=%v style=%v", a.set.Chart.Theme, a.chartWindow.fullScreen, rec.lastStyle())
	}

	// More menu's 全屏 item shows checked while in full screen.
	click(t, tt, lang.T("更多功能"))
	if !tt.Checked(lang.T("全屏")) {
		t.Fatal("More menu 全屏 is not checked while in full screen")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
}

func TestMobileFullScreenTakeBundleThemeSync(t *testing.T) {
	rec := stubSystemBars(t)
	applied := ""
	applyTheme = func(key string) { applied = key }

	a, tt := phoneApp(393, 759)
	defer tt.Close()
	a.indDir = t.TempDir()
	tt.SetDark(false)
	click(t, tt, lang.T("全屏"))

	s := defaultSettings()
	s.Chart.Theme = "dark"
	if err := a.takeBundle(configBundle{}, s); err != nil {
		t.Fatal(err)
	}
	tt.SetDark(true)
	tt.Frame()
	tt.Frame()
	if applied != "dark" || a.set.Chart.Theme != "dark" || rec.lastStyle() != mygo.BarStyleLight {
		t.Fatalf("takeBundle dark: applied=%q theme=%q style=%v", applied, a.set.Chart.Theme, rec.lastStyle())
	}
	if !a.chartWindow.fullScreen {
		t.Fatal("takeBundle dropped full screen")
	}

	s2 := defaultSettings()
	s2.Chart.Theme = "light"
	if err := a.takeBundle(configBundle{}, s2); err != nil {
		t.Fatal(err)
	}
	tt.SetDark(false)
	tt.Frame()
	tt.Frame()
	if a.set.Chart.Theme != "light" || rec.lastStyle() != mygo.BarStyleDark {
		t.Fatalf("takeBundle light: theme=%q style=%v, want light/dark-icons", a.set.Chart.Theme, rec.lastStyle())
	}
}

func TestMobileExternalKeyboardFullScreenKey(t *testing.T) {
	rec := stubSystemBars(t)
	for _, size := range [][2]float32{{393, 759}, {1210, 790}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			a, tt := phoneApp(size[0], size[1])
			defer tt.Close()
			for range 8 {
				tt.Frame()
			}
			osw := &testWindow{}
			a.chartWindow.os = osw
			fullTestKey(tt)
			if !a.chartWindow.fullScreen || osw.full {
				t.Fatalf("full screen key on mobile: full=%v os=%v", a.chartWindow.fullScreen, osw.full)
			}
			if h, ok := rec.lastHidden(); !ok || !h {
				t.Fatal("full screen key on mobile did not hide system bars")
			}
			fullTestKey(tt)
			if a.chartWindow.fullScreen {
				t.Fatal("second full screen key on mobile did not leave full screen")
			}
		})
	}
}

func TestMobileFullScreenSafeAreaInsets(t *testing.T) {
	stubSystemBars(t)
	a := testApp()
	a.mobile, a.set.DrawTools = true, false
	// Landscape iPhone-style safe area: 62px left/right island + 21px home bar.
	tt := ui.NewTester(func() { a.render() }, 956, 440)
	defer tt.Close()
	tt.SetInsets(0, 62, 21, 62)
	for range 4 {
		tt.Frame()
	}
	click(t, tt, lang.T("全屏"))
	for _, in := range []struct {
		top, right, bottom, left float32
		w, h                     float32
	}{{0, 62, 21, 62, 956, 440}, {59, 0, 34, 0, 440, 956}, {0, 20, 20, 20, 844, 390}} {
		tt.SetInsets(in.top, in.right, in.bottom, in.left)
		tt.Resize(in.w, in.h)
		for range 6 {
			tt.Frame()
		}
		if !a.chartWindow.fullScreen {
			t.Fatalf("safe area %+v dropped full screen", in)
		}
		label := lang.T("退出全屏")
		r := mustFind(t, tt, label)
		if r.X < in.left || r.X+r.W > in.w-in.right || r.Y < in.top || r.Y+r.H > in.h-in.bottom {
			t.Fatalf("exit button %+v sits inside safe-area inset %+v (screen %vx%v)", r, in, in.w, in.h)
		}
		// Clicking the exit button inside the safe area works.
		click(t, tt, label)
		if a.chartWindow.fullScreen {
			t.Fatalf("exit button inside safe area %+v did not exit", in)
		}
		click(t, tt, lang.T("全屏"))
	}
}

func TestMobileFullScreenRTLArabic(t *testing.T) {
	lang.Set("ar")
	t.Cleanup(func() { lang.Set("") })
	stubSystemBars(t)
	a, tt := phoneApp(393, 759)
	defer tt.Close()
	// Arabic mirrors the row; button shows 全屏's translation (or English fallback).
	fullLabel := lang.T("全屏")
	click(t, tt, fullLabel)
	if !a.chartWindow.fullScreen {
		t.Fatal("RTL phone 全屏 button did not enter full screen")
	}
	r := mustFind(t, tt, lang.T("退出全屏"))
	more := mustFind(t, tt, lang.T("更多功能"))
	assertNoOverlap(t, r, more, "RTL 退出全屏")
	click(t, tt, lang.T("退出全屏"))
	if a.chartWindow.fullScreen {
		t.Fatal("RTL phone 退出全屏 button did not leave full screen")
	}
}

func TestMobileFullScreenAcrossPhoneTabletBreakpoint(t *testing.T) {
	rec := stubSystemBars(t)
	a, tt := phoneApp(393, 759)
	defer tt.Close()
	click(t, tt, lang.T("全屏"))
	// Rotate wide enough to switch phone -> tablet shell, then back.
	tt.Resize(1024, 768)
	for range 8 {
		tt.Frame()
	}
	if a.phone {
		t.Fatalf("1024x768 screen should use tablet/desktop shell")
	}
	if !a.chartWindow.fullScreen {
		t.Fatal("switching phone -> tablet shell dropped full screen")
	}
	click(t, tt, lang.T("退出全屏"))
	if a.chartWindow.fullScreen {
		t.Fatal("tablet shell 退出全屏 button failed after crossing from phone")
	}
	if h, _ := rec.lastHidden(); h {
		t.Fatal("exiting in tablet shell left system bars hidden")
	}
	tt.Resize(393, 759)
	for range 8 {
		tt.Frame()
	}
	if !a.phone {
		t.Fatal("393px wide screen should return to phone shell")
	}
	click(t, tt, lang.T("全屏"))
	if !a.chartWindow.fullScreen {
		t.Fatal("re-entering from phone shell failed")
	}
}

func TestMobileFullScreenKeyHeldByModalDialog(t *testing.T) {
	rec := stubSystemBars(t)
	a, tt := phoneApp(393, 759)
	defer tt.Close()
	a.openSettings()
	tt.Frame()
	tt.Frame()
	if !a.modalOpen() {
		t.Fatal("settings did not open as modal")
	}
	fullTestKey(tt)
	// MyGo modals hold shortcuts behind them; mobile full screen must stay off.
	if a.chartWindow.fullScreen || len(rec.hidden) > 0 {
		t.Fatalf("modal dialog leaked full-screen shortcut: full=%v hidden=%v", a.chartWindow.fullScreen, rec.hidden)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if a.modalOpen() {
		t.Fatal("Esc did not close modal")
	}
	fullTestKey(tt)
	if !a.chartWindow.fullScreen {
		t.Fatal("full-screen shortcut did not work after closing modal")
	}
}
