package gui

import (
	"image"
	"math"
	"time"

	"gioui.org/f32"
)

const historyWindow = time.Minute
const historyMaxGap = 3 * time.Second

func historyInterrupted(times []time.Time, now time.Time) bool {
	if len(times) == 0 {
		return false
	}
	gap := now.Sub(times[len(times)-1])
	return gap < 0 || gap > historyMaxGap
}

// historyStart 同时限制真实时间范围和样本数量。
func historyStart(times []time.Time, now time.Time) int {
	start := max(0, len(times)-60)
	cutoff := now.Add(-historyWindow)
	for start < len(times) && times[start].Before(cutoff) {
		start++
	}
	return start
}

func (g *GUI) recordCPUHistory(now time.Time, temp, util int) {
	g.histMu.Lock()
	defer g.histMu.Unlock()
	if historyInterrupted(g.cpuHistTimes, now) {
		g.cpuTempH, g.cpuUtilH, g.cpuHistTimes = nil, nil, nil
	}
	t, u := float64(temp), float64(util)
	if temp <= 0 {
		t = math.NaN()
	}
	if util < 0 || util > 100 {
		u = math.NaN()
	}
	g.cpuTempH = append(g.cpuTempH, t)
	g.cpuUtilH = append(g.cpuUtilH, u)
	g.cpuHistTimes = append(g.cpuHistTimes, now)
	start := historyStart(g.cpuHistTimes, now)
	g.cpuTempH = g.cpuTempH[start:]
	g.cpuUtilH = g.cpuUtilH[start:]
	g.cpuHistTimes = g.cpuHistTimes[start:]
}

func (g *GUI) recordWattHistory(now time.Time, sample EnergySampleOut) {
	g.histMu.Lock()
	defer g.histMu.Unlock()
	if historyInterrupted(g.wattHistTimes, now) {
		g.wattHist, g.wattHistTimes = nil, nil
	}
	g.wattHist = append(g.wattHist, sample.Watt)
	g.wattHistTimes = append(g.wattHistTimes, now)
	start := historyStart(g.wattHistTimes, now)
	g.wattHist = g.wattHist[start:]
	g.wattHistTimes = g.wattHistTimes[start:]
	g.histMeta = sample
}

func chartClock(gtx C, times []time.Time) time.Time {
	if !gtx.Now.IsZero() {
		return gtx.Now
	}
	if len(times) > 0 {
		return times[len(times)-1]
	}
	return time.Now()
}

// chartRuns 将缺失值、时间间断和窗口外样本分开，禁止跨空白连线。
// 没有时间戳的离屏快照沿用 60 点的显示方式。
func chartRuns(data []float64, times []time.Time, plot image.Rectangle, maximum float64, now time.Time) [][]f32.Point {
	if maximum <= 0 || math.IsNaN(maximum) || math.IsInf(maximum, 0) {
		return nil
	}
	var runs [][]f32.Point
	var points []f32.Point
	flush := func() {
		if len(points) > 0 {
			runs = append(runs, points)
			points = nil
		}
	}
	timed := len(times) == len(data) && len(times) > 0
	for i, value := range data {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			flush()
			continue
		}
		frac := float64(len(data)-1-i) / 59
		if timed {
			age := now.Sub(times[i])
			if age < 0 || age > historyWindow {
				flush()
				continue
			}
			frac = age.Seconds() / historyWindow.Seconds()
			if i > 0 && times[i].Sub(times[i-1]) > historyMaxGap {
				flush()
			}
		}
		x := float32(plot.Max.X) - float32(frac)*float32(plot.Dx())
		y := float32(plot.Max.Y) - clamp01(float32(value/maximum))*float32(plot.Dy())
		points = append(points, f32.Pt(x, y))
	}
	flush()
	return runs
}
