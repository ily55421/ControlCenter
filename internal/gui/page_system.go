// page_system — 系统监控页:模式切换/CPU 仪表/风扇控制与自定义曲线/除尘/系统资讯/偏好磁贴。
package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// fanTabModes 风扇标签对应的模式值(与 Web [0,1,6,3,5] 一致)。
var fanTabModes = [5]int{0, 1, 6, 3, 5}

func onoff(b bool) string {
	if b {
		return "启用"
	}
	return "禁用"
}

func (g *GUI) pageSystem(gtx C) D {
	s := g.sys.Load()
	if s == nil {
		return panel(gtx, "正在连接", func(gtx C) D {
			return txt(gtx, "正在连接 ACPI 桥驱动…", textStyle{Size: fsBig, Col: colText3})
		})
	}
	live := g.live.Load()
	if g.w.systemSource != s {
		g.w.systemSource = s
		g.w.noiseless.Value = s.opts.Noiseless
		g.w.syncDustResume(s.ad.Resume)
	}

	// ----- 交互(布局期处理点击) -----
	for i := 0; i < 5; i++ {
		if g.w.modeTab[i].Clicked(gtx) {
			m := i
			g.run("已切换到 "+modeNames[m], pgSystem, 400*time.Millisecond, func() error { return g.be.RequestMode(m) })
		}
	}
	// 风扇模式改由分段控件在布局期回传下标(见 fanTabPicked)
	if g.w.noiseless.Update(gtx) {
		v := g.w.noiseless.Value
		g.run("已下发", pgSystem, 400*time.Millisecond, func() error { return g.be.SetModeOption("noiseless", v) })
	}
	// 偏好磁贴
	pk := s.pref.Keyboard
	if g.w.tileWin.Clicked(gtx) {
		g.run("Win 键"+onoff(!pk.WinKey), pgSystem, 400*time.Millisecond,
			func() error { return g.be.SetKeyboardPref(pk.FnLock, !pk.WinKey, pk.FnWin) })
	}
	if g.w.tileFnWin.Clicked(gtx) {
		g.run("Win-Fn 交换"+onoff(!pk.FnWin), pgSystem, 400*time.Millisecond,
			func() error { return g.be.SetKeyboardPref(pk.FnLock, pk.WinKey, !pk.FnWin) })
	}
	if g.w.tileFnLock.Clicked(gtx) {
		g.run("Fn 键锁"+onoff(!pk.FnLock), pgSystem, 400*time.Millisecond,
			func() error { return g.be.SetKeyboardPref(!pk.FnLock, pk.WinKey, pk.FnWin) })
	}
	toggleOpt := func(key string, cur bool, name string) {
		g.run("已下发", pgSystem, 400*time.Millisecond, func() error { return g.be.SetModeOption(key, !cur) })
	}
	if g.w.tileTurbo.Clicked(gtx) {
		toggleOpt("turboFan", s.opts.TurboFan, "涡轮风扇")
	}
	if g.w.tileDTT.Clicked(gtx) {
		toggleOpt("dtt", s.opts.DTT, "CPU DTT")
	}
	if g.w.tileLow.Clicked(gtx) {
		toggleOpt("lowRefresh", s.opts.LowRefresh, "低刷新率")
	}
	if g.w.dustRun.Clicked(gtx) {
		g.run("除尘已启动", pgSystem, 600*time.Millisecond, func() error { return g.be.RunAntiDust() })
	}
	if g.w.dustApply.Clicked(gtx) {
		days, hour, resume := g.w.dustDays.value(), g.w.dustHour.value(), g.w.dustResume.Value
		g.run("除尘计划已下发", pgSystem, 400*time.Millisecond,
			func() error { return g.be.SetAntiDustSchedule(days, hour, resume) })
	}
	if g.w.fanSave.Clicked(gtx) {
		var in [3]FanTableOut
		for i := 0; i < 3; i++ {
			if !validFanTable(s.tables[i]) {
				continue
			}
			e := &g.w.curveEd[i]
			in[i] = FanTableOut{T1: e[0].value(), T2: e[1].value(), T3: e[2].value(), D1: e[3].value(), D2: e[4].value(), D3: e[5].value()}
		}
		g.run("自定义曲线已下发", pgSystem, 400*time.Millisecond, func() error { return g.be.SaveFanTables(in) })
	}
	if g.w.fanReset.Clicked(gtx) {
		g.run("已恢复 EC 默认曲线", pgSystem, 400*time.Millisecond, func() error { return g.be.ResetFanTables() })
	}
	if g.w.gpuSwitch.Clicked(gtx) {
		g.navTo(pgPref)
	}
	// 滑杆同步(快照去重,防提交后回跳)
	g.w.fanOffset.syncExt(s.fanCfg.Offset)
	g.w.blSlider.syncExt(s.opts.BlueLight)

	// 先展示实时状态，再展示常用控制；高级编辑独立折叠并使用全宽。
	return col(gtx,
		func(gtx C) D { return g.systemHeader(gtx, s) },
		func(gtx C) D { return g.systemOverview(gtx, live) },
		func(gtx C) D {
			return grid2(gtx, 5, 4,
				func(gtx C) D { return g.systemLeft(gtx, s, live) },
				func(gtx C) D { return g.systemRight(gtx, s, live) })
		},
		func(gtx C) D {
			n := 0
			for _, table := range s.tables {
				if validFanTable(table) {
					n++
				}
			}
			summary := fmt.Sprintf("%d 条可编辑曲线 · 保存后启用", n)
			d := disclosurePanel(gtx, &g.w.curvePanel, "自定义风扇曲线", summary, func(gtx C) D {
				var temps [3]int
				if live != nil {
					temps = [3]int{live.Live.CPU.Temp, live.Live.GPU1.Temp, live.Live.GPU2.Temp}
				}
				return col(gtx,
					func(gtx C) D { return g.curveRow(gtx, s, temps) },
					vSpacer(sp12),
					func(gtx C) D {
						save := func(gtx C) D { return actBtn(gtx, &g.w.fanSave, "保存并启用自定义曲线", btnPri, n == 0) }
						reset := func(gtx C) D { return actBtn(gtx, &g.w.fanReset, "恢复默认曲线", btnPlain, false) }
						if gtx.Constraints.Max.X < gtx.Dp(420) {
							return col(gtx, save, vSpacer(sp8), reset)
						}
						return row(gtx, save, hSpacer(sp12), reset)
					})
			})
			if !g.w.curvePanel.open {
				g.cancelCurveDrag()
			}
			return d
		},
		func(gtx C) D {
			return grid2(gtx, 1, 1,
				func(gtx C) D { return g.systemMaintenance(gtx, s) },
				func(gtx C) D { return g.systemDetails(gtx, s, live) })
		},
		func(gtx C) D {
			return pageFooter(gtx, "模式切换即时生效 · 曲线编辑需保存", fmt.Sprintf("Control Center Go · %s", uiBuild))
		},
	)
}

