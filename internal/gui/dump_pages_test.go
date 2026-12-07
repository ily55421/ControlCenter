package gui

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// TestDumpPageScreens 通过真实 Gio 绘制管线输出视觉核对截图。
// 默认跳过；CC_DUMP=1 时生成默认、窄窗、150% 缩放和高级区展开画面。
func TestDumpPageScreens(t *testing.T) {
	if os.Getenv("CC_DUMP") == "" {
		t.Skip("设置 CC_DUMP=1 才生成页面截图")
	}
	regressionTheme(t)
	fakeSnaps()
	previousScroll := pageScroll
	t.Cleanup(func() { pageScroll = previousScroll })
	outDir := filepath.Join("..", "..", "Temp", "shots", "headless")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("建目录失败: %v", err)
	}
	now := time.Unix(1700000000, 0)
	snapshot := *g.sys.Load()
	snapshot.tables[2] = FanTableOut{}
	snapshot.opts.Noiseless = true
	snapshot.pref.Keyboard.WinKey = true
	snapshot.pref.GPUSwitch.Support, snapshot.pref.GPUSwitch.Current = 15, 3
	g.sys.Store(&snapshot)
	pref := snapshot.pref
	pref.Language = 8
	g.prefSnap.Store(&pref)
	g.live.Store(&LiveSnap{Util: 12, FreqMHz: 2200, Temp: 69, Live: FanLiveOut{
		CPU:  FanPulse{RPM: 2063, Duty: 24, Temp: 69},
		GPU1: FanPulse{RPM: 1987, Duty: 23, Temp: 54},
	}})
	for i := 0; i < 60; i++ {
		sampleTime := now.Add(time.Duration(i-59) * time.Second)
		g.recordCPUHistory(sampleTime, 67+i%6, 10+i%14)
		g.recordWattHistory(sampleTime, EnergySampleOut{Watt: 17 + math.Sin(float64(i)/5)*4, BatWh: 56, PD: 180})
	}
	pages := []struct {
		name string
		id   int
	}{
		{"system", pgSystem}, {"kb", pgKB}, {"fk", pgFlexikey}, {"ch", pgCharger},
		{"cpu", pgCPU}, {"gpu", pgGPU}, {"bat", pgBat}, {"en", pgEnergy}, {"pref", pgPref},
	}
	for _, variant := range []struct {
		suffix string
		size   image.Point
		scale  float32
	}{
		{"", image.Pt(1400, 900), 1},
		{"-narrow", image.Pt(1000, 560), 1},
		{"-150", image.Pt(2100, 1350), 1.5},
	} {
		for _, page := range pages {
			g.page, g.sideMin = page.id, false
			g.w.curvePanel.open, g.w.dustPanel.open, g.w.detailPanel.open, g.w.cpuCorePanel.open = false, false, false, false
			pageScroll[page.id] = scrollState{}
			dumpPageScreen(t, filepath.Join(outDir, page.name+variant.suffix+".png"), variant.size, variant.scale, now, false)
		}
	}
	for _, page := range []struct {
		name string
		id   int
	}{{"system", pgSystem}, {"cpu", pgCPU}} {
		g.page = page.id
		g.w.curvePanel.open, g.w.dustPanel.open, g.w.detailPanel.open, g.w.cpuCorePanel.open = true, true, true, true
		pageScroll[page.id] = scrollState{}
		dumpPageScreen(t, filepath.Join(outDir, page.name+"-expanded.png"), image.Pt(1400, 900), 1, now, false)
		dumpPageScreen(t, filepath.Join(outDir, page.name+"-expanded-bottom.png"), image.Pt(1400, 900), 1, now, true)
	}
}

func dumpPageScreen(t *testing.T, path string, size image.Point, scale float32, now time.Time, bottom bool) {
	t.Helper()
	win, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Fatalf("headless 不可用: %v", err)
	}
	defer win.Release()
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Now: now, Metric: unit.Metric{PxPerDp: scale, PxPerSp: scale}, Constraints: layout.Exact(size)}
	for frame := 0; frame < 3; frame++ {
		ops.Reset()
		g.layoutRoot(gtx)
		if bottom && frame == 0 {
			sc := &pageScroll[g.page]
			sc.offset = float32(max(0, sc.contentH-sc.viewH))
		}
	}
	if err := win.Frame(&ops); err != nil {
		t.Fatalf("%s 帧提交失败: %v", path, err)
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	if err := win.Screenshot(img); err != nil {
		t.Fatalf("%s 截图失败: %v", path, err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, img)
	closeErr := file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	t.Log(fmt.Sprintf("%s (%dx%d @%g)", path, size.X, size.Y, scale))
}
