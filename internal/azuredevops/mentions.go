package azuredevops

import (
	"regexp"
	"strings"
)

// mentionPattern matches @<...> mentions. Markdown work item comments mention
// someone as @<identity id>, while the comment editor inserts the readable
// @<uniqueName>, so mentions are swapped between the two forms.
var mentionPattern = regexp.MustCompile(`@<([^<>\s]+)>`)

// ResolveMentions rewrites @<uniqueName> mentions of known users to the
// @<id> form ADO notifies; mentions of anyone else are left as written.
func ResolveMentions(text string, users []IdentityRef) string {
	idsByName := make(map[string]string, len(users))
	for _, user := range users {
		idsByName[strings.ToLower(user.UniqueName)] = "@<" + user.ID + ">"
	}
	return replaceMentions(text, idsByName)
}

// DisplayMentions shows @<id> mentions of known users as @DisplayName, the
// way ADO renders them; unknown ids are left as written.
func DisplayMentions(text string, users []IdentityRef) string {
	namesByID := make(map[string]string, len(users))
	for _, user := range users {
		namesByID[strings.ToLower(user.ID)] = "@" + user.DisplayName
	}
	return replaceMentions(text, namesByID)
}

// replaceMentions swaps each mention whose lowercased target is in
// replacements.
func replaceMentions(text string, replacements map[string]string) string {
	return mentionPattern.ReplaceAllStringFunc(text, func(mention string) string {
		target := mentionPattern.FindStringSubmatch(mention)[1]
		if replacement, ok := replacements[strings.ToLower(target)]; ok {
			return replacement
		}
		return mention
	})
}