func fanModeName(mode int) string {
	if mode >= 0 && mode < len(fanModes) {
		return fanModes[mode]
	}
	return "未知模式"
}

func fanModeSelection(mode int) int {
	for i, m := range fanTabModes {
		if mode == m {
			return i
		}
	}
	return -1
}

// fanTabPicked 保留原模式值；选择自定义时直接打开编辑区。
func (g *GUI) fanTabPicked(j int) {
	if j < 0 || j >= len(fanTabModes) {
		return
	}
	m := fanTabModes[j]
	if m == 6 {
		g.w.curvePanel.open = true
	}
	g.run("风扇模式:"+fanModeName(m), pgSystem, 400*time.Millisecond, func() error { return g.be.SetFanMode(m) })
}

func (g *GUI) systemHeader(gtx C, s *sysSnap) D {
	if gtx.Constraints.Max.X < gtx.Dp(gridPairW) {
		return col(gtx,
			func(gtx C) D { return pageHead(gtx, "系统监控", "CPU 负载、温度与散热状态", nil) },
			func(gtx C) D { return g.modeTabsRow(gtx, s) },
			vSpacer(sp12))
	}
	return pageHead(gtx, "系统监控", "CPU 负载、温度与散热状态", func(gtx C) D {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(380), gtx.Dp(380)
		return g.modeTabsRow(gtx, s)
	})
}

func (g *GUI) modeTabsRow(gtx C, s *sysSnap) D {
	return col(gtx,
		func(gtx C) D { return txt(gtx, "运行模式", textStyle{Size: fsSmall, Col: colText3}) },
		vSpacer(sp4),
		func(gtx C) D {
			var tabs []layout.Widget
			for i := range modeShort {
				i := i
				tabs = append(tabs, func(gtx C) D { return drawTab(gtx, &g.w.modeTab[i], modeShort[i], s.st.Mode == i, false, false) })
			}
			return centerRow(gtx, tabs...)
		})
}

