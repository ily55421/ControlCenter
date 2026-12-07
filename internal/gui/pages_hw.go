// pages_hw — CPU 超频 / GPU 超频 / 电池 / 节能计划 / 偏好 五页。
package gui

import (
	"fmt"
	"strconv"
	"time"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"controlcenter/internal/cpuoc"
	"controlcenter/internal/energysave"
)

// coreGroup 一组核心倍频输入列:off 为字段数组起始下标,n 为行数,pre 为前缀。
// 显示编号恒为 off+1 起 —— 编号与绑定不能分开传参,否则第二列会重演
// 「绑定 ECores[8..15] 却显示 1-8」的错位。
type coreGroup struct {
	off int
	n   int
	pre string
}

// label 第 i 行(0 基)的显示标签。
func (c coreGroup) label(i int) string {
	if c.pre == "" {
		return fmt.Sprintf("核 %d", c.off+i+1)
	}
	return fmt.Sprintf("%s 核 %d", c.pre, c.off+i+1)
}

// ecoreFieldGroups E 核倍频的两列布局参数(每列 8 行,合计覆盖 16 个字段)。
// 页面与测试共用:任一侧改动都会让「编号 1-16 与 ecoreEd[0..15] 一一对应」
// 的断言失败,而不是等用户点错核。
func ecoreFieldGroups() []coreGroup {
	return []coreGroup{{off: 0, n: 8, pre: "E"}, {off: 8, n: 8, pre: "E"}}
}

// ---------- CPU 超频 ----------

