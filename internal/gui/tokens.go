// tokens — 设计令牌:配色、度量、圆角、字阶。
//
// 这里是**唯一**允许出现颜色/尺寸常量的地方:页面代码只允许引用这些令牌,
// 不要再裸写 color.NRGBA{...} 或魔法数字大小。改配色只改这一个文件。
//
// 取值原则(与 docs/gio-optimization.md 一致):
//   - 背景不用纯黑(#000),用略偏蓝的 #070A0F:纯黑上的 1px 描边会"发光发脏";
//   - 描边绝不用纯灰实线,#3A3F47 这类实线在 OLED/低亮度屏上会发灰,
//     改用 rgba(148,163,184,.13) 与背景自然融合,圆角处也不会出硬边;
//   - 文本分四级,标题不再与正文同色同重。
package gui

import "image/color"

// ---------- 背景 ----------

var (
	colBg      = color.NRGBA{R: 0x08, G: 0x09, B: 0x11, A: 0xFF} // 深墨紫窗口底
	colSurface = color.NRGBA{R: 0x12, G: 0x13, B: 0x1D, A: 0xFF} // 卡片底
	colSunken  = color.NRGBA{R: 0x0D, G: 0x0E, B: 0x18, A: 0xFF} // 内嵌区(输入框/图表/键帽底)
	colBar     = color.NRGBA{R: 0x0A, G: 0x0B, B: 0x14, A: 0xFF} // 侧栏/标题栏
	colHover   = color.NRGBA{R: 0x1B, G: 0x1B, B: 0x29, A: 0xFF} // 悬停底
	colActive  = color.NRGBA{R: 0x25, G: 0x22, B: 0x35, A: 0xFF} // 选中底

	colKeyTop    = color.NRGBA{R: 0x1C, G: 0x20, B: 0x2D, A: 0xFF}
	colKeyBottom = color.NRGBA{R: 0x12, G: 0x15, B: 0x21, A: 0xFF}
	colKeyBorder = color.NRGBA{R: 0x3B, G: 0x40, B: 0x55, A: 0xFF}
	colKeyLabel  = color.NRGBA{R: 0xF1, G: 0xF2, B: 0xFA, A: 0xFF}
)

// ---------- 描边(一律半透明,不用纯灰实线) ----------

var (
	colLine     = color.NRGBA{R: 0xA8, G: 0xA5, B: 0xC7, A: 0x28} // 16% 紫灰描边
	colLineSoft = color.NRGBA{R: 0xA8, G: 0xA5, B: 0xC7, A: 0x17} // 9% 弱分隔
	colLineHi   = color.NRGBA{R: 0xC2, G: 0xBA, B: 0xE8, A: 0x58} // 悬停/强调描边
	colTopHi    = color.NRGBA{R: 0xC8, G: 0xFF, B: 0x31, A: 0x16} // 荧光黄绿顶边高光
)

// ---------- 文本四级 ----------

var (
	colText  = color.NRGBA{R: 0xF2, G: 0xF2, B: 0xFB, A: 0xFF} // 主文本/标题
	colText2 = color.NRGBA{R: 0xC5, G: 0xC4, B: 0xD6, A: 0xFF} // 次级文本
	colText3 = color.NRGBA{R: 0x9D, G: 0x9E, B: 0xB2, A: 0xFF} // 说明/标签
	colText4 = color.NRGBA{R: 0x82, G: 0x84, B: 0x9A, A: 0xFF} // 页脚/辅助信息
)

// ---------- 语义色 ----------

var (
	colAccent = color.NRGBA{R: 0xC8, G: 0xFF, B: 0x31, A: 0xFF} // 荧光黄绿(主操作)
	colOk     = color.NRGBA{R: 0x54, G: 0xE8, B: 0xA6, A: 0xFF} // 清亮薄荷绿
	colWarn   = color.NRGBA{R: 0xFF, G: 0xC8, B: 0x57, A: 0xFF} // 琥珀黄
	colDanger = color.NRGBA{R: 0xFF, G: 0x5C, B: 0x7A, A: 0xFF} // 热珊瑚红
	colViolet = color.NRGBA{R: 0xB7, G: 0x9C, B: 0xFF, A: 0xFF} // 紫电(次强调)
)

// ---------- 度量(单位 Dp) ----------