func metricBlock(gtx C, label, value string) D {
	return col(gtx,
		func(gtx C) D { return txt(gtx, value, textStyle{Size: fsMetric, Col: colText, Lines: 1}) },
		vSpacer(sp4),
		func(gtx C) D { return txt(gtx, label, textStyle{Size: fsBody2, Col: colText3}) })
}

func (g *GUI) systemOverview(gtx C, live *LiveSnap) D {
	freq, util, temp := "—", "—", "—"
	if live != nil {
		freq, util, temp = mhzOrDash(live.FreqMHz), utilOrDash(live.Util), tempOrDash(live.Temp)
	}
	g.histMu.Lock()
	tempH := append([]float64(nil), g.cpuTempH...)
	utilH := append([]float64(nil), g.cpuUtilH...)
	times := append([]time.Time(nil), g.cpuHistTimes...)
	g.histMu.Unlock()
	return panel(gtx, "CPU 实时总览", func(gtx C) D {
		metrics := func(gtx C) D {
			return layout.Flex{Alignment: layout.Start}.Layout(gtx,
				layout.Flexed(1, func(gtx C) D { return metricBlock(gtx, "当前频率", freq) }),
				layout.Rigid(hSpacer(sp12)),
				layout.Flexed(1, func(gtx C) D { return metricBlock(gtx, "CPU 利用率", util) }),
				layout.Rigid(hSpacer(sp12)),
				layout.Flexed(1, func(gtx C) D { return metricBlock(gtx, "CPU 温度", temp) }))
		}
		chart := func(gtx C) D {
			return drawMultiChart(gtx, 128, []chartSeries{
				{data: tempH, times: times, max: 100, col: colWarn, label: "温度", unit: "℃"},
				{data: utilH, times: times, max: 100, col: colAccent, label: "利用率", unit: "%"},
			})
		}
		if gtx.Constraints.Max.X < gtx.Dp(820) {
			return col(gtx, metrics, vSpacer(sp12), chart)
		}
		return formPair(gtx, metrics, chart)
	})
}

// systemLeft 仅承载常用散热控制，不把高级编辑排在实时读数前面。
func (g *GUI) systemLeft(gtx C, s *sysSnap, live *LiveSnap) D {
	return card(gtx, cardOpt{title: "风扇控制", action: func(gtx C) D {
		return pillBadge(gtx, fanModeName(s.fanCfg.Mode), colAccent)
	}}, func(gtx C) D {
		return col(gtx,
			func(gtx C) D {
				labels := make([]string, len(fanTabModes))
				for i, mode := range fanTabModes {
					labels[i] = fanModeName(mode)
				}
				g.w.fanSeg.sel = fanModeSelection(s.fanCfg.Mode)
				d, picked := g.w.fanSeg.Layout(gtx, labels)
				if picked >= 0 {
					g.fanTabPicked(picked)
				}
				return d
			},
			vSpacer(sp12),
			func(gtx C) D {
				return controlRow(gtx, "寂静模式", func(gtx C) D { return switchBox(gtx, &g.w.noiseless) })
			},
			vSpacer(sp12),
			func(gtx C) D {
				return controlRow(gtx, "自动转速偏移", func(gtx C) D {
					return txt(gtx, fmt.Sprintf("%d%%", g.w.fanOffset.value()), textStyle{Size: fsBig, Col: colOk})
				})
			},
			func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return g.w.fanOffset.layout(gtx)
			},
			func(gtx C) D {
				return txt(gtx, "模式即时切换 · 偏移松手后应用", textStyle{Size: fsSmall, Col: colText3})
			})
	})
}

func (g *GUI) dustResumeSwitch(gtx C) D {
	previous := g.w.dustResume.Value
	dims := switchBox(gtx, &g.w.dustResume)
	if previous != g.w.dustResume.Value {
		g.w.dustResumeDirty = true
	}
	return dims
}

func (g *GUI) cancelCurveDrag() {
	if g.curveDragFan >= 0 && g.curveDragFan < len(g.w.curveEd) {
		delete(curvePointerIDs, &g.w.curveEd[g.curveDragFan])
	}
	g.curveDragFan, g.curveDragPt = -1, -1
}