func (g *GUI) pageCPU(gtx C) D {
	s := g.cpu.Load()
	if s == nil {
		return panel(gtx, "正在加载", func(gtx C) D {
			return txt(gtx, "正在读取超频参数…", textStyle{Size: fsBig, Col: colText3})
		})
	}
	p := s.Params
	// 输入框同步(快照到达时刷新显示,聚焦不打断)
	g.w.cpuPL1.sync(gtx, p.PL1Watt)
	g.w.cpuPL2.sync(gtx, p.PL2Watt)
	g.w.cpuPLT.sync(gtx, int(p.PLTimeSec))
	g.w.cpuVR.sync(gtx, p.VRLimit)
	g.w.cpuVO.sync(gtx, p.CoreOffset)
	g.w.cpuOV.sync(gtx, int(p.OverrideVolt))
	for i := 0; i < 10; i++ {
		g.w.pcoreEd[i].sync(gtx, p.PCores[i])
	}
	for i := 0; i < 16; i++ {
		g.w.ecoreEd[i].sync(gtx, p.ECores[i])
	}
	// VR Auto:用户改动后不被旧快照覆盖,直到与快照一致
	if g.w.cpuVRA.Update(gtx) {
		g.w.vraDirty = true
	}
	if !g.w.vraDirty {
		g.w.cpuVRA.Value = p.VRAuto
	} else if g.w.cpuVRA.Value == p.VRAuto {
		g.w.vraDirty = false
	}

	if g.w.cpuApplyB.clicked(gtx) {
		params := cpuoc.Params{
			PL1Watt: g.w.cpuPL1.value(), PL2Watt: g.w.cpuPL2.value(), PLTimeSec: float32(g.w.cpuPLT.value()),
			VRAuto: g.w.cpuVRA.Value, VRLimit: g.w.cpuVR.value(), CoreOffset: g.w.cpuVO.value(),
			OverrideVolt: float32(g.w.cpuOV.value()), GraphicsOff: 0,
		}
		for i := 0; i < 10; i++ {
			params.PCores[i] = g.w.pcoreEd[i].value()
		}
		for i := 0; i < 16; i++ {
			params.ECores[i] = g.w.ecoreEd[i].value()
		}
		g.run("CPU 超频参数已保存并应用", pgCPU, 800*time.Millisecond, func() error { return g.be.CPUApply(params) })
	}
	if g.w.cpuDefB.clicked(gtx) {
		g.run("已恢复默认", pgCPU, 500*time.Millisecond, func() error { return g.be.CPURestoreDefaults() })
	}

	inf := s.Info
	// 核心输入列:显示编号由「字段数组起始下标」推导(编号 = off+1 起),
	// 原先 E 核第二列绑定 ECores[8+i] 却仍按组内 i+1 显示 1-8(P0)。
	coreInputs := func(get func(i int) *numField, gr coreGroup) layout.Widget {
		rows := make([]layout.Widget, 0, gr.n*2-1)
		for i := 0; i < gr.n; i++ {
			i := i
			if i > 0 {
				rows = append(rows, vSpacer(sp4))
			}
			rows = append(rows, func(gtx C) D {
				return controlRow(gtx, gr.label(i), func(gtx C) D { return numBox(gtx, get(gr.off+i), 86) })
			})
		}
		return func(gtx C) D { return col(gtx, rows...) }
	}
	pget := func(i int) *numField { return &g.w.pcoreEd[i] }
	eget := func(i int) *numField { return &g.w.ecoreEd[i] }
	cpuField := func(label string, field *numField) layout.Widget {
		return func(gtx C) D {
			return controlRow(gtx, label, func(gtx C) D { return numBox(gtx, field, 86) })
		}
	}

	return col(gtx,
		func(gtx C) D {
			return pageHead(gtx, "CPU 超频", "XTU 通道的功耗/电压与 P/E 核倍频", func(gtx C) D {
				return pillBadge(gtx, fmt.Sprintf("PL1 %dW", g.w.cpuPL1.value()), colAccent)
			})
		},
		func(gtx C) D {
			return grid2(gtx, 1, 1,
				func(gtx C) D {
					return panel(gtx, "实时状态", func(gtx C) D {
						return hwPair(gtx, 216,
							func(gtx C) D {
								return fieldBlock(gtx, "频率与倍频", func(gtx C) D {
									return col(gtx,
										func(gtx C) D { return kvRow(gtx, "当前频率", mhzOrDash(inf.CPUMHz)) },
										func(gtx C) D { return kvRow(gtx, "Turbo 范围", rangeOrDash(inf.TurboMinMHz, inf.TurboMaxMHz, "MHz")) },
										func(gtx C) D { return kvRow(gtx, "倍频范围", ratioOrDash(inf.RatioMin, inf.RatioMax)) },
										func(gtx C) D { return kvRow(gtx, "内存频率", mhzOrDash(inf.MemMHz)) })
								})
							},
							func(gtx C) D {
								return fieldBlock(gtx, "电压 / 温度 / 负载", func(gtx C) D {
									return col(gtx,
										func(gtx C) D { return kvRow(gtx, "电压", voltOrDash(inf.CPUVolt)) },
										func(gtx C) D { return kvRow(gtx, "温度", tempOrDash(inf.CPUTemp)) },
										func(gtx C) D { return kvRow(gtx, "利用率", utilOrDash(inf.CPUUtil)) })
								})
							})
					})
				},
				func(gtx C) D {
					return panel(gtx, "功耗与电压", func(gtx C) D {
						return col(gtx,
							func(gtx C) D {
								return formPair(gtx, cpuField("PL1 (W)", &g.w.cpuPL1), cpuField("PL2 (W)", &g.w.cpuPL2))
							},
							vSpacer(sp6),
							func(gtx C) D {
								return formPair(gtx, cpuField("PL 时间 (s)", &g.w.cpuPLT), cpuField("VR Limit", &g.w.cpuVR))
							},
							vSpacer(sp6),
							func(gtx C) D {
								return formPair(gtx,
									func(gtx C) D { return controlRow(gtx, "VR Auto", func(gtx C) D { return switchBox(gtx, &g.w.cpuVRA) }) },
									cpuField("Override (V)", &g.w.cpuOV))
							},
							vSpacer(sp6),
							cpuField("核心电压偏移 (mV)", &g.w.cpuVO))
					})
				})
		},
		func(gtx C) D {
			return disclosurePanel(gtx, &g.w.cpuCorePanel, "核心倍频（高级）", "P 核 1–10 · E 核 1–16，修改后统一保存", func(gtx C) D {
				return grid2(gtx, 1, 1,
					func(gtx C) D {
						return panel(gtx, "P 核倍频 (1-10)", func(gtx C) D {
							return hwPair(gtx, 160,
								coreInputs(pget, coreGroup{off: 0, n: 5, pre: "P"}),
								coreInputs(pget, coreGroup{off: 5, n: 5, pre: "P"}))
						})
					},
					func(gtx C) D {
						return panel(gtx, "E 核倍频 (1-16)", func(gtx C) D {
							egs := ecoreFieldGroups()
							return hwPair(gtx, 160, coreInputs(eget, egs[0]), coreInputs(eget, egs[1]))
						})
					})
			})
		},
		func(gtx C) D {
			return hwActions(gtx,
				func(gtx C) D { return g.w.cpuApplyB.layout(gtx, "保存并应用") },
				func(gtx C) D { return g.w.cpuDefB.layout(gtx, "恢复默认") })
		})
}

