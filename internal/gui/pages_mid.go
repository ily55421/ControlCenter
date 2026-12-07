// pages_mid — LED 设备 / FlexiKey / FlexiCharger 三页。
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

	"controlcenter/internal/keyboard"
)

// actDur 动作后刷新的标准延迟。
const actDur = 400 * time.Millisecond

// ---------- LED 设备 ----------

func (g *GUI) pageKB(gtx C) D {
	s := g.kb.Load()
	if s == nil {
		return panel(gtx, "正在加载", func(gtx C) D {
			return txt(gtx, "正在读取键盘灯状态…", textStyle{Size: fsBig, Col: colText3})
		})
	}
	if g.w.kbSource != s {
		g.w.kbSource = s
		g.w.kbOn.Value = s.On
		g.w.kbOvr.Value = s.OverrideBoot == 1
	}
	if g.w.kbOn.Update(gtx) {
		m := 0
		if g.w.kbOn.Value {
			m = 1
		}
		g.run("已下发", pgKB, actDur, func() error { return g.be.KBCmd(KBRequest{Cmd: "onoff", Mode: m}) })
	}
	if g.w.kbOvr.Update(gtx) {
		v := 0
		if g.w.kbOvr.Value {
			v = 1
		}
		g.run("已下发", pgKB, actDur, func() error { return g.be.KBCmd(KBRequest{Cmd: "override", Override: &v}) })
	}
	if g.w.kbSleepOff.Clicked(gtx) {
		g.run("睡眠计时器已禁用", pgKB, actDur,
			func() error { return g.be.KBCmd(KBRequest{Cmd: "sleep", Mode: 0}) })
	}
	if g.w.kbSleepOn.Clicked(gtx) {
		sec := g.w.slH.value()*3600 + g.w.slM.value()*60 + g.w.slS.value()
		if sec < 5 {
			sec = 5
		}
		g.run("睡眠计时器已启用", pgKB, actDur,
			func() error { return g.be.KBCmd(KBRequest{Cmd: "sleep", Mode: 1, Seconds: sec}) })
	}
	if g.w.kbApplyEff.Clicked(gtx) {
		eff := kbEffVals[g.w.kbEff.selected()]
		g.run("灯效已应用", pgKB, actDur,
			func() error { return g.be.KBCmd(KBRequest{Cmd: "effect", Effect: eff}) })
	}
	if g.w.kbReset.Clicked(gtx) {
		g.run("已恢复默认", pgKB, actDur, func() error { return g.be.KBCmd(KBRequest{Cmd: "reset"}) })
	}
	g.w.kbBr.syncExt(s.Brightness)
	// 色环交互在下方面板内 wheelLayout 一并处理(此处不再调用,避免色环双绘)

	zone := [3]color.NRGBA{nrgba(s.LeftColor), nrgba(s.MidColor), nrgba(s.RightColor)}
	var zoneP *[3]color.NRGBA
	if s.Type > 1 {
		zoneP = &zone
	}

	return col(gtx,
		func(gtx C) D {
			return pageHead(gtx, "LED 设备", "分区取色 / 灯效 / 亮度与键盘睡眠计时器", func(gtx C) D {
				return pillBadge(gtx, kbTypeName(int(s.Type)), colAccent)
			})
		},
		func(gtx C) D {
			return grid2(gtx, 1, 1,
				func(gtx C) D {
					return card(gtx, cardOpt{title: "彩色背光", action: func(gtx C) D {
						return row(gtx,
							func(gtx C) D { return txt(gtx, "灯光", textStyle{Size: fsBody2, Col: colText3}) },
							hSpacer(sp8),
							func(gtx C) D { return switchBox(gtx, &g.w.kbOn) })
					}}, func(gtx C) D {
						fields := func(gtx C) D {
							return col(gtx,
								func(gtx C) D { return controlRow(gtx, "取色分区", func(gtx C) D { return g.w.kbPart.layout(gtx) }) },
								vSpacer(sp8),
								func(gtx C) D {
									return controlRow(gtx, "亮度", func(gtx C) D {
										return txt(gtx, fmt.Sprintf("%d / 4", g.w.kbBr.value()), textStyle{Size: fsBody2, Col: colOk})
									})
								},
								func(gtx C) D { return g.w.kbBr.layout(gtx) },
								func(gtx C) D { return controlRow(gtx, "灯效", func(gtx C) D { return g.w.kbEff.layout(gtx) }) },
								vSpacer(sp12),
								func(gtx C) D {
									apply := func(gtx C) D { return actBtn(gtx, &g.w.kbApplyEff, "应用灯效", btnPri, false) }
									reset := func(gtx C) D { return actBtn(gtx, &g.w.kbReset, "恢复默认", btnPlain, false) }
									if gtx.Constraints.Max.X < gtx.Dp(250) {
										return col(gtx, apply, vSpacer(sp8), reset)
									}
									return row(gtx, apply, hSpacer(sp8), reset)
								},
								vSpacer(sp8),
								func(gtx C) D {
									part := kbPartNames[g.w.kbPart.selected()]
									if g.w.kbGrid.SelR >= 0 {
										part = kbPartNameOf(KBPartOf(g.w.kbGrid.SelR, g.w.kbGrid.SelC))
									}
									return txt(gtx, "取色目标："+part+"，取色后立即应用", textStyle{Size: fsSmall, Col: colText3})
								})
						}
						return col(gtx,
							func(gtx C) D {
								wheel := func(gtx C) D { return g.wheelLayout(gtx, g.wheelDp(gtx)) }
								// 按卡片内容宽度选择布局，横排时为字段和按钮保留至少 250dp。
								if gtx.Constraints.Max.X < gtx.Dp(wheelSz+sp20+250) {
									return col(gtx, fields, vSpacer(sp16),
										func(gtx C) D { return layout.Center.Layout(gtx, wheel) })
								}
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(wheel), layout.Rigid(hSpacer(sp20)), layout.Flexed(1, fields))
							})
					})
				},
				func(gtx C) D {
					return panel(gtx, "键盘睡眠计时器", func(gtx C) D {
						timeField := func(label string, n *numField, value int) layout.Widget {
							return func(gtx C) D {
								gtx.Constraints.Min.X = gtx.Dp(64)
								gtx.Constraints.Max.X = gtx.Constraints.Min.X
								return fieldBlock(gtx, label, func(gtx C) D {
									n.sync(gtx, value)
									return numBox(gtx, n, 64)
								})
							}
						}
						return col(gtx,
							func(gtx C) D {
								status, statusCol := "当前状态：已禁用", colText3
								if s.SleepTrigger {
									status, statusCol = fmt.Sprintf("当前状态：已启用 · %d 秒", s.SleepSeconds), colOk
								}
								return txt(gtx, status, textStyle{Size: fsBody, Col: statusCol})
							},
							vSpacer(sp12),
							func(gtx C) D {
								h := timeField("时", &g.w.slH, s.SleepSeconds/3600)
								m := timeField("分", &g.w.slM, s.SleepSeconds/60%60)
								sec := timeField("秒", &g.w.slS, s.SleepSeconds%60)
								if gtx.Constraints.Max.X < gtx.Dp(3*64+2*sp8) {
									return col(gtx, h, vSpacer(sp8), m, vSpacer(sp8), sec)
								}
								return row(gtx, h, hSpacer(sp8), m, hSpacer(sp8), sec)
							},
							vSpacer(sp12),
							func(gtx C) D {
								disable := func(gtx C) D { return actBtn(gtx, &g.w.kbSleepOff, "禁用", btnPlain, !s.SleepTrigger) }
								enable := func(gtx C) D { return actBtn(gtx, &g.w.kbSleepOn, "启用", btnPri, false) }
								if gtx.Constraints.Max.X < gtx.Dp(250) {
									return col(gtx, disable, vSpacer(sp8), enable)
								}
								return row(gtx, disable, hSpacer(sp10), enable)
							},
							vSpacer(sp16),
							func(gtx C) D {
								return controlRow(gtx, "覆盖引导效果", func(gtx C) D { return switchBox(gtx, &g.w.kbOvr) })
							})
					})
				})
		},
		func(gtx C) D {
			return panel(gtx, "LED 键盘", func(gtx C) D {
				return col(gtx,
					func(gtx C) D { return kbLayout(gtx, zoneP, &g.w.kbGrid, nil) },
					vSpacer(sp12),
					func(gtx C) D {
						return txt(gtx, "点击键帽选择取色分区", textStyle{Size: fsBody2, Col: colText3})
					})
			})
		})
}

