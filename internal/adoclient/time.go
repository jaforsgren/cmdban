// Shared file: keep in sync with cmdban/internal/adoclient/time.go.

package adoclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// zonelessTimeLayout is how Azure DevOps writes some dates, such as the zero date of an unset
// field, without a time zone; they are UTC.
const zonelessTimeLayout = "2006-01-02T15:04:05.999999999"

// Time is a date from the API. An absent, null or empty date is the zero time.
type Time struct {
	time.Time
}

func (t *Time) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		t.Time = time.Time{}
		return nil
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == "" {
		t.Time = time.Time{}
		return nil
	}
	for _, layout := range []string{time.RFC3339Nano, zonelessTimeLayout} {
		if parsed, err := time.Parse(layout, raw); err == nil {
			t.Time = parsed
			return nil
		}
	}
	return fmt.Errorf("parsing ADO date %q", raw)
}
