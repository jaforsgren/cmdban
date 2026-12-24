// Shared file: keep in sync with cmdban/internal/adoclient/time_test.go.

package adoclient

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTimeParsesTheFormatsADOWrites(t *testing.T) {
	tests := []struct {
		raw  string
		want time.Time
	}{
		{`"2026-03-04T05:06:07.89Z"`, time.Date(2026, 3, 4, 5, 6, 7, 890e6, time.UTC)},
		{`"2026-03-04T05:06:07+02:00"`, time.Date(2026, 3, 4, 3, 6, 7, 0, time.UTC)},
		{`"2026-03-04T05:06:07"`, time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)},
		{`""`, time.Time{}},
		{`null`, time.Time{}},
	}
	for _, tt := range tests {
		var got Time
		if err := json.Unmarshal([]byte(tt.raw), &got); err != nil {
			t.Fatalf("%s: %v", tt.raw, err)
		}
		if !got.Equal(tt.want) {
			t.Errorf("%s = %v, want %v", tt.raw, got.Time, tt.want)
		}
	}
}

func TestTimeRejectsOtherText(t *testing.T) {
	var got Time
	if err := json.Unmarshal([]byte(`"yesterday"`), &got); err == nil {
		t.Error("want an error")
	}
}
