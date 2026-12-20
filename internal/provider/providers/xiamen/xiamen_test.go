package xiamen

import (
	"fmt"
	"testing"
	"time"

	"github.com/epg-sync/epgsync/internal/model"
)

const layout = "2006-01-02T15:04:05-07:00"

func check(t *testing.T, got []*model.Program, want [][3]string) {
	t.Helper()
	loc := time.FixedZone("UTC+8", 8*3600)
	if len(got) != len(want) {
		t.Fatalf("got %d programs, want %d", len(got), len(want))
	}
	for i, p := range got {
		g := [3]string{p.Title, p.StartTime.In(loc).Format(layout), p.EndTime.In(loc).Format(layout)}
		if g != want[i] {
			t.Errorf("program %d = %v, want %v", i, g, want[i])
		}
	}
}

// 请求不带日期，返回的节目可能不属于要查的那天：不属于的丢弃，跨天的截到当天范围内
func TestParseEPGResponseOtherDay(t *testing.T) {
	p, err := New(&model.ProviderConfig{ID: "xiamen"})
	if err != nil {
		t.Fatal(err)
	}
	ts := func(s string) int64 {
		tm, err := time.Parse(layout, s)
		if err != nil {
			t.Fatal(err)
		}
		return tm.Unix()
	}
	body := fmt.Sprintf(`[
		{"theme":"A","start_time":%d,"end_time":%d},
		{"theme":"B","start_time":%d,"end_time":%d}]`,
		ts("2026-12-20T08:00:00+08:00"), ts("2026-12-20T10:00:00+08:00"),
		ts("2026-12-20T23:00:00+08:00"), ts("2026-12-21T00:30:00+08:00"))

	tests := []struct {
		date string
		want [][3]string
	}{
		{date: "2026-12-19"},
		{date: "2026-12-20", want: [][3]string{
			{"A", "2026-12-20T08:00:00+08:00", "2026-12-20T10:00:00+08:00"},
			{"B", "2026-12-20T23:00:00+08:00", "2026-12-20T23:59:59+08:00"},
		}},
		{date: "2026-12-21", want: [][3]string{
			{"B", "2026-12-21T00:00:00+08:00", "2026-12-21T00:30:00+08:00"},
		}},
		{date: "2026-12-22"},
	}
	for _, tt := range tests {
		t.Run(tt.date, func(t *testing.T) {
			got, err := p.(*XiamenProvider).ParseEPGResponse([]byte(body), "1", "厦门卫视", tt.date)
			if err != nil {
				t.Fatal(err)
			}
			check(t, got, tt.want)
		})
	}
}
