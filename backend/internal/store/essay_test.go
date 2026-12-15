package store

import (
	"testing"
	"time"
)

func TestDayStart(t *testing.T) {
	jstZone := time.FixedZone("JST", 9*60*60)
	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"日本時間の昼", time.Date(2026, 12, 16, 12, 0, 0, 0, jstZone), time.Date(2026, 12, 16, 0, 0, 0, 0, jstZone)},
		// UTC 15:00 は日本時間の翌日 0:00
		{"UTC 14:59 はまだ同じ日", time.Date(2026, 12, 15, 14, 59, 0, 0, time.UTC), time.Date(2026, 12, 15, 0, 0, 0, 0, jstZone)},
		{"UTC 15:00 で日付が変わる", time.Date(2026, 12, 15, 15, 0, 0, 0, time.UTC), time.Date(2026, 12, 16, 0, 0, 0, 0, jstZone)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DayStart(tt.now); !got.Equal(tt.want) {
				t.Errorf("DayStart = %v, want %v", got, tt.want)
			}
		})
	}
}