// curveColumns 按最小可读宽度决定列数,余下宽度由各列等分。
func curveColumns(gtx C, avail int) int {
	return clampI((avail+gtx.Dp(sp10))/(gtx.Dp(curveColW)+gtx.Dp(sp10)), 1, 3)
}

// curveRow 最多三列,末行保持同样列宽;不会把第三张卡片压成零宽。
func (g *GUI) curveRow(gtx C, s *sysSnap, fanTemps [3]int) D {
	names := [3]string{"CPU", "GPU1", "GPU2"}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	var available []int
	for i, table := range s.tables {
		if validFanTable(table) {
			available = append(available, i)
		} else if g.curveDragFan == i {
			g.cancelCurveDrag()
		}
	}
	if len(available) == 0 {
		return txt(gtx, "未读取到有效曲线，暂时无法编辑；可尝试恢复默认后重新读取。", textStyle{Size: fsBody2, Col: colText3})
	}
	avail, gap := gtx.Constraints.Max.X, gtx.Dp(sp10)
	cols := min(curveColumns(gtx, avail), len(available))
	usable := avail - (cols-1)*gap
	var rows []layout.Widget
	for start := 0; start < len(available); start += cols {
		if start > 0 {
			rows = append(rows, vSpacer(sp16))
		}
		start := start
		rows = append(rows, func(gtx C) D {
			var kids []layout.FlexChild
			for j := 0; j < cols && start+j < len(available); j++ {
				if j > 0 {
					kids = append(kids, layout.Rigid(hSpacerSP(gap)))
				}
				i := available[start+j]
				w := usable*(j+1)/cols - usable*j/cols
				kids = append(kids, layout.Rigid(func(gtx C) D {
					gtx.Constraints.Min = image.Pt(w, 0)
					gtx.Constraints.Max.X = w
					return col(gtx,
						func(gtx C) D { return txt(gtx, names[i]+" 曲线", textStyle{Size: fsBody2, Col: colText2}) },
						vSpacer(sp8),
						func(gtx C) D { return g.curveEditor(gtx, i, s, fanTemps[i]) })
				}))
			}
			return layout.Flex{Alignment: layout.Start}.Layout(gtx, kids...)
		})
	}
	return col(gtx, rows...)
}

// 活跃拖拽的指针 ID;使用非零大小的 curveEd 地址作 tag,避免 struct{} 数组的
// 三个地址可能相同。结束/失效即删除,不保留已结束的 GUI。
var curvePointerIDs = make(map[*[6]numField]pointer.ID)

// curveMovePoint 保持温度严格递增、占空非递减,只编辑草稿。
func curveMovePoint(pts [3][2]int, p, t, d int) [3][2]int {
	loT, hiT, loD, hiD := 0, 99, 0, 100
	if p > 0 {
		loT, loD = pts[p-1][0]+1, pts[p-1][1]
	}
	if p < 2 {
		hiT, hiD = pts[p+1][0]-1, pts[p+1][1]
	}
	pts[p] = [2]int{clampI(t, loT, hiT), clampI(d, loD, hiD)}
	return pts
}

