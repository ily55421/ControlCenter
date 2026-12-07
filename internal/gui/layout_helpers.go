package gui

import (
	"image"

	"gioui.org/layout"
	"gioui.org/widget"
)

// formPair 按字段最小可读宽度排成两列；窄卡片按阅读顺序纵向排列。
// 不预布局控件，避免在测量时重复消费点击或提交命令。
func formPair(gtx C, left, right layout.Widget) D {
	w, gap := gtx.Constraints.Max.X, gtx.Dp(sp16)
	if w < 2*gtx.Dp(formColMinW)+gap {
		return col(gtx, left, vSpacer(sp12), right)
	}
	lw := (w - gap) / 2
	cell := func(width int, child layout.Widget) layout.Widget {
		return func(gtx C) D {
			gtx.Constraints.Min = image.Pt(width, 0)
			gtx.Constraints.Max.X = width
			return child(gtx)
		}
	}
	return layout.Flex{Alignment: layout.Start}.Layout(gtx,
		layout.Rigid(cell(lw, left)),
		layout.Rigid(hSpacerSP(gap)),
		layout.Rigid(cell(w-gap-lw, right)),
	)
}

// controlRow 标签使用剩余宽度，固定控件保持可操作的尺寸。
func controlRow(gtx C, label string, control layout.Widget) D {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx C) D {
			return txt(gtx, label, textStyle{Size: fsBody, Col: colText2})
		}),
		layout.Rigid(hSpacer(sp12)),
		layout.Rigid(control),
	)
}

// fieldBlock 将字段名称和控件分行，单位可直接写在字段名称中。
func fieldBlock(gtx C, label string, control layout.Widget) D {
	return col(gtx,
		func(gtx C) D { return txt(gtx, label, textStyle{Size: fsBody2, Col: colText3}) },
		vSpacer(sp6),
		control,
	)
}

// disclosureState 只记录展示状态，不能重建或复制其中的 Clickable。
type disclosureState struct {
	click widget.Clickable
	open  bool
}

// disclosurePanel 收起时只绘制标题与摘要，不布局编辑器或保留正文空白。
func disclosurePanel(gtx C, state *disclosureState, title, summary string, body layout.Widget) D {
	for state.click.Clicked(gtx) {
		state.open = !state.open
	}
	action := "展开"
	if state.open {
		action = "收起"
	} else {
		body = nil
	}
	return card(gtx, cardOpt{
		title:  title,
		sub:    summary,
		action: func(gtx C) D { return button(gtx, &state.click, action, btnGhost, false) },
	}, body)
}
