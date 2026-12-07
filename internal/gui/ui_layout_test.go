package gui

import (
	"fmt"
	"image"
	"testing"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

func TestDefaultPagesFitViewport(t *testing.T) {
	regressionTheme(t)
	fakeSnaps()
	g.w.curvePanel.open, g.w.dustPanel.open, g.w.detailPanel.open, g.w.cpuCorePanel.open = false, false, false, false
	pages := []layout.Widget{g.pageSystem, g.pageKB, g.pageFlexikey, g.pageCharger, g.pageCPU, g.pageGPU, g.pageBat, g.pageEnergy, g.pagePref}
	for page, widget := range pages {
		height := measurePage(widget, contentWidthFor(defWinW))
		if need := windowHeightFor(height); need > defWinH {
			t.Errorf("%s 默认收起布局所需窗口高=%d，超过 %d", pageTitles[page], need, defWinH)
		}
	}
}

func TestFormPairUsesWidthWithoutRepeatingChildren(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		for _, width := range []int{360, 495, 496, 1000} {
			t.Run(fmt.Sprintf("%d-%g", width, scale), func(t *testing.T) {
				var ops op.Ops
				gtx := C{Ops: &ops, Metric: unit.Metric{PxPerDp: scale, PxPerSp: scale}}
				w := gtx.Dp(unit.Dp(width))
				gtx.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, 3000)}
				var counts [2]int
				var widths [2]int
				child := func(index int) layout.Widget {
					return func(gtx C) D {
						counts[index]++
						widths[index] = gtx.Constraints.Max.X
						if gtx.Constraints.Min.Y != 0 {
							t.Fatal("字段继承了固定高度")
						}
						return D{Size: image.Pt(gtx.Constraints.Max.X, gtx.Dp(40))}
					}
				}
				formPair(gtx, child(0), child(1))
				if counts != [2]int{1, 1} {
					t.Fatalf("控件重复布局: %v", counts)
				}
				if w < 2*gtx.Dp(formColMinW)+gtx.Dp(sp16) {
					if widths != [2]int{w, w} {
						t.Fatalf("窄卡片没有整列下移: %v", widths)
					}
				} else if widths[0]+widths[1]+gtx.Dp(sp16) != w {
					t.Fatalf("双列宽度不守恒: %v width=%d", widths, w)
				}
			})
		}
	}
}

func TestDisclosureMouseToggleAndHiddenBody(t *testing.T) {
	regressionTheme(t)
	var state disclosureState
	var ops op.Ops
	var router input.Router
	bodyCalls := 0
	render := func() D {
		ops.Reset()
		gtx := regressionContext(&ops, &router, layout.Constraints{Max: image.Pt(420, 2000)})
		dims := disclosurePanel(gtx, &state, "高级编辑", "保留编辑草稿", func(gtx C) D {
			bodyCalls++
			return D{Size: image.Pt(gtx.Constraints.Max.X, 120)}
		})
		router.Frame(&ops)
		return dims
	}
	collapsed := render()
	if bodyCalls != 0 || collapsed.Size.Y != hdrH+sp16 {
		t.Fatal("折叠后仍布局正文或保留空白")
	}
	regressionTap(&router, image.Pt(420-cardPadX-36, hdrH/2))
	render()
	expanded := render()
	if !state.open || bodyCalls == 0 || expanded.Size.Y <= collapsed.Size.Y {
		t.Fatal("鼠标未能展开编辑区")
	}
	regressionTap(&router, image.Pt(420-cardPadX-36, hdrH/2))
	render()
	count := bodyCalls
	render()
	if state.open || bodyCalls != count {
		t.Fatal("收起后仍布局隐藏控件")
	}
}