// ---------- GPU 超频 ----------

func (g *GUI) pageGPU(gtx C) D {
	s := g.sys.Load()
	if s == nil {
		return panel(gtx, "正在加载", func(gtx C) D { return txt(gtx, "正在读取 GPU 信息…", textStyle{Size: fsBig, Col: colText3}) })
	}
	gi := s.gpu
	dual := gi.Count > 1
	g.w.gc0.syncExt(int(gi.Saved0.Core))
	g.w.gm0.syncExt(int(gi.Saved0.Mem))
	g.w.gc1.syncExt(int(gi.Saved1.Core))
	g.w.gm1.syncExt(int(gi.Saved1.Mem))
	if g.w.gpuSaveB.Clicked(gtx) {
		c0, m0, c1, m1 := g.w.gc0.value(), g.w.gm0.value(), g.w.gc1.value(), g.w.gm1.value()
		g.run("GPU 偏移已保存并应用", pgGPU, actDur, func() error { return g.be.GPUSave(c0, m0, c1, m1, dual) })
	}
	if g.w.gpuResetB.Clicked(gtx) {
		g.run("已恢复默认", pgGPU, actDur, func() error { return g.be.GPUReset(dual) })
	}
	readyTxt := "未就绪"
	if gi.Ready {
		readyTxt = "就绪"
	}
	offsetField := func(label string, slider *neonSlider) layout.Widget {
		return func(gtx C) D {
			return col(gtx,
				func(gtx C) D {
					return controlRow(gtx, label, func(gtx C) D {
						return txt(gtx, fmt.Sprintf("%d MHz", slider.value()), textStyle{Size: fsBig, Col: colOk})
					})
				},
				func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return slider.layout(gtx)
				})
		}
	}
	offsetPanel := func(gtx C) D {
		return col(gtx,
			func(gtx C) D {
				return formPair(gtx, offsetField("GPU0 核心偏移", g.w.gc0), offsetField("GPU0 显存偏移", g.w.gm0))
			},
			func(gtx C) D {
				if !dual {
					return D{}
				}
				return col(gtx, vSpacer(sp8), func(gtx C) D {
					return formPair(gtx, offsetField("GPU1 核心偏移", g.w.gc1), offsetField("GPU1 显存偏移", g.w.gm1))
				})
			},
			vSpacer(sp12),
			func(gtx C) D {
				return hwActions(gtx,
					func(gtx C) D { return actBtn(gtx, &g.w.gpuSaveB, "保存并应用", btnPri, false) },
					func(gtx C) D { return actBtn(gtx, &g.w.gpuResetB, "恢复默认", btnPlain, false) })
			},
			vSpacer(sp6),
			func(gtx C) D {
				return txt(gtx, "调整偏移后点击“保存并应用”生效。", textStyle{Size: fsBody2, Col: colText3})
			})
	}
	return col(gtx,
		func(gtx C) D {
			return pageHead(gtx, "GPU 超频", "核心与显存偏移,保存后立即应用", func(gtx C) D {
				return pillBadge(gtx, fmt.Sprintf("%d GPU", gi.Count), colViolet)
			})
		},
		func(gtx C) D {
			return grid2(gtx, 1, 1,
				func(gtx C) D {
					return panel(gtx, "现有 GPU 状态", func(gtx C) D {
						return col(gtx,
							func(gtx C) D { return kvRow(gtx, "GPU 数量", strconv.Itoa(gi.Count)) },
							func(gtx C) D { return kvRow(gtx, "基础频率", mhzOrDash(gi.BaseClock)) },
							func(gtx C) D { return kvRow(gtx, "NVAPI", readyTxt) },
							func(gtx C) D { return kvRow(gtx, "驱动", orDash(gi.Driver)) },
							func(gtx C) D {
								return kvRow(gtx, "当前生效", currentOffsetTxt(gi))
							},
							vSpacer(sp12),
							func(gtx C) D {
								return fieldBlock(gtx, "当前已保存偏移", func(gtx C) D {
									return col(gtx,
										func(gtx C) D {
											return kvRow(gtx, "GPU0", fmt.Sprintf("核心 %d MHz / 显存 %d MHz", gi.Saved0.Core, gi.Saved0.Mem))
										},
										func(gtx C) D {
											if !dual {
												return D{}
											}
											return kvRow(gtx, "GPU1", fmt.Sprintf("核心 %d MHz / 显存 %d MHz", gi.Saved1.Core, gi.Saved1.Mem))
										})
								})
							})
					})
				},
				func(gtx C) D { return panel(gtx, "编辑超频偏移 (MHz)", offsetPanel) })
		})
}

