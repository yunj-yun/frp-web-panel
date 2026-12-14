package proxy

import (
	"github.com/yunj-yun/frp-web-panel/pb"
	"testing"
	"time"

	"github.com/yunj-yun/frp-web-panel/models"
)

func TestTrafficHistoryDeltasUsesBaselineOutsideRange(t *testing.T) {
	base := time.Date(2026, 10, 7, 0, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	rows := []*models.HistoryProxyStats{
		{ProxyID: 1, Name: "web", ClientID: "c1", ServerID: "s1", TrafficIn: 100, TrafficOut: 40, StatDate: base},
		{ProxyID: 1, Name: "web", ClientID: "c1", ServerID: "s1", TrafficIn: 160, TrafficOut: 55, StatDate: base.AddDate(0, 0, 1)},
		{ProxyID: 1, Name: "web", ClientID: "c1", ServerID: "s1", TrafficIn: 220, TrafficOut: 75, StatDate: base.AddDate(0, 0, 2)},
	}

	items, totalIn, totalOut := trafficHistoryDeltas(rows, base.AddDate(0, 0, 1), base.AddDate(0, 0, 3))
	if len(items) != 2 || totalIn != 120 || totalOut != 35 {
		t.Fatalf("unexpected range delta: items=%d in=%d out=%d", len(items), totalIn, totalOut)
	}
	if items[0].TrafficIn != 60 || items[0].TrafficOut != 15 || items[1].TrafficIn != 60 || items[1].TrafficOut != 20 {
		t.Fatalf("unexpected daily values: %+v", items)
	}
}

func TestTrafficHistoryDeltasTreatsCounterResetAsNewSegment(t *testing.T) {
	base := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	rows := []*models.HistoryProxyStats{
		{ProxyID: 2, Name: "tcp", TrafficIn: 900, TrafficOut: 800, StatDate: base},
		{ProxyID: 2, Name: "tcp", TrafficIn: 25, TrafficOut: 10, StatDate: base.AddDate(0, 0, 1)},
	}

	items, totalIn, totalOut := trafficHistoryDeltas(rows, base, base.AddDate(0, 0, 2))
	if len(items) != 2 || totalIn != 925 || totalOut != 810 {
		t.Fatalf("reset should start a new segment: items=%d in=%d out=%d", len(items), totalIn, totalOut)
	}
	if items[1].TrafficIn != 25 || items[1].TrafficOut != 10 {
		t.Fatalf("unexpected reset delta: %+v", items[1])
	}
}

func TestTrafficHistoryDeltasSortsSnapshotsBeforeDiffing(t *testing.T) {
	base := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	rows := []*models.HistoryProxyStats{
		{ProxyID: 3, Name: "udp", TrafficIn: 180, TrafficOut: 90, StatDate: base.AddDate(0, 0, 2)},
		{ProxyID: 3, Name: "udp", TrafficIn: 100, TrafficOut: 50, StatDate: base},
		{ProxyID: 3, Name: "udp", TrafficIn: 140, TrafficOut: 70, StatDate: base.AddDate(0, 0, 1)},
	}

	items, totalIn, totalOut := trafficHistoryDeltas(rows, base, base.AddDate(0, 0, 3))
	if len(items) != 3 || totalIn != 180 || totalOut != 90 {
		t.Fatalf("unexpected sorted delta: items=%d in=%d out=%d", len(items), totalIn, totalOut)
	}
	if items[1].TrafficIn != 40 || items[2].TrafficIn != 40 {
		t.Fatalf("snapshots were not sorted before diffing: %+v", items)
	}
}

func TestLiveDayDoesNotSubtractYesterday(t *testing.T) {
	start, end, err := trafficHistoryRange(&pb.ListTrafficHistoryRequest{RecentDays: ptrDays(1)})
	if err != nil || !start.AddDate(0, 0, 1).Equal(end) || start.Hour() != 0 {
		t.Fatal(start, end, err)
	}
	rows := []*models.HistoryProxyStats{
		{ProxyID: 1, TrafficIn: 20, StatDate: start.AddDate(0, 0, -1)},
		{ProxyID: 1, TrafficIn: 65, StatDate: start, Live: true},
		{ProxyID: 1, TrafficIn: 99, StatDate: end},
	}
	items, total, _ := trafficHistoryDeltas(rows, start, end)
	if len(items) != 1 || total != 65 || items[0].StatDay != start.Format(time.DateOnly) {
		t.Fatal(items, total)
	}
}
func ptrDays(d uint32) *uint32 { return &d }

func TestHistoryKeepsDistinctStatsIDsForSameName(t *testing.T) {
	start := time.Date(2026, 12, 13, 0, 0, 0, 0, time.Local)
	rows := []*models.HistoryProxyStats{
		{ProxyID: 4, Name: "web", TrafficIn: 100, StatDate: start},
		{ProxyID: 7, Name: "web", TrafficIn: 120, StatDate: start.AddDate(0, 0, 1)},
	}
	items, in, _ := trafficHistoryDeltas(rows, start, start.AddDate(0, 0, 2))
	if len(items) != 2 || items[0].ProxyId != 4 || items[1].ProxyId != 7 || in != 220 {
		t.Fatal(items, in)
	}
}