const (
	rCard  = 16 // 卡片圆角
	rCtl   = 10 // 控件圆角(按钮/输入框/下拉)
	rChip  = 9  // 胶囊/徽章圆角
	rSmall = 8  // 小块(图标胶囊/键帽)

	sp4, sp6, sp8, sp10, sp12, sp16, sp20 = 4, 6, 8, 10, 12, 16, 20 // 间距阶梯

	// 保留正文可读字号，收紧卡片标题与正文留白，把空间留给读数和操作。
	cardPadX   = 20  // 卡片左右内边距
	cardPadY   = 16  // 卡片上下内边距
	hdrH       = 48  // 卡片头部高
	shellHdrH  = 52  // 标题栏高
	modelineH  = 30  // 型号栏高
	navH       = 44  // 侧栏单行项高
	navW       = 200 // 侧栏展开宽
	navWMin    = 60  // 侧栏收起宽
	ctlH       = 40  // 控件高(按钮/输入框/下拉)
	listRowH   = 36  // 下拉列表单行高
	footH      = 34  // 页脚信息条高
	btnH       = 38  // 按钮高
	switchW    = 48  // 开关宽
	switchH    = 27  // 开关高
	iconChipSz = 34  // 卡片头部图标胶囊边长
	navIconDp  = 19  // 侧栏图标尺寸
	navBarW    = 3   // 选中项左缘强调条宽
	gridGap    = 20  // 双列栅格列间距

	// LED 键盘图几何。原先写死 36/5 **设备像素**,高缩放下整张图不放大、
	// 长标签被键帽裁掉;改为 Dp 后由 Snap 折算。
	kbKeyH   = 36 // 键帽高
	kbKeyGap = 5  // 键帽间距

	// 页面骨架:layoutPage 的 Inset 与默认窗口尺寸计算共用同一组数,
	// 任何一处另写一遍都会在改边距时静默破坏窗口高度(曾致默认开窗即出滚动条)。
	pageTopH   = 18   // 页面上边距
	pageBotH   = 20   // 页面底部留白,不额外挤占首屏
	pageSideW  = 20   // 页面左右边距
	scrollBarW = 12   // 滚动条右缘占位
	pageBudget = 1180 // 页面自然高度的测试预算

	// 窗口与响应式断点
	winEdgeW    = 8    // 默认窗口与屏幕工作区之间留白
	defWinW     = 1400 // 默认窗口宽
	defWinH     = 900  // 默认窗口高,长页面滚动而不占满屏幕
	minWinW     = 1000 // 窗口最小宽
	minWinH     = 560  // 窗口最小高
	gridWideW   = 1320 // 资讯/偏好子栅格开始并排的宽度断点
	gridPairW   = 900  // grid2 退化为单列的宽度断点
	halfMinW    = 210  // 半宽卡片可用的最小宽度(不足则单列)
	formColMinW = 240  // 表单字段双列时每列的最小可读宽度

	// 内容区与复杂图形的自适应尺寸。
	// 页面内容宽度上限:超宽窗口下内容左对齐,不把小卡片无限拉宽
	// (与 docs/05-UI设计规范.md 的 1440dp 目标一致)。
	contentMaxW = 1440
	// 键盘图最小可读宽度:再窄就把键帽压到标签放不下(实测 17 列 5 字符标签
	// 需要约 680dp)。不足时保持该宽度并在卡片内局部横向滚动。
	kbMinW = 680
	// 风扇曲线最小列宽;实际按卡片可用宽度等分,最多三列。
	curveColW = 240
	// 超宽卡片里的滑块宽度上限,避免滑块跟随容器无限拉长(比例失衡)。
	sliderMaxW = 360
	// LED 设置区(色环 / 亮度 / 灯效)的紧凑宽度上限:超宽卡片里不把这些控件拉散。
	ledSettingsW = 460
	// LED 色环直径。
	wheelSz = 210

	// 标题栏右侧控件
	winBtnW   = 36 // 最小化/最大化/关闭按钮宽
	infoBtnW  = 32 // 信息按钮宽
	infoBtnH  = 26 // 信息按钮胶囊高
	appIconDp = 22 // 标题栏应用图标边长
	headerGap = 8  // 控件之间的间距
	headerPad = 4  // 右侧留白
)

// ---------- 字阶(Sp) ----------

const (
	fsStat      = 36   // 数字三联的大数字(MHz / 利用率 / 温度)
	fsMetric    = 28   // 总览指标,预留单位与多位数宽度
	fsHero      = 56   // 单页主数字(电池百分比)
	fsTitle     = 22   // 页面/卡片标题
	fsPageTitle = 30   // 页面主标题
	fsCardTitle = 17   // 卡片标题
	fsBig       = 15   // 卡片标题正文
	fsBody      = 14   // 常规正文
	fsBody2     = 13   // 次级正文/键值
	fsSmall     = 12.5 // 说明文字
	fsMicro     = 11.5 // mono 小标签
	fsTiny      = 11   // 页脚/极小标注
)

// alpha 返回带透明度的颜色副本。
func alpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}