// ---------- 电池 ----------

func (g *GUI) pageBat(gtx C) D {
	s := g.bat.Load()
	if s == nil {
		return panel(gtx, "正在加载", func(gtx C) D { return txt(gtx, "正在读取电池信息…", textStyle{Size: fsBig, Col: colText3}) })
	}
	if g.w.batStartB.clicked(gtx) {
		g.run("电池校准已开始", pgBat, 600*time.Millisecond, func() error { return g.be.BatteryRefresh("start") })
	}
	if g.w.batStopB.Clicked(gtx) {
		g.run("电池校准已停止", pgBat, 400*time.Millisecond, func() error { return g.be.BatteryRefresh("stop") })
	}
	// 无电池 / 未取到容量时不得显示"健康":Evaluate 在数据全空时同样返回 Healthy,
	// 只能以设备是否报告设计容量作为"有电池数据"的判据(与 FlexiCharger 页一致)。
	hasBat := s.Design > 0
	hc := []string{"健康", "老化", "需要更换", "永久失效"}
	hcTxt, kind := "无电池数据", ""
	if hasBat {
		if s.HealthCode >= 0 && s.HealthCode < len(hc) {
			hcTxt = hc[s.HealthCode]
			switch s.HealthCode {
			case 0:
				kind = "ok"
			case 1:
				kind = "warn"
			default:
				kind = "err"
			}
		} else {
			hcTxt = "未知"
		}
	}
	capacity, full, design, cycles, age, stop := "—", "—", "—", "—", "—", "—"
	if hasBat {
		capacity = pctOrDash(float32(s.CapacityPct))
		full, design = mAhOrDash(s.FullCharge), mAhOrDash(s.Design)
		cycles, age = numOrDash(s.CycleCount), yearsOrDash(s.AgeYears)
		stop = pctOrDash(float32(s.StopThresh))
	}
	return col(gtx,
		func(gtx C) D {
			return pageHead(gtx, "电池", "健康度 / 校准状态与充放电控制", func(gtx C) D {
				return pillBadge(gtx, hcTxt, healthCol(kind))
			})
		},
		func(gtx C) D {
			return grid2(gtx, 1, 1,
				func(gtx C) D {
					return panel(gtx, "电池信息", func(gtx C) D {
						return col(gtx,
							func(gtx C) D {
								return hwPair(gtx, 160,
									func(gtx C) D {
										return fieldBlock(gtx, "容量保持", func(gtx C) D { return txt(gtx, capacity, textStyle{Size: fsStat, Col: healthCol(kind)}) })
									},
									func(gtx C) D {
										return fieldBlock(gtx, "健康状态", func(gtx C) D { return badge(gtx, hcTxt, kind) })
									})
							},
							vSpacer(sp12),
							func(gtx C) D { return kvRow(gtx, "满充容量", full) },
							func(gtx C) D { return kvRow(gtx, "设计容量", design) },
							func(gtx C) D { return kvRow(gtx, "循环次数", cycles) },
							func(gtx C) D { return kvRow(gtx, "使用年限", age) },
							func(gtx C) D { return kvRow(gtx, "停充阈值", stop) })
					})
				},
				func(gtx C) D {
					return panel(gtx, "电池校准", func(gtx C) D {
						return col(gtx,
							func(gtx C) D {
								return fieldBlock(gtx, "校准说明", func(gtx C) D {
									return txt(gtx, "校准会强制断开适配器放电，请接入电源后开始；整个过程可能耗时数小时。", textStyle{Size: fsBody2, Col: colText3})
								})
							},
							vSpacer(sp16),
							func(gtx C) D {
								return fieldBlock(gtx, "校准状态与操作", func(gtx C) D {
									status := "当前未在校准"
									if s.Ongoing != 0 {
										status = fmt.Sprintf("校准进行中（阶段 %d）", s.Ongoing)
									}
									return col(gtx,
										func(gtx C) D { return txt(gtx, status, textStyle{Size: fsBody, Col: colText}) },
										vSpacer(sp8),
										func(gtx C) D {
											if s.Ongoing == 0 {
												return g.w.batStartB.layout(gtx, "开始校准")
											}
											return actBtn(gtx, &g.w.batStopB, "停止校准", btnPlain, false)
										})
								})
							})
					})
				})
		})
}

