package ifeng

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

// 接口只给 UTC 开始时间：最后一个节目到它开始那天（北京时间）的 23:59:59
func TestParseEPGResponseLastProgramEnd(t *testing.T) {
	p, err := New(&model.ProviderConfig{ID: "fengshow"})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, body string
		want       [][3]string
	}{
		{
			name: "最后一个节目在 UTC 16:00 前开始",
			body: `[{"title":"A","event_time":"2026-12-20T12:00:00.000Z"},{"title":"B","event_time":"2026-12-20T14:00:00.000Z"}]`,
			want: [][3]string{
				{"A", "2026-12-20T20:00:00+08:00", "2026-12-20T22:00:00+08:00"},
				{"B", "2026-12-20T22:00:00+08:00", "2026-12-20T23:59:59+08:00"},
			},
		},
		{
			name: "最后一个节目在 UTC 16:00 后开始，北京时间已是次日",
			body: `[{"title":"A","event_time":"2026-12-20T14:00:00.000Z"},{"title":"B","event_time":"2026-12-20T16:30:00.000Z"}]`,
			want: [][3]string{
				{"A", "2026-12-20T22:00:00+08:00", "2026-12-21T00:30:00+08:00"},
				{"B", "2026-12-21T00:30:00+08:00", "2026-12-21T23:59:59+08:00"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := p.(*IfengProvider).ParseEPGResponse([]byte(tt.body), "1", "凤凰中文")
			if err != nil {
				t.Fatal(err)
			}
			check(t, got, tt.want)
		})
	}
}