// wheelDp 色环直径:取令牌值,但不超出当前卡片可用宽度(窄卡片等比收缩)。
// 绘制与命中用同一尺寸,避免"看得见却点不到"。
func (g *GUI) wheelDp(gtx C) int {
	dp := wheelSz
	avail := maxI(1, gtx.Constraints.Max.X-gtx.Dp(sp16))
	// 直接比较像素尺寸，避免 125% / 150% 下将 Dp(1) 取整当作缩放倍率。
	for dp > 1 && gtx.Dp(unit.Dp(dp)) > avail {
		dp--
	}
	return dp
}

// wheelLayout 色环布局 + 指针交互(按下取色并下发)。
func (g *GUI) wheelLayout(gtx C, sizeDp int) D {
	s := gtx.Dp(unit.Dp(sizeDp))
	hex := g.wheelHex
	if hex == "" {
		hex = "点击取色"
	}
	var sel *float64
	if g.wheelAngle > 0 {
		sel = &g.wheelAngle
	}
	// 选中键优先:中心显示该键所属分区名
	zoneName := kbPartNames[g.w.kbPart.selected()]
	if g.w.kbGrid.SelR >= 0 {
		zoneName = "键:" + kbRows[g.w.kbGrid.SelR][g.w.kbGrid.SelC].label + " → " + kbPartNameOf(KBPartOf(g.w.kbGrid.SelR, g.w.kbGrid.SelC))
	}
	dims := colorWheel(gtx, sizeDp, zoneName, hex, sel)
	// 指针输入区(裁剪到色环矩形;v0.10 输入模型:声明区域 + Filter 拉取)
	defer clip.Rect(image.Rect(0, 0, s, s)).Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, &g.wheelTag)
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &g.wheelTag, Kinds: pointer.Press | pointer.Drag})
		if !ok {
			break
		}
		pe, ok := ev.(pointer.Event)
		if !ok || pe.Kind != pointer.Press {
			continue
		}
		if ang, ok := wheelAngle(s, int(pe.Position.X), int(pe.Position.Y)); ok {
			g.wheelAngle = ang
			r, gg, b := hsl2rgb(ang/(2*math.Pi), 1, 0.5)
			g.wheelHex = fmt.Sprintf("rgb(%d,%d,%d)", r, gg, b)
			part := kbPartVals[g.w.kbPart.selected()]
			if g.w.kbGrid.SelR >= 0 {
				part = KBPartOf(g.w.kbGrid.SelR, g.w.kbGrid.SelC)
			}
			cc := part
			rr, ccc, bb := r, gg, b
			g.run("已下发", -1, 0, func() error {
				return g.be.KBCmd(KBRequest{Cmd: "color", Part: cc, R: rr, G: ccc, B: bb})
			})
		}
	}
	return dims
}