// ---------- 节能计划 ----------

func (g *GUI) pageEnergy(gtx C) D {
	g.histMu.Lock()
	hist := make([]float64, len(g.wattHist))
	copy(hist, g.wattHist)
	meta := g.histMeta
	sampleTimes := append([]time.Time(nil), g.wattHistTimes...)
	g.histMu.Unlock()

	if g.w.enApply.Clicked(gtx) {
		p := energysave.Profile{
			Name: "go", Schedule1On: g.w.es1on.Value,
			Schedule1Start: g.w.es1s.value(), Schedule1End: g.w.es1e.value(),
			Schedule2On:    g.w.es2on.Value,
			Schedule2Start: g.w.es2s.value(), Schedule2End: g.w.es2e.value(),
			Everyday:       g.w.esEv.selected() == 0,
			Weekdays:       [7]bool{true, true, true, true, true, true, true},
			AutoBattery:    true,
			ChargeLimit:    []int{60, 70, 80, 90, 100}[g.w.ecCL.selected()],
			DischargeLimit: []int{40, 50, 60, 70, 80, 90, 95}[g.w.ecDL.selected()],
		}
		if p.Overlap() {
			g.toast("两个调度重叠(至少间隔 1 小时)")
		} else {
			g.run("节能计划已下发", pgEnergy, actDur, func() error { return g.be.EnergyApply(p) })
		}
	}
	if g.w.enDisable.Clicked(gtx) {
		g.run("已停用(阈值 100/95)", pgEnergy, actDur, func() error {
			return g.be.EnergyApply(energysave.Profile{Name: "off", ChargeLimit: 100, DischargeLimit: 95,
				Everyday: true, Weekdays: [7]bool{true, true, true, true, true, true, true}})
		})
	}

	schedule := func(label string, enabled *widget.Bool, start, end *numField) layout.Widget {
		return func(gtx C) D {
			return col(gtx,
				func(gtx C) D { return controlRow(gtx, label, func(gtx C) D { return switchBox(gtx, enabled) }) },
				vSpacer(sp6),
				func(gtx C) D {
					return hwPair(gtx, 160,
						func(gtx C) D { return controlRow(gtx, "开始 (时)", func(gtx C) D { return numBox(gtx, start, 64) }) },
						func(gtx C) D { return controlRow(gtx, "结束 (时)", func(gtx C) D { return numBox(gtx, end, 64) }) })
				})
		}
	}
	nowTxt, batTxt, pdTxt := "— W", "— Wh", "— W"
	if len(hist) > 0 {
		nowTxt = fmt.Sprintf("%.1f W", hist[len(hist)-1])
		batTxt, pdTxt = fmt.Sprintf("%.1f Wh", meta.BatWh), fmt.Sprintf("%.0f W", meta.PD)
	}
	return col(gtx,
		func(gtx C) D {
			return pageHead(gtx, "节能计划", "实时功耗曲线与充放电阈值/调度", func(gtx C) D {
				return pillBadge(gtx, nowTxt, colOk)
			})
		},
		func(gtx C) D {
			return grid2(gtx, 1, 1,
				func(gtx C) D {
					return panel(gtx, "实时功耗", func(gtx C) D {
						return col(gtx,
							func(gtx C) D { return drawWattChart(gtx, hist, sampleTimes) },
							vSpacer(sp8),
							func(gtx C) D {
								return hwPair(gtx, 200,
									func(gtx C) D { return txt(gtx, nowTxt, textStyle{Size: fsStat, Col: colText}) },
									func(gtx C) D {
										return col(gtx,
											func(gtx C) D { return kvRow(gtx, "电池能量", batTxt) },
											func(gtx C) D { return kvRow(gtx, "适配器 / PD", pdTxt) })
									})
							})
					})
				},
				func(gtx C) D {
					return panel(gtx, "充放电阈值 / 调度", func(gtx C) D {
						return col(gtx,
							func(gtx C) D {
								return formPair(gtx,
									func(gtx C) D {
										return controlRow(gtx, "充电上限 (%)", func(gtx C) D { return g.w.ecCL.layout(gtx) })
									},
									func(gtx C) D {
										return controlRow(gtx, "放电下限 (%)", func(gtx C) D { return g.w.ecDL.layout(gtx) })
									})
							},
							vSpacer(sp12),
							schedule("调度一", &g.w.es1on, &g.w.es1s, &g.w.es1e),
							vSpacer(sp12),
							schedule("调度二", &g.w.es2on, &g.w.es2s, &g.w.es2e),
							vSpacer(sp12),
							func(gtx C) D {
								return controlRow(gtx, "重复", func(gtx C) D { return g.w.esEv.layout(gtx) })
							},
							vSpacer(sp12),
							func(gtx C) D {
								return hwActions(gtx,
									func(gtx C) D { return actBtn(gtx, &g.w.enApply, "应用节能计划", btnPri, false) },
									func(gtx C) D { return actBtn(gtx, &g.w.enDisable, "停用", btnPlain, false) })
							},
							vSpacer(sp6),
							func(gtx C) D {
								return txt(gtx, "应用后使用所设阈值与时段；停用将充电上限恢复为 100%、放电下限恢复为 95%。", textStyle{Size: fsBody2, Col: colText3})
							})
					})
				})
		})
}