func TestFanModeUnknownDoesNotSelectAutomatic(t *testing.T) {
	for mode := -1; mode <= 10; mode++ {
		selection := fanModeSelection(mode)
		if selection >= 0 && fanTabModes[selection] != mode {
			t.Fatalf("模式 %d 错选 %d", mode, selection)
		}
		listed := false
		for _, supported := range fanTabModes {
			listed = listed || mode == supported
		}
		if listed != (selection >= 0) {
			t.Fatalf("模式映射不匹配: mode=%d sel=%d", mode, selection)
		}
	}
}

func TestCurveUnavailableChannelsDoNotConsumeRowsOrChangeMapping(t *testing.T) {
	regressionTheme(t)
	fakeSnaps()
	snap := *g.sys.Load()
	snap.tables = [3]FanTableOut{}
	snap.tables[2] = FanTableOut{T1: 35, T2: 65, T3: 90, D1: 25, D2: 55, D3: 90}
	height := measurePage(func(gtx C) D { return g.curveRow(gtx, &snap, [3]int{}) }, 620)
	if g.w.curveEd[2][0].value() != 35 || g.w.curveEd[2][3].value() != 25 {
		t.Fatal("GPU2 曲线绑定到错误通道")
	}
	if height > 400 {
		t.Fatalf("缺失通道仍占用完整曲线行: %d", height)
	}
	snap.tables[2] = FanTableOut{}
	g.curveDragFan, g.curveDragPt = 2, 1
	curvePointerIDs[&g.w.curveEd[2]] = 1
	height = measurePage(func(gtx C) D { return g.curveRow(gtx, &snap, [3]int{}) }, 620)
	if height > 80 || g.curveDragFan != -1 || len(curvePointerIDs) != 0 {
		t.Fatal("全部缺失时未收纳空曲线或释放拖拽")
	}
}

func TestDustResumeDraftSurvivesSnapshotRefresh(t *testing.T) {
	w := new(widgets)
	w.dustResume.Value = false
	w.syncDustResume(false)
	if w.dustResume.Value || w.dustResumeDirty {
		t.Fatal("初始快照同步失败")
	}
	w.dustResume.Value, w.dustResumeDirty = true, true
	w.syncDustResume(false)
	if !w.dustResume.Value || !w.dustResumeDirty {
		t.Fatal("未应用草稿被后台快照覆盖")
	}
	w.syncDustResume(true)
	if !w.dustResume.Value || w.dustResumeDirty {
		t.Fatal("已确认写入的值未清除草稿标记")
	}
	w.syncDustResume(false)
	if w.dustResume.Value {
		t.Fatal("确认写入后未跟随后续快照")
	}
}
func TestExpandedPagesKeepNaturalHeightAndWidth(t *testing.T) {
	regressionTheme(t)
	fakeSnaps()
	g.w.curvePanel.open, g.w.dustPanel.open, g.w.detailPanel.open, g.w.cpuCorePanel.open = true, true, true, true
	for _, width := range []int{748, 1148, 1440} {
		for _, page := range []layout.Widget{g.pageSystem, g.pageCPU} {
			var ops op.Ops
			gtx := C{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, 20000)}}
			dims := page(gtx)
			if dims.Size.X != width || dims.Size.Y <= 0 || dims.Size.Y > 4000 {
				t.Fatalf("展开布局尺寸异常: %v", dims.Size)
			}
		}
	}
}

func TestDustResumeToggleMarksPendingDraft(t *testing.T) {
	regressionTheme(t)
	previous := switchAnims
	switchAnims = make(map[*widget.Bool]*toggle)
	t.Cleanup(func() { switchAnims = previous })
	var ops op.Ops
	var router input.Router
	render := func() {
		ops.Reset()
		gtx := regressionContext(&ops, &router, layout.Constraints{Max: image.Pt(120, 60)})
		g.dustResumeSwitch(gtx)
		router.Frame(&ops)
	}
	clickAt(render, &router, image.Pt(20, 12))
	if !g.w.dustResume.Value || !g.w.dustResumeDirty {
		t.Fatal("开关点击未留下待应用草稿标记")
	}
}