// nrgba keyboard.Color → color.NRGBA。
func nrgba(c keyboard.Color) color.NRGBA {
	return color.NRGBA{R: uint8(c.R), G: uint8(c.G), B: uint8(c.B), A: 0xFF}
}

// ---------- FlexiKey ----------

func (g *GUI) pageFlexikey(gtx C) D {
	s := g.fk.Load()
	if s == nil {
		return panel(gtx, "正在加载", func(gtx C) D { return txt(gtx, "正在读取 profile.xml…", textStyle{Size: fsBig, Col: colText3}) })
	}
	// 配置档按钮与快照对齐
	if g.w.fkProfN != len(s.Profiles) {
		g.w.fkProf = make([]widget.Clickable, len(s.Profiles))
		g.w.fkProfN = len(s.Profiles)
	}
	for i := range s.Profiles {
		i := i
		if g.w.fkProf[i].Clicked(gtx) {
			name := s.Profiles[i].Name
			g.run("已选中 "+name, pgFlexikey, actDur,
				func() error { return g.be.FlexikeyApply("select", name) })
		}
	}
	if g.w.fkApply.Clicked(gtx) {
		g.run("宏键配置已应用", pgFlexikey, 500*time.Millisecond, func() error { return g.be.FlexikeyApply("apply", "") })
	}
	if g.w.fkDisable.Clicked(gtx) {
		g.run("已停用宏键", pgFlexikey, 500*time.Millisecond, func() error { return g.be.FlexikeyApply("disable", "") })
	}
	if g.w.fkStatTab.Clicked(gtx) {
		g.toast("统计功能尚未开放")
	}
	if g.w.fkMouseTab.Clicked(gtx) {
		g.toast("鼠标宏管理尚未开放")
	}

	pathTxt := s.Path
	if pathTxt == "" {
		pathTxt = "暂不可用"
	}
	fileLabel := "配置文件（应用后生成）"
	if s.Exists {
		fileLabel = "配置文件（已读取）"
	}
	kbKind, selectedName := "", "未选择"
	if s.KBEnabled {
		kbKind = "ok"
	}
	for _, p := range s.Profiles {
		if p.Selected {
			selectedName = p.Name
			break
		}
	}
	return col(gtx,
		func(gtx C) D {
			return pageHead(gtx, "FlexiKey", "选择并应用键盘宏配置档", func(gtx C) D {
				return pillBadge(gtx, sel2(s.KBEnabled, "键盘宏已启用", "键盘宏已停用"), healthCol(kbKind))
			})
		},
		func(gtx C) D {
			return centerRow(gtx,
				func(gtx C) D { return drawTab(gtx, &g.w.fkMainTab, "键盘宏", true, false, false) },
				func(gtx C) D { return drawTab(gtx, &g.w.fkStatTab, "统计（未开放）", false, false, false) },
				func(gtx C) D { return drawTab(gtx, &g.w.fkMouseTab, "鼠标宏（未开放）", false, false, false) })
		},
		vSpacer(sp10),
		func(gtx C) D {
			return fkSplit(gtx,
				func(gtx C) D {
					return panel(gtx, "配置档", func(gtx C) D {
						profBtns := make([]layout.Widget, 0, 2*len(s.Profiles))
						for i := range s.Profiles {
							i := i
							if i > 0 {
								profBtns = append(profBtns, vSpacer(sp6))
							}
							profBtns = append(profBtns, func(gtx C) D {
								return drawTab(gtx, &g.w.fkProf[i], s.Profiles[i].Name, s.Profiles[i].Selected, false, false)
							})
						}
						return col(gtx,
							func(gtx C) D { return kvRow(gtx, "当前配置", selectedName) },
							vSpacer(sp8),
							func(gtx C) D {
								if len(profBtns) == 0 {
									return txt(gtx, "暂无可选配置档", textStyle{Size: fsBody2, Col: colText3})
								}
								return col(gtx, profBtns...)
							},
							vSpacer(sp12),
							func(gtx C) D {
								disable := func(gtx C) D { return actBtn(gtx, &g.w.fkDisable, "禁用", btnPlain, false) }
								apply := func(gtx C) D { return actBtn(gtx, &g.w.fkApply, "启用/应用", btnPri, false) }
								if gtx.Constraints.Max.X < gtx.Dp(250) {
									return col(gtx, disable, vSpacer(sp8), apply)
								}
								return row(gtx, disable, hSpacer(sp12), apply)
							},
							vSpacer(sp8),
							func(gtx C) D {
								return txt(gtx, "快捷键：Fn+Backspace 启用或停用 FlexiKey。", textStyle{Size: fsBody2, Col: colText3})
							},
							vSpacer(sp16),
							func(gtx C) D {
								return fieldBlock(gtx, fileLabel, func(gtx C) D { return txt(gtx, pathTxt, textStyle{Size: fsBody2, Col: colText}) })
							},
							vSpacer(sp12),
							func(gtx C) D { return kvRow(gtx, "鼠标过滤状态", sel2(s.MouseEnabled, "已启用", "已停用")) })
					})
				},
				func(gtx C) D {
					return panel(gtx, "键盘预览", func(gtx C) D {
						return col(gtx,
							func(gtx C) D { return kbLayout(gtx, nil, &g.w.kbGrid, nil) },
							vSpacer(sp8),
							func(gtx C) D {
								return txt(gtx, "此页可选择并应用已有配置档，暂不支持编辑宏。宏内容请在配置文件中编辑。", textStyle{Size: fsBody2, Col: colText3})
							})
					})
				})
		})
}