// ---------- 偏好 ----------

func (g *GUI) pagePref(gtx C) D {
	s := g.prefSnap.Load()
	if s == nil {
		return panel(gtx, "正在加载", func(gtx C) D { return txt(gtx, "正在读取偏好…", textStyle{Size: fsBig, Col: colText3}) })
	}
	// GPU 模式值与支持位对应;下拉控件仅在新快照到达时重建。
	type gpuOpt struct {
		label string
		val   int
	}
	var gpuOpts []gpuOpt
	if s.GPUSwitch.Support&1 != 0 {
		gpuOpts = append(gpuOpts, gpuOpt{"仅集成显卡", 1})
	}
	if s.GPUSwitch.Support&2 != 0 {
		gpuOpts = append(gpuOpts, gpuOpt{"仅独立显卡", 2})
	}
	if s.GPUSwitch.Support&4 != 0 {
		gpuOpts = append(gpuOpts, gpuOpt{"MS Hybrid", 3})
	}
	if s.GPUSwitch.Support&8 != 0 {
		gpuOpts = append(gpuOpts, gpuOpt{"动态切换", 4})
	}
	if g.w.prefSource != s {
		g.w.prefSource = s
		g.w.pfFnLock.Value = s.Keyboard.FnLock
		g.w.pfWin.Value = s.Keyboard.WinKey
		g.w.pfFnWin.Value = s.Keyboard.FnWin
		g.w.pfPg.Value = s.PgUpDn
		g.w.pfBL.set(s.BlueLight)
		g.w.pfLang.sel = clampI(s.Language, 0, len(langNames)-1)
		g.w.pfGPU.opts = make([]string, len(gpuOpts))
		g.w.pfGPU.optClks = make([]widget.Clickable, len(gpuOpts))
		g.w.pfGPU.sel = -1
		g.w.pfGPU.open = false
		g.w.pfGPUApply.arm = time.Time{}
		for i, o := range gpuOpts {
			g.w.pfGPU.opts[i] = o.label
			if i == 0 || o.val == s.GPUSwitch.Current {
				g.w.pfGPU.sel = i
			}
		}
	}
	if g.w.pfKbApply.Clicked(gtx) {
		fn, win, fnw := g.w.pfFnLock.Value, g.w.pfWin.Value, g.w.pfFnWin.Value
		g.run("键盘设置已下发", pgPref, actDur, func() error { return g.be.SetKeyboardPref(fn, win, fnw) })
	}
	if g.w.pfDispApply.Clicked(gtx) {
		bl, pg := g.w.pfBL.value(), g.w.pfPg.Value
		g.run("显示设置已应用", pgPref, actDur, func() error {
			if err := g.be.SetBlueLight(float64(bl)); err != nil {
				return err
			}
			return g.be.SetPgUpDn(pg)
		})
	}
	if g.w.pfGPUApply.clicked(gtx) {
		gpuSel := g.w.pfGPU.selected()
		if gpuSel >= 0 && gpuSel < len(gpuOpts) {
			v := gpuOpts[gpuSel].val
			g.run("GPU 模式已下发,请保存工作后手动重启", pgPref, actDur, func() error { return g.be.SetGPUSwitch(v) })
		}
	}
	if g.w.pfLangApply.Clicked(gtx) {
		v := g.w.pfLang.selected()
		g.run("语言已切换", pgPref, actDur, func() error { return g.be.SetLanguage(v) })
	}

	gpuModeNames := []string{"", "仅集成显卡", "仅独立显卡", "MS Hybrid", "动态切换"}
	gpuMode := "—"
	if s.GPUSwitch.Current > 0 && s.GPUSwitch.Current < len(gpuModeNames) {
		gpuMode = gpuModeNames[s.GPUSwitch.Current]
	}
	language := "—"
	if s.Language >= 0 && s.Language < len(langNames) {
		language = langNames[s.Language]
	}

	return col(gtx,
		func(gtx C) D {
			return pageHead(gtx, "偏好", "键盘 Fn 行为 / 显示 / GPU 模式 / 界面语言", func(gtx C) D {
				return pillBadge(gtx, "应用后生效", colText3)
			})
		},
		func(gtx C) D {
			return grid2(gtx, 1, 1,
				func(gtx C) D {
					return panel(gtx, "键盘 Fn 键行为", func(gtx C) D {
						return col(gtx,
							func(gtx C) D {
								return controlRow(gtx, "FnLock", func(gtx C) D { return switchBox(gtx, &g.w.pfFnLock) })
							},
							vSpacer(sp4),
							func(gtx C) D {
								return controlRow(gtx, "Win 键启用", func(gtx C) D { return switchBox(gtx, &g.w.pfWin) })
							},
							vSpacer(sp4),
							func(gtx C) D {
								return controlRow(gtx, "Win+Fn 切换", func(gtx C) D { return switchBox(gtx, &g.w.pfFnWin) })
							},
							vSpacer(sp12),
							func(gtx C) D { return actBtn(gtx, &g.w.pfKbApply, "应用", btnPri, false) })
					})
				},
				func(gtx C) D {
					return panel(gtx, "显示", func(gtx C) D {
						return col(gtx,
							func(gtx C) D {
								return controlRow(gtx, "蓝光过滤", func(gtx C) D {
									return txt(gtx, fmt.Sprintf("%d/10", g.w.pfBL.value()), textStyle{Size: fsBig, Col: colOk})
								})
							},
							func(gtx C) D {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return g.w.pfBL.layout(gtx)
							},
							vSpacer(sp8),
							func(gtx C) D {
								return controlRow(gtx, "PgUp/PgDn 启用", func(gtx C) D { return switchBox(gtx, &g.w.pfPg) })
							},
							vSpacer(sp12),
							func(gtx C) D { return actBtn(gtx, &g.w.pfDispApply, "应用", btnPri, false) })
					})
				})
		},
		func(gtx C) D {
			return grid2(gtx, 1, 1,
				func(gtx C) D {
					return panel(gtx, "GPU 模式切换(需重启)", func(gtx C) D {
						if len(gpuOpts) == 0 {
							return txt(gtx, "本机不支持 GPU 模式切换", textStyle{Size: fsBody2, Col: colText3})
						}
						return col(gtx,
							func(gtx C) D { return g.w.pfGPU.layout(gtx) },
							vSpacer(sp12),
							func(gtx C) D { return g.w.pfGPUApply.layout(gtx, "应用模式") },
							vSpacer(sp6),
							func(gtx C) D {
								return txt(gtx, "应用后需手动重启生效，请先保存工作。", textStyle{Size: fsBody2, Col: colText3})
							})
					})
				},
				func(gtx C) D {
					return panel(gtx, "界面语言", func(gtx C) D {
						return col(gtx,
							func(gtx C) D { return g.w.pfLang.layout(gtx) },
							vSpacer(sp12),
							func(gtx C) D { return actBtn(gtx, &g.w.pfLangApply, "应用", btnPri, false) },
							vSpacer(sp6),
							func(gtx C) D { return txt(gtx, "应用后保存语言设置", textStyle{Size: fsBody2, Col: colText3}) })
					})
				})
		},
		func(gtx C) D {
			rows := []layout.Widget{
				func(gtx C) D { return kvRow(gtx, "FnLock", sel2(s.Keyboard.FnLock, "启用", "停用")) },
				func(gtx C) D { return kvRow(gtx, "Win 键", sel2(s.Keyboard.WinKey, "启用", "停用")) },
				func(gtx C) D { return kvRow(gtx, "蓝光过滤", fmt.Sprintf("%d/10", s.BlueLight)) },
				func(gtx C) D { return kvRow(gtx, "PgUp/PgDn", sel2(s.PgUpDn, "启用", "停用")) },
				func(gtx C) D { return kvRow(gtx, "GPU 模式", gpuMode) },
				func(gtx C) D { return kvRow(gtx, "界面语言", language) },
			}
			return card(gtx, cardOpt{title: "当前生效配置", sub: "已保存状态；上方修改需点击应用后才会更新"}, func(gtx C) D {
				if gtx.Constraints.Max.X < gtx.Dp(720) {
					return col(gtx, rows...)
				}
				var kids []layout.FlexChild
				for i := 0; i < len(rows); i += 2 {
					if i > 0 {
						kids = append(kids, layout.Rigid(hSpacer(sp20)))
					}
					first, second := rows[i], rows[i+1]
					kids = append(kids, layout.Flexed(1, func(gtx C) D {
						return col(gtx, first, vSpacer(6), second)
					}))
				}
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, kids...)
			})
		},
		func(gtx C) D {
			return pageFooter(gtx, "设置修改仅保存在本机", fmt.Sprintf("Control Center Go · %s", uiBuild))
		},
	)
}

