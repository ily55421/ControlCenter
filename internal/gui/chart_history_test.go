package gui

import (
	"image"
	"math"
	"testing"
	"time"
)

func TestChartHistoryPreservesZeroAndMissingValues(t *testing.T) {
	gui := new(GUI)
	now := time.Unix(1700000000, 0)
	gui.recordCPUHistory(now, 0, 0)
	if !math.IsNaN(gui.cpuTempH[0]) || gui.cpuUtilH[0] != 0 {
		t.Fatalf("缺失温度和真实零利用率混淆: temp=%v util=%v", gui.cpuTempH, gui.cpuUtilH)
	}
	gui.recordCPUHistory(now.Add(time.Second), 70, -1)
	if gui.cpuTempH[1] != 70 || !math.IsNaN(gui.cpuUtilH[1]) {
		t.Fatalf("有效温度和缺失利用率混淆: temp=%v util=%v", gui.cpuTempH, gui.cpuUtilH)
	}
	for i := 2; i < 70; i++ {
		gui.recordCPUHistory(now.Add(time.Duration(i)*time.Second), 72, 20)
	}
	if len(gui.cpuTempH) != 60 || len(gui.cpuUtilH) != 60 || len(gui.cpuHistTimes) != 60 {
		t.Fatalf("历史数组长度失配: %d/%d/%d", len(gui.cpuTempH), len(gui.cpuUtilH), len(gui.cpuHistTimes))
	}
	gui.recordCPUHistory(now.Add(5*time.Minute), 68, 5)
	if len(gui.cpuTempH) != 1 || len(gui.cpuHistTimes) != 1 || gui.cpuTempH[0] != 68 {
		t.Fatal("采样中断后仍保留旧历史")
	}
	gui.recordWattHistory(now, EnergySampleOut{Watt: 12})
	gui.recordWattHistory(now.Add(time.Second), EnergySampleOut{Watt: 14})
	gui.recordWattHistory(now.Add(time.Minute), EnergySampleOut{Watt: 9})
	if len(gui.wattHist) != 1 || gui.wattHist[0] != 9 || gui.histMeta.Watt != 9 {
		t.Fatal("功耗历史中断或元数据更新不正确")
	}
	gui.resetPageHistory()
	if len(gui.cpuTempH)+len(gui.cpuUtilH)+len(gui.cpuHistTimes)+len(gui.wattHist)+len(gui.wattHistTimes) != 0 {
		t.Fatal("页面切换没有清理所有历史数组")
	}
}

func TestChartRunsUseTimeAndBreakAtMissingSamples(t *testing.T) {
	now := time.Unix(1700000000, 0)
	plot := image.Rect(40, 20, 640, 120)
	times := []time.Time{now.Add(-10 * time.Second), now.Add(-9 * time.Second), now.Add(-time.Second), now}
	runs := chartRuns([]float64{50, 60, 40, 0}, times, plot, 100, now)
	if len(runs) != 2 || len(runs[0]) != 2 || len(runs[1]) != 2 {
		t.Fatalf("跨采样中断连线: %+v", runs)
	}
	if runs[0][0].X != 540 || runs[1][1].X != 640 || runs[1][1].Y != 120 {
		t.Fatalf("时间轴或真实零值坐标不正确: %+v", runs)
	}
	runs = chartRuns([]float64{50, math.NaN(), 0}, nil, plot, 100, now)
	if len(runs) != 2 || len(runs[0]) != 1 || len(runs[1]) != 1 {
		t.Fatal("缺失值被连接成有效曲线")
	}
	stale := []time.Time{now.Add(-2 * time.Minute), now.Add(-time.Minute - time.Second)}
	if got := chartRuns([]float64{40, 50}, stale, plot, 100, now); len(got) != 0 {
		t.Fatalf("窗口外历史仍被展示: %+v", got)
	}
	if got := chartRuns([]float64{10}, nil, plot, 0, now); len(got) != 0 {
		t.Fatal("无效量程仍生成坐标")
	}
}