func sel2(b bool, a, c string) string {
	if b {
		return a
	}
	return c
}

// ---------- FlexiCharger ----------

func (g *GUI) pageCharger(gtx C) D {
	s := g.charger.Load()
	if s == nil {
		return panel(gtx, "正在加载", func(gtx C) D { return txt(gtx, "正在读取充电配置…", textStyle{Size: fsBig, Col: colText3}) })
	}
	fc := s.Pref.FlexiCharger
	if g.w.chargerSource != s {
		g.w.chargerSource = s
		g.w.fcSelectedMode = clampI(fc.Mode, 0, 2)
		g.w.fcStart.set(fc.Start)
		g.w.fcStop.set(fc.Stop)
	}
	for i := 0; i < 3; i++ {
		i := i
		if g.w.fcMode[i].Clicked(gtx) {
			g.w.fcSelectedMode = i
			switch i {
			case 0:
				g.run("最大电池电量已下发", pgCharger, actDur, func() error { return g.be.SetFlexiCharger(0, 95, 100) })
			case 1:
				g.run("推荐电池充电已下发", pgCharger, actDur, func() error { return g.be.SetFlexiCharger(1, 70, 80) })
			}
			// 2 = 自定义:仅选中,调整滑杆后点"应用"
		}
	}
	if g.w.fcApply.Clicked(gtx) {
		switch g.w.fcSelectedMode {
		case 0:
			g.run("FlexiCharger 已下发并记住", pgCharger, actDur, func() error { return g.be.SetFlexiCharger(0, 95, 100) })
		case 1:
			g.run("FlexiCharger 已下发并记住", pgCharger, actDur, func() error { return g.be.SetFlexiCharger(1, 70, 80) })
		default:
			st, sp := g.w.fcStart.value(), g.w.fcStop.value()
			g.run("FlexiCharger 已下发并记住", pgCharger, actDur,
				func() error { return g.be.SetFlexiCharger(2, st, sp) })
		}
	}
	modeLabel := [3]string{"最大电池电量", "推荐电池充电", "自定义电池充电"}
	modeDesc := [3]string{"低于 95% 充电，100% 停止", "低于 70% 充电，80% 停止", "设置起充和停充阈值，点击应用后生效"}
	activeMode := "未知模式"
	if fc.Mode >= 0 && fc.Mode < len(modeLabel) {
		activeMode = modeLabel[fc.Mode]
	}

	return col(gtx,
		func(gtx C) D {
			return pageHead(gtx, "FlexiCharger", "充电模式与起停阈值", func(gtx C) D {
				return pillBadge(gtx, "当前："+activeMode, colOk)
			})
		},
		func(gtx C) D {
			return grid2(gtx, 1, 1,
				func(gtx C) D {
					return panel(gtx, "电池充电选项", func(gtx C) D {
						rows := []layout.Widget{
							func(gtx C) D {
								return txt(gtx, "预设模式点击即应用；自定义阈值需点击应用。", textStyle{Size: fsBody2, Col: colText3})
							},
							vSpacer(sp8),
						}
						for i := 0; i < 3; i++ {
							i := i
							rows = append(rows, func(gtx C) D {
								return g.fcRadioRow(gtx, &g.w.fcMode[i], i == g.w.fcSelectedMode, modeLabel[i], modeDesc[i])
							}, vSpacer(sp6))
						}
						rows = append(rows,
							vSpacer(sp8),
							func(gtx C) D {
								return txt(gtx, "所选模式："+modeLabel[g.w.fcSelectedMode], textStyle{Size: fsBody, Col: colText})
							},
							vSpacer(sp8),
							func(gtx C) D {
								if g.w.fcSelectedMode != 2 {
									start, stop := 95, 100
									if g.w.fcSelectedMode == 1 {
										start, stop = 70, 80
									}
									return txt(gtx, fmt.Sprintf("所选预设阈值：%d%% 起充，%d%% 停充", start, stop), textStyle{Size: fsBody2, Col: colText3})
								}
								return formPair(gtx,
									func(gtx C) D {
										return fieldBlock(gtx, "起充阈值（草稿）", func(gtx C) D {
											return col(gtx,
												func(gtx C) D {
													return txt(gtx, fmt.Sprintf("%d%%", g.w.fcStart.value()), textStyle{Size: fsMetric, Col: colOk})
												},
												func(gtx C) D { return g.w.fcStart.layout(gtx) },
												func(gtx C) D {
													return txt(gtx, "电量低于此值时开始充电", textStyle{Size: fsSmall, Col: colText3})
												})
										})
									},
									func(gtx C) D {
										return fieldBlock(gtx, "停充阈值（草稿）", func(gtx C) D {
											return col(gtx,
												func(gtx C) D {
													return txt(gtx, fmt.Sprintf("%d%%", g.w.fcStop.value()), textStyle{Size: fsMetric, Col: colOk})
												},
												func(gtx C) D { return g.w.fcStop.layout(gtx) },
												func(gtx C) D {
													return txt(gtx, "电量达到此值时停止充电", textStyle{Size: fsSmall, Col: colText3})
												})
										})
									})
							},
							vSpacer(sp12),
							func(gtx C) D { return actBtn(gtx, &g.w.fcApply, "应用", btnPri, false) },
							vSpacer(sp8),
							func(gtx C) D {
								return txt(gtx, "应用后生效并保存，开机时自动恢复。", textStyle{Size: fsBody2, Col: colText3})
							})
						return col(gtx, rows...)
					})
				},
				func(gtx C) D {
					return panel(gtx, "电池数据与当前设置", func(gtx C) D {
						hasBat := s.Bat.Design > 0
						status, statusCol := "未读取到电池数据", colText3
						design, full, capacity := "—", "—", "—"
						if hasBat {
							status, statusCol = "已读取电池数据", colOk
							design, full = mAhOrDash(s.Bat.Design), mAhOrDash(s.Bat.FullCharge)
							if s.Bat.FullCharge > 0 {
								capacity = fmt.Sprintf("%d%%", s.Bat.CapacityPct)
							}
						}
						return col(gtx,
							func(gtx C) D { return txt(gtx, status, textStyle{Size: fsBody, Col: statusCol}) },
							vSpacer(sp12),
							func(gtx C) D { return kvRow(gtx, "设计容量", design) },
							vSpacer(sp8),
							func(gtx C) D { return kvRow(gtx, "满充容量", full) },
							vSpacer(sp8),
							func(gtx C) D { return kvRow(gtx, "容量保持率", capacity) },
							vSpacer(sp8),
							func(gtx C) D {
								return txt(gtx, "容量保持率为满充容量与设计容量之比。", textStyle{Size: fsSmall, Col: colText3})
							},
							vSpacer(sp20),
							func(gtx C) D { return txt(gtx, "当前生效设置", textStyle{Size: fsBody, Col: colText}) },
							vSpacer(sp12),
							func(gtx C) D { return kvRow(gtx, "充电模式", activeMode) },
							vSpacer(sp8),
							func(gtx C) D { return kvRow(gtx, "起充阈值", pctOrDash(float32(fc.Start))) },
							vSpacer(sp8),
							func(gtx C) D { return kvRow(gtx, "停充阈值", pctOrDash(float32(fc.Stop))) })
					})
				})
		})
}

