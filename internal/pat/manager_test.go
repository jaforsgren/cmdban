// Shared file: keep in sync with cmdban/internal/pat/manager_test.go.

package pat

import "testing"

func TestNewRow(t *testing.T) {
	entry := Entry{Name: "work", Token: "abcdefghijklmnop", Provider: "azuredevops", Organization: "org"}
	tests := []struct {
		name                        string
		selected, primary, revealed bool
		wantMarker, wantToken       string
	}{
		{"plain", false, false, false, " ", "abcd••••••••••••mnop"},
		{"selected", true, false, false, "✓", "abcd••••••••••••mnop"},
		{"primary", true, true, false, "●", "abcd••••••••••••mnop"},
		{"revealed", false, false, true, " ", "abcdefghijklmnop"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := NewRow(entry, tt.selected, tt.primary, tt.revealed)
			if row.Marker != tt.wantMarker || row.Token != tt.wantToken {
				t.Errorf("row = %+v", row)
			}
			if row.Name != "work                " || row.Detail != "azuredevops · org" {
				t.Errorf("name = %q, detail = %q", row.Name, row.Detail)
			}
		})
	}
}

func TestMaskTokenHidesShortTokensEntirely(t *testing.T) {
	if got := MaskToken("short"); got != "•••••" {
		t.Errorf("MaskToken = %q", got)
	}
}

func TestMessages(t *testing.T) {
	cases := map[string]string{
		AddedMessage("w"):     `PAT "w" added`,
		UpdatedMessage("w"):   `PAT "w" updated`,
		DeletedMessage("w"):   `PAT "w" deleted`,
		ActivatedMessage("w"): `PAT "w" activated`,
		StoredInMessage("/p"): "Stored in /p (0600)",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("message = %q, want %q", got, want)
		}
	}
}
