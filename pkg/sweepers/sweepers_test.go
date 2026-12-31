package sweepers

import (
	"testing"
	"time"
)

func TestInUse(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		created time.Time
		want    bool
	}{
		{name: "just created", created: now.Add(-time.Minute), want: true},
		{name: "older than the grace period", created: now.Add(-gracePeriod - time.Minute), want: false},
		{name: "unknown creation date", created: unixMilli(0), want: false},
		{name: "milliseconds", created: unixMilli(int(now.Add(-time.Minute).UnixMilli())), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := inUse(tt.created); got != tt.want {
				t.Errorf("inUse() = %v, want %v", got, tt.want)
			}
		})
	}
}