// fcRadioRow 标题和描述上下排列，整个自然高度区域均可点击。
func (g *GUI) fcRadioRow(gtx C, clk *widget.Clickable, on bool, lbl, desc string) D {
	return clk.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.Y = 0
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Inset{Top: sp10, Bottom: sp10}.Layout(gtx, func(gtx C) D {
			dotCol := color.NRGBA{R: 0x59, G: 0x63, B: 0x6D, A: 0xFF}
			if on {
				dotCol = pal.Cyan
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					fillCircle(gtx, float32(gtx.Dp(8)), float32(gtx.Dp(8)), float32(gtx.Dp(8)), dotCol)
					if on {
						fillCircle(gtx, float32(gtx.Dp(8)), float32(gtx.Dp(8)), px(gtx, 3.5), pal.Panel)
					}
					return D{Size: image.Pt(gtx.Dp(16), gtx.Dp(16))}
				}),
				layout.Rigid(hSpacer(sp10)),
				layout.Flexed(1, func(gtx C) D {
					return col(gtx,
						func(gtx C) D { return txt(gtx, lbl, textStyle{Size: fsBody, Col: colText}) },
						vSpacer(sp4),
						func(gtx C) D { return txt(gtx, desc, textStyle{Size: fsBody2, Col: colText3}) })
				}))
		})
	})
}

// kbPartNameOf 分区值 → 显示名。
func kbPartNameOf(part string) string {
	for i, v := range kbPartVals {
		if v == part {
			return kbPartNames[i]
		}
	}
	return part
}

// fkSplit 右侧卡片需为键盘和左右内边距留足宽度，否则改为上下排列。
func fkSplit(gtx C, l, r layout.Widget) D {
	const wl, wr float32 = 1, 2
	w := gtx.Constraints.Max.X
	gap := gtx.Dp(gridGap)
	lw := int(float32(w-gap) * wl / (wl + wr))
	rw := w - gap - lw
	if w < gtx.Dp(gridPairW) || rw < gtx.Dp(kbMinW+2*cardPadX) {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(l), layout.Rigid(vSpacer(gridGap)), layout.Rigid(r))
	}
	return grid2(gtx, wl, wr, l, r)
}