// curveEditor 绘制真实三点表;拖拽仅更新 curveEd,保存接口仍统一提交。
func (g *GUI) curveEditor(gtx C, i int, s *sysSnap, curTemp int) D {
	tbl, ed := s.tables[i], &g.w.curveEd[i]
	available := validFanTable(tbl)
	if !available && g.curveDragFan == i {
		g.curveDragFan, g.curveDragPt = -1, -1
	}
	if g.curveDragFan != i {
		delete(curvePointerIDs, ed)
		vals := [6]int{tbl.T1, tbl.T2, tbl.T3, tbl.D1, tbl.D2, tbl.D3}
		for j := range vals {
			ed[j].sync(gtx, vals[j])
		}
	}
	pts := [3][2]int{{ed[0].value(), ed[3].value()}, {ed[1].value(), ed[4].value()}, {ed[2].value(), ed[5].value()}}
	available = available && validFanTable(FanTableOut{T1: pts[0][0], T2: pts[1][0], T3: pts[2][0], D1: pts[0][1], D2: pts[1][1], D3: pts[2][1]})
	w, h := gtx.Constraints.Max.X, gtx.Dp(220)
	invalidate := func() {
		if g.win != nil {
			g.win.Invalidate()
		}
	}
	finish := func() {
		g.curveDragFan, g.curveDragPt = -1, -1
		delete(curvePointerIDs, ed)
		invalidate()
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: ed, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			break
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch pe.Kind {
		case pointer.Press:
			if !available || g.curveDragFan >= 0 || (pe.Source == pointer.Mouse && pe.Buttons != pointer.ButtonPrimary) {
				continue
			}
			nearest, distance := -1, float64(gtx.Dp(14))
			for p := range pts {
				c := curveXY(gtx, w, h, pts[p][0], pts[p][1])
				if d := math.Hypot(float64(pe.Position.X-c.X), float64(pe.Position.Y-c.Y)); d < distance {
					nearest, distance = p, d
				}
			}
			if nearest >= 0 {
				g.curveDragFan, g.curveDragPt = i, nearest
				curvePointerIDs[ed] = pe.PointerID
				gtx.Execute(pointer.GrabCmd{Tag: ed, ID: pe.PointerID})
				invalidate()
			}
		case pointer.Drag, pointer.Release:
			if g.curveDragFan != i || pe.PointerID != curvePointerIDs[ed] {
				continue
			}
			if available {
				nt, nd := curveTD(gtx, w, h, pe.Position.X, pe.Position.Y)
				p := g.curveDragPt
				pts = curveMovePoint(pts, p, nt, nd)
				ed[p].setText(pts[p][0])
				ed[p+3].setText(pts[p][1])
				invalidate()
			}
			if pe.Kind == pointer.Release {
				finish() // 抓取保证图外释放也会送达;Gio 自动释放 pointer grab。
			}
		case pointer.Cancel:
			if g.curveDragFan == i {
				finish()
			}
		}
	}
	if !available {
		if g.curveDragFan == i {
			finish()
		}
		return col(gtx,
			func(gtx C) D { return txt(gtx, "曲线不可用", textStyle{Size: fsBody2, Col: colText3}) },
			vSpacer(6),
			func(gtx C) D {
				return txt(gtx, "未读取到有效硬件表，无法预览或拖拽。", textStyle{Size: fsSmall, Col: colText3})
			})
	}
	return col(gtx,
		func(gtx C) D {
			dragIdx := -1
			if g.curveDragFan == i {
				dragIdx = g.curveDragPt
			}
			dims := drawFanCurve(gtx, w, h, pts, dragIdx, curTemp)
			defer clip.Rect(image.Rect(0, 0, w, h)).Push(gtx.Ops).Pop()
			event.Op(gtx.Ops, ed)
			return dims
		},
		vSpacer(8),
		func(gtx C) D {
			var labels []layout.Widget
			for p := range pts {
				p := p
				labels = append(labels, func(gtx C) D {
					return txt(gtx, fmt.Sprintf("点 %d · %d℃ / %d%%", p+1, pts[p][0], pts[p][1]), textStyle{Size: fsBody2, Col: colAccent})
				})
			}
			labels = append(labels, vSpacer(6), func(gtx C) D {
				return txt(gtx, "拖拽圆点调整 · 保存后启用", textStyle{Size: fsSmall, Col: colText3})
			})
			return col(gtx, labels...)
		})
}

// gridPair 两个等宽半列(窄窗自动退化为单列堆叠)。
func gridPair(gtx C, l, r layout.Widget) D {
	w := gtx.Constraints.Max.X
	gap := gtx.Dp(14)
	half := (w - gap) / 2
	if half < gtx.Dp(210) {
		return col(gtx, l, vSpacer(2), r)
	}
	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			// 只锁宽度;Exact 会把巨大 Min.Y 传导给末位子项(面板拉伸/行丢失)
			gtx.Constraints.Min.X = half
			gtx.Constraints.Max.X = half
			gtx.Constraints.Min.Y = 0
			return l(gtx)
		}),
		layout.Rigid(hSpacerSP(gap)),
		layout.Rigid(func(gtx C) D {
			gtx.Constraints.Min.X = half
			gtx.Constraints.Max.X = half
			gtx.Constraints.Min.Y = 0
			return r(gtx)
		}),
	)
}

