// Shared file: keep in sync with cmdban/internal/adoclient/mentions_test.go.

package adoclient

import "testing"

var mentionTestUsers = []IdentityRef{
	{ID: "11111111-aaaa", DisplayName: "Jane Doe", UniqueName: "jane@contoso.com"},
	{ID: "22222222-bbbb", DisplayName: "John Smith", UniqueName: "john@contoso.com"},
}

func TestResolveMentions(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"single mention", "ping @<jane@contoso.com>", "ping @<11111111-aaaa>"},
		{"multiple mentions", "@<jane@contoso.com> and @<john@contoso.com>, please review", "@<11111111-aaaa> and @<22222222-bbbb>, please review"},
		{"repeated mention", "@<jane@contoso.com> @<jane@contoso.com>", "@<11111111-aaaa> @<11111111-aaaa>"},
		{"case insensitive", "@<Jane@Contoso.com>", "@<11111111-aaaa>"},
		{"unknown user kept", "@<nobody@contoso.com>", "@<nobody@contoso.com>"},
		{"plain email kept", "mail jane@contoso.com", "mail jane@contoso.com"},
		{"no mentions", "just text", "just text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResolveMentions(tt.text, mentionTestUsers); got != tt.want {
				t.Errorf("ResolveMentions() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveMentionsWithoutUsersKeepsText(t *testing.T) {
	text := "@<jane@contoso.com>"
	if got := ResolveMentions(text, nil); got != text {
		t.Errorf("ResolveMentions() = %q, want %q", got, text)
	}
}

func TestDisplayMentions(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"multiple mentions", "@<11111111-aaaa> and @<22222222-BBBB>", "@Jane Doe and @John Smith"},
		{"unknown id kept", "@<99999999-zzzz> hi", "@<99999999-zzzz> hi"},
		{"no mentions", "just text", "just text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DisplayMentions(tt.text, mentionTestUsers); got != tt.want {
				t.Errorf("DisplayMentions() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolvedMentionsDisplayAsNames(t *testing.T) {
	resolved := ResolveMentions("@<jane@contoso.com>", mentionTestUsers)
	if got := DisplayMentions(resolved, mentionTestUsers); got != "@Jane Doe" {
		t.Errorf("round trip = %q, want %q", got, "@Jane Doe")
	}
}

func TestMentionedIDsListsEachTargetOnce(t *testing.T) {
	got := MentionedIDs("@<11111111-aaaa> and @<22222222-bbbb>, again @<11111111-AAAA>; mail a@b.c")
	want := []string{"11111111-aaaa", "22222222-bbbb"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("MentionedIDs() = %v, want %v", got, want)
	}
}
