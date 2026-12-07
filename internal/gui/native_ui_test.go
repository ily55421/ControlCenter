package gui

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/unit"

	"controlcenter/internal/win32"
)

// TestNativeUILayoutSmoke 自动打开、切页、截图和关闭；不创建硬件 Backend。
func TestNativeUILayoutSmoke(t *testing.T) {
	if os.Getenv("CC_UI_NATIVE") != "1" {
		t.Skip("设置 CC_UI_NATIVE=1 才运行原生窗口冒烟测试")
	}
	regressionTheme(t)
	fakeSnaps()
	previousScroll := pageScroll
	t.Cleanup(func() { pageScroll = previousScroll })
	dir := filepath.Join("..", "..", "Temp", "shots", "native-ui")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	scenes := []struct {
		name     string
		page     int
		expanded bool
	}{
		{"system", pgSystem, false}, {"kb", pgKB, false}, {"fk", pgFlexikey, false},
		{"ch", pgCharger, false}, {"cpu", pgCPU, false}, {"gpu", pgGPU, false},
		{"bat", pgBat, false}, {"en", pgEnergy, false}, {"pref", pgPref, false},
		{"system-expanded", pgSystem, true}, {"cpu-expanded", pgCPU, true},
	}
	now := time.Now()
	g.live.Store(&LiveSnap{Util: 12, FreqMHz: 2200, Temp: 69, Live: FanLiveOut{
		CPU:  FanPulse{RPM: 2063, Duty: 24, Temp: 69},
		GPU1: FanPulse{RPM: 1987, Duty: 23, Temp: 54},
	}})
	for i := 0; i < 60; i++ {
		sampleTime := now.Add(time.Duration(i-59) * time.Second)
		g.recordCPUHistory(sampleTime, 67+i%6, 10+i%14)
		g.recordWattHistory(sampleTime, EnergySampleOut{Watt: 18, BatWh: 56, PD: 180})
	}
	const title = "Control Center UI Layout Probe"
	win := new(app.Window)
	win.Option(app.Title(title), app.Decorated(false), app.Size(unit.Dp(defWinW), unit.Dp(defWinH)))
	g.win = win
	deadline := time.AfterFunc(45*time.Second, func() { win.Perform(system.ActionClose) })
	defer deadline.Stop()
	results := make(chan error, 1)
	step, captured, armed := 0, 0, false
	var failure error
	for {
		switch event := win.Event().(type) {
		case app.FrameEvent:
			select {
			case err := <-results:
				if err != nil {
					failure = err
					win.Perform(system.ActionClose)
				} else {
					t.Logf("原生窗口截图 %s", scenes[step].name)
					captured++
					step++
					armed = false
					if step == len(scenes) {
						win.Perform(system.ActionClose)
					}
				}
			default:
			}
			if step < len(scenes) && failure == nil {
				scene := scenes[step]
				g.page = scene.page
				g.w.curvePanel.open, g.w.dustPanel.open, g.w.detailPanel.open = scene.expanded, false, false
				g.w.cpuCorePanel.open = scene.expanded
				gtx := app.NewContext(&g.ops, event)
				if got := g.layoutRoot(gtx).Size; got != gtx.Constraints.Max {
					failure = fmt.Errorf("原生根布局尺寸=%v，视口=%v", got, gtx.Constraints.Max)
					win.Perform(system.ActionClose)
				}
				event.Frame(gtx.Ops)
				if !armed {
					armed = true
					go func(name string) {
						time.Sleep(180 * time.Millisecond)
						img, err := win32.CaptureWindow(title)
						if err == nil {
							err = writeNativeUIScreenshot(filepath.Join(dir, name+".png"), img)
						}
						results <- err
						win.Invalidate()
					}(scene.name)
				}
			} else {
				event.Frame(&g.ops)
			}
		case app.DestroyEvent:
			if event.Err != nil {
				t.Fatal(event.Err)
			}
			if failure != nil {
				t.Fatal(failure)
			}
			if captured != len(scenes) {
				t.Fatalf("原生窗口只完成 %d/%d 场景", captured, len(scenes))
			}
			return
		}
	}
}

func writeNativeUIScreenshot(path string, img *image.RGBA) error {
	if img == nil || img.Bounds().Dx() < 500 || img.Bounds().Dy() < 300 {
		return fmt.Errorf("原生截图为空或尺寸不足")
	}
	colors := make(map[uint32]struct{})
	for y := 0; y < img.Bounds().Dy(); y += 7 {
		for x := 0; x < img.Bounds().Dx(); x += 7 {
			c := img.RGBAAt(x, y)
			colors[uint32(c.R)<<16|uint32(c.G)<<8|uint32(c.B)] = struct{}{}
		}
	}
	if len(colors) < 40 {
		return fmt.Errorf("原生窗口疑似空白：颜色数 %d", len(colors))
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(file, img)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	return closeErr
}
