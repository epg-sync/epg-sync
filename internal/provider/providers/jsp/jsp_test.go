package jsp

import (
	"testing"

	"github.com/epg-sync/epgsync/internal/model"
)

func parse(t *testing.T, body string) []*model.Program {
	t.Helper()
	p, err := New(&model.ProviderConfig{ID: "jsp"})
	if err != nil {
		t.Fatal(err)
	}
	programs, err := p.(*JspProvider).ParseEPGResponse([]byte(body), "87", "江西卫视", "2026-12-20")
	if err != nil {
		t.Fatal(err)
	}
	return programs
}

// 接口只给开始时间：结束时间取下一个节目的开始时间，最后一个节目到当天 23:59:59
func TestParseEPGResponseEndTime(t *testing.T) {
	tests := []struct {
		name string
		body string
		want [][3]string
	}{
		{
			name: "多个节目首尾相接",
			body: `{"code":0,"result":[
				{"programName":"A","playTime":"2026-12-20 00:10:00"},
				{"programName":"B","playTime":"2026-12-20 08:00:00"},
				{"programName":"C","playTime":"2026-12-20 22:15:00"}]}`,
			want: [][3]string{
				{"A", "2026-12-20T00:10:00+08:00", "2026-12-20T08:00:00+08:00"},
				{"B", "2026-12-20T08:00:00+08:00", "2026-12-20T22:15:00+08:00"},
				{"C", "2026-12-20T22:15:00+08:00", "2026-12-20T23:59:59+08:00"},
			},
		},
		{
			name: "跳过时间无法解析的节目",
			body: `{"code":0,"result":[
				{"programName":"A","playTime":"2026-12-20 08:00:00"},
				{"programName":"坏数据","playTime":""},
				{"programName":"C","playTime":"2026-12-20 12:30:00"}]}`,
			want: [][3]string{
				{"A", "2026-12-20T08:00:00+08:00", "2026-12-20T12:30:00+08:00"},
				{"C", "2026-12-20T12:30:00+08:00", "2026-12-20T23:59:59+08:00"},
			},
		},
		{
			name: "没有节目",
			body: `{"code":0,"result":[]}`,
		},
	}

	const layout = "2006-01-02T15:04:05-07:00"
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parse(t, tt.body)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d programs, want %d", len(got), len(tt.want))
			}
			for i, p := range got {
				g := [3]string{p.Title, p.StartTime.Format(layout), p.EndTime.Format(layout)}
				if g != tt.want[i] {
					t.Errorf("program %d = %v, want %v", i, g, tt.want[i])
				}
			}
		})
	}
}
