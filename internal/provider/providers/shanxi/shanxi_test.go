package shanxi

import (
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

// 接口只给 HH:MM：最后一个节目跨零点时截到当天结束，其余起止倒置的当作脏数据丢弃
func TestParseEPGResponseOvernight(t *testing.T) {
	p, err := New(&model.ProviderConfig{ID: "shanxi"})
	if err != nil {
		t.Fatal(err)
	}
	// 解析时按固定长度去掉 19 字节的前缀和 1 字节的后缀，内容不影响结果
	wrap := func(s string) []byte { return []byte("0123456789012345678" + s + ")") }

	for _, end := range []string{"00:20", "00:00"} {
		t.Run("最后一个节目到 "+end, func(t *testing.T) {
			got, err := p.(*ShanxiProvider).ParseEPGResponse(wrap(`[
				{"name":"A","start":"22:00","end":"23:30"},
				{"name":"B","start":"23:30","end":"`+end+`"}]`), "1", "陕西卫视", "2026-12-20")
			if err != nil {
				t.Fatal(err)
			}
			check(t, got, [][3]string{
				{"A", "2026-12-20T22:00:00+08:00", "2026-12-20T23:30:00+08:00"},
				{"B", "2026-12-20T23:30:00+08:00", "2026-12-20T23:59:59+08:00"},
			})
		})
	}

	t.Run("中间的倒置数据丢弃", func(t *testing.T) {
		got, err := p.(*ShanxiProvider).ParseEPGResponse(wrap(`[
			{"name":"坏数据","start":"10:00","end":"09:00"},
			{"name":"B","start":"11:00","end":"12:00"}]`), "1", "陕西卫视", "2026-12-20")
		if err != nil {
			t.Fatal(err)
		}
		check(t, got, [][3]string{{"B", "2026-12-20T11:00:00+08:00", "2026-12-20T12:00:00+08:00"}})
	})
}