func (g *GUI) systemRight(gtx C, s *sysSnap, live *LiveSnap) D {
	return panel(gtx, "风扇实时状态", func(gtx C) D {
		cpu, gpu := FanPulse{}, FanPulse{}
		if live != nil {
			cpu, gpu = live.Live.CPU, live.Live.GPU1
		}
		readout := func(name string, p FanPulse) layout.Widget {
			return func(gtx C) D {
				rpm, detail := "—", "等待遥测数据"
				if live != nil {
					detail = "EC 未返回风扇遥测"
				}
				if p.RPM > 0 || p.Duty > 0 || p.Temp > 0 {
					rpm = fmt.Sprintf("%d RPM", p.RPM)
					detail = fmt.Sprintf("%s · 占空比 %d%%", tempOrDash(p.Temp), p.Duty)
				}
				return col(gtx,
					func(gtx C) D { return metricBlock(gtx, name+" 风扇", rpm) },
					vSpacer(sp8),
					func(gtx C) D { return txt(gtx, detail, textStyle{Size: fsBody2, Col: colText3}) })
			}
		}
		return col(gtx,
			func(gtx C) D {
				if gtx.Constraints.Max.X < gtx.Dp(360) {
					return col(gtx, readout("CPU", cpu), vSpacer(sp16), readout("GPU", gpu))
				}
				return layout.Flex{Alignment: layout.Start}.Layout(gtx,
					layout.Flexed(1, readout("CPU", cpu)), layout.Rigid(hSpacer(sp16)), layout.Flexed(1, readout("GPU", gpu)))
			},
			vSpacer(sp16),
			func(gtx C) D { return kvRow(gtx, "GPU 基础频率", mhzOrDash(s.gpu.BaseClock)) },
			func(gtx C) D { return kvRow(gtx, "GPU 状态", sel2(s.gpu.Ready, "已就绪", "未就绪")) })
	})
}

func (g *GUI) systemMaintenance(gtx C, s *sysSnap) D {
	summary := "未设置除尘计划"
	if s.ad.Enabled {
		summary = fmt.Sprintf("每 %d 天 · %02d:00 执行", s.ad.Days, s.ad.Hour)
	}
	if s.ad.Running {
		summary += " · 运行中"
	}
	return disclosurePanel(gtx, &g.w.dustPanel, "除尘维护", summary, func(gtx C) D {
		return col(gtx,
			func(gtx C) D {
				return formPair(gtx,
					func(gtx C) D {
						return fieldBlock(gtx, "执行周期（天）", func(gtx C) D { g.w.dustDays.sync(gtx, s.ad.Days); return numBox(gtx, &g.w.dustDays, 86) })
					},
					func(gtx C) D {
						return fieldBlock(gtx, "执行时间（时）", func(gtx C) D { g.w.dustHour.sync(gtx, s.ad.Hour); return numBox(gtx, &g.w.dustHour, 86) })
					})
			},
			vSpacer(sp12),
			func(gtx C) D {
				return controlRow(gtx, "唤醒后补执行", func(gtx C) D { return g.dustResumeSwitch(gtx) })
			},
			vSpacer(sp12),
			func(gtx C) D {
				return row(gtx,
					func(gtx C) D { return actBtn(gtx, &g.w.dustRun, "立即除尘", btnPlain, false) },
					hSpacer(sp12),
					func(gtx C) D { return actBtn(gtx, &g.w.dustApply, "应用计划", btnPri, false) })
			})
	})
}

func (g *GUI) systemDetails(gtx C, s *sysSnap, live *LiveSnap) D {
	return disclosurePanel(gtx, &g.w.detailPanel, "设备详情与快捷设置", "硬件信息、键盘与显示偏好", func(gtx C) D {
		return col(gtx,
			func(gtx C) D { return kvRow(gtx, "CPU", orDash(s.st.CPU)) },
			func(gtx C) D { return kvRow(gtx, "核心数", fmt.Sprintf("%d", s.st.Cores)) },
			func(gtx C) D { return kvRow(gtx, "设备", s.st.Manufacturer+" "+s.st.Product) },
			func(gtx C) D { return kvRow(gtx, "BIOS", orDash(s.st.BIOS)) },
			func(gtx C) D { return kvRow(gtx, "键盘灯", kbTypeName(int(s.st.KBType))) },
			vSpacer(sp16),
			func(gtx C) D { return g.tileGrid(gtx, s) },
			vSpacer(sp8),
			func(gtx C) D {
				return controlRow(gtx, "蓝光过滤", func(gtx C) D {
					return txt(gtx, fmt.Sprintf("%d / 10", g.w.blSlider.value()), textStyle{Size: fsBody, Col: colOk})
				})
			},
			func(gtx C) D { return g.w.blSlider.layout(gtx) },
			vSpacer(sp8),
			func(gtx C) D { return actBtn(gtx, &g.w.gpuSwitch, "更多偏好与 GPU 模式", btnPlain, false) })
	})
}

