// Shared file: keep in sync with cmdban/internal/pat/manager.go.

package pat

import (
	"fmt"
	"strings"
)

// The PAT manager screen is the same in every app: these rows, keys and messages. Apps that
// don't select PATs (cmdban) leave KeyToggleSelected and KeyActivate unbound.
const (
	ManagerTitle      = "PAT Manager"
	KeyAdd            = "a"
	KeyEdit           = "e"
	KeyDelete         = "x"
	KeyReveal         = "v"
	KeyToggleSelected = " "
	KeyActivate       = "enter"

	EmptyMessage = "No PATs stored yet. Press 'a' to add one."
)

const (
	markerPrimary  = "●"
	markerSelected = "✓"
	markerNone     = " "

	// maskedEnds is how many characters stay visible at each end of a masked token.
	maskedEnds      = 4
	maskedMiddleLen = 12
	maskRune        = "•"
	detailSeparator = " · "
	nameColumnWidth = 20
)

func AddedMessage(name string) string   { return fmt.Sprintf("PAT %q added", name) }
func UpdatedMessage(name string) string { return fmt.Sprintf("PAT %q updated", name) }
func DeletedMessage(name string) string { return fmt.Sprintf("PAT %q deleted", name) }
func ActivatedMessage(name string) string {
	return fmt.Sprintf("PAT %q activated", name)
}
func StoredInMessage(path string) string {
	return fmt.Sprintf("Stored in %s (%#o)", path, StoreFilePerms)
}

// Row is one PAT manager line, as cells the app styles: the selection marker, the name padded to
// its column, provider/organization/username, and the token (masked unless revealed).
type Row struct {
	Marker string
	Name   string
	Detail string
	Token  string
}

// NewRow builds the row for entry with the selection state it has in the app.
func NewRow(entry Entry, selected, primary, revealed bool) Row {
	token := MaskToken(entry.Token)
	if revealed {
		token = entry.Token
	}
	return Row{
		Marker: marker(selected, primary),
		Name:   fmt.Sprintf("%-*s", nameColumnWidth, entry.Name),
		Detail: detail(entry),
		Token:  token,
	}
}

func marker(selected, primary bool) string {
	switch {
	case primary:
		return markerPrimary
	case selected:
		return markerSelected
	}
	return markerNone
}

func detail(entry Entry) string {
	var parts []string
	for _, part := range []string{entry.Provider, entry.Organization, entry.Username} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, detailSeparator)
}

// MaskToken hides all of a short token and the middle of a long one.
func MaskToken(token string) string {
	if len(token) <= 2*maskedEnds {
		return strings.Repeat(maskRune, len(token))
	}
	return token[:maskedEnds] + strings.Repeat(maskRune, maskedMiddleLen) + token[len(token)-maskedEnds:]
}