// hwPair 用于核心列和紧凑摘要；不足最小列宽时整列下移，控件只布局一次。
func hwPair(gtx C, minColumn unit.Dp, left, right layout.Widget) D {
	if gtx.Constraints.Max.X < gtx.Dp(2*minColumn+sp16) {
		return col(gtx, left, vSpacer(sp8), right)
	}
	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		layout.Flexed(1, left),
		layout.Rigid(hSpacer(sp16)),
		layout.Flexed(1, right))
}

// hwActions 保持操作成组；窄卡片中将第二个按钮移至下一行。
func hwActions(gtx C, primary, secondary layout.Widget) D {
	if gtx.Constraints.Max.X < gtx.Dp(320) {
		return col(gtx, primary, vSpacer(sp8), secondary)
	}
	return row(gtx, primary, hSpacer(sp12), secondary)
}

// mhzOrDash 频率读数:0 表示该通道没取到(无 XTU/BIOS 支持时恒零),
// 显示占位符而不是冒充真实读数。
func mhzOrDash(v int) string {
	if v <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d MHz", v)
}

func voltOrDash(v float64) string {
	if v <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.3f V", v)
}

func tempOrDash(v int) string {
	if v <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d ℃", v)
}

func utilOrDash(v int) string {
	if v < 0 {
		return "—"
	}
	return fmt.Sprintf("%d%%", v)
}

// rangeOrDash 带单位的区间读数:两端都缺失时整体显示占位符。
func rangeOrDash(lo, hi int, unit string) string {
	if lo <= 0 && hi <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d ~ %d %s", lo, hi, unit)
}

// ratioOrDash 倍频区间读数。
func ratioOrDash(lo, hi int) string {
	if lo <= 0 && hi <= 0 {
		return "—"
	}
	return fmt.Sprintf("%dx ~ %dx", lo, hi)
}

// currentOffsetTxt GPU 当前生效偏移:NVAPI 未就绪且读数为空时不显示假 0。
func currentOffsetTxt(gi GPUOCOut) string {
	if !gi.Ready && gi.Current.Core == 0 && gi.Current.Mem == 0 {
		return "—"
	}
	return fmt.Sprintf("核心 %d MHz / 显存 %d MHz", gi.Current.Core, gi.Current.Mem)
}