// tileGrid 偏好磁贴(半宽面板内 2 列 × 3 行,紧凑排布)。
func (g *GUI) tileGrid(gtx C, s *sysSnap) D {
	type tileDef struct {
		clk *widget.Clickable
		ico string
		lbl string
		on  bool
	}
	defs := []tileDef{
		{&g.w.tileWin, "pf", "Win 键启用", s.pref.Keyboard.WinKey},
		{&g.w.tileFnWin, "fk", "Win-Fn 交换", s.pref.Keyboard.FnWin},
		{&g.w.tileFnLock, "kb", "Fn 键锁", s.pref.Keyboard.FnLock},
		{&g.w.tileTurbo, "en", "涡轮风扇", s.opts.TurboFan},
		{&g.w.tileDTT, "cpu", "CPU DTT", s.opts.DTT},
		{&g.w.tileLow, "system", "低刷新率", s.opts.LowRefresh},
	}
	tileRow := func(ds []tileDef) layout.Widget {
		return func(gtx C) D {
			kids := make([]layout.FlexChild, 0, len(ds))
			for _, d := range ds {
				d := d
				kids = append(kids, layout.Rigid(func(gtx C) D {
					return g.tile(gtx, d.clk, d.ico, d.lbl, d.on)
				}))
			}
			return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceAround}.Layout(gtx, kids...)
		}
	}
	return col(gtx,
		tileRow(defs[0:2]),
		tileRow(defs[2:4]),
		tileRow(defs[4:6]),
	)
}

// tile 磁贴(图标 + 文本,点亮为荧光绿)。
func (g *GUI) tile(gtx C, clk *widget.Clickable, ico, lbl string, on bool) D {
	colr := color.NRGBA{R: 0x4D, G: 0x57, B: 0x61, A: 0xFF}
	if on {
		colr = pal.Lime
	} else if clk.Hovered() {
		colr = color.NRGBA{R: 0xAE, G: 0xB8, B: 0xC1, A: 0xFF}
	}
	return clk.Layout(gtx, func(gtx C) D {
		return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return drawIcon(gtx, ico, 30, colr) }),
				layout.Rigid(vSpacer(4)),
				layout.Rigid(func(gtx C) D { return txt(gtx, lbl, textStyle{Size: fsSmall, Col: colr}) }),
			)
		})
	})
}

// ---------- 通用小助手 ----------

func bigNum(gtx C, s string, size float32) D {
	return txt(gtx, s, textStyle{Size: size, Col: colText})
}

func pctOrDash(v float32) string {
	if v == 0 {
		return "—"
	}
	return fmt.Sprintf("%.0f%%", v)
}

func numOrDash(v int) string {
	if v <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d", v)
}

// mAhOrDash 容量(mAh):0 表示未取到,显示占位符而不是假读数。
func mAhOrDash(v int) string {
	if v <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d mAh", v)
}

// yearsOrDash 使用年限:未取到时不显示 0.0 年。
func yearsOrDash(v float64) string {
	if v <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f 年", v)
}

// centerLabel 单行居中的说明小字:宽度锁满,由 Flex 居中,不再测量后回放。
func centerLabel(gtx C, s string) D {
	if w := gtx.Constraints.Max.X; w > 0 {
		gtx.Constraints.Min.X = w
	}
	return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceAround}.Layout(gtx,
		layout.Rigid(func(gtx C) D { return txt(gtx, s, textStyle{Size: fsBody, Col: colText3}) }))
}

// rightLabel 单行右对齐的说明小字。
func rightLabel(gtx C, s string) D {
	if w := gtx.Constraints.Max.X; w > 0 {
		gtx.Constraints.Min.X = w
	}
	return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceEnd}.Layout(gtx,
		layout.Rigid(func(gtx C) D { return txt(gtx, s, textStyle{Size: fsBody, Col: colText3}) }))
}
