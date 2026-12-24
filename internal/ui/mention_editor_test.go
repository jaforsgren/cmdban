package ui

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jaforsgren/cmdban/internal/adoclient"
	"github.com/jaforsgren/cmdban/internal/applog"
	"github.com/jaforsgren/cmdban/internal/azuredevops"
	"github.com/jaforsgren/cmdban/internal/mentioncache"
)

var mentionEditorTestUsers = []adoclient.IdentityRef{
	{ID: "11111111-aaaa", DisplayName: "Jane Doe", UniqueName: "jane@contoso.com"},
	{ID: "22222222-bbbb", DisplayName: "John Smith", UniqueName: "jsmith@contoso.com"},
}

func TestCommentEditorSessionInjectsCompletionIntoNeovim(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	session, err := newCommentEditorSession(1, mentionEditorTestUsers)
	if err != nil {
		t.Fatalf("newCommentEditorSession() error = %v", err)
	}

	cmd := session.command("/opt/homebrew/bin/nvim")

	wantArgs := []string{"/opt/homebrew/bin/nvim", "-S", session.scriptPath, session.commentPath}
	if !reflect.DeepEqual(cmd.Args, wantArgs) {
		t.Errorf("Args = %v, want %v", cmd.Args, wantArgs)
	}
	if !slices.Contains(cmd.Env, mentionUsersEnv+"="+session.usersPath) {
		t.Errorf("Env lacks %s pointing at the users file", mentionUsersEnv)
	}
	var users []adoclient.IdentityRef
	data, err := os.ReadFile(session.usersPath)
	if err != nil || json.Unmarshal(data, &users) != nil || !reflect.DeepEqual(users, mentionEditorTestUsers) {
		t.Errorf("users file = %s (err %v), want the mention users", data, err)
	}
	if script, err := os.ReadFile(session.scriptPath); err != nil || len(script) == 0 {
		t.Errorf("script file missing or empty (err %v)", err)
	}
}

func TestCommentEditorSessionOpensPlainFileOtherwise(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	withUsers, err := newCommentEditorSession(1, mentionEditorTestUsers)
	if err != nil {
		t.Fatalf("newCommentEditorSession() error = %v", err)
	}
	withoutUsers, err := newCommentEditorSession(1, nil)
	if err != nil {
		t.Fatalf("newCommentEditorSession() error = %v", err)
	}

	tests := []struct {
		name    string
		session commentEditorSession
		editor  string
	}{
		{"other editor", withUsers, "vim"},
		{"neovim without users", withoutUsers, "nvim"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := tt.session.command(tt.editor)
			if want := []string{tt.editor, tt.session.commentPath}; !reflect.DeepEqual(cmd.Args, want) {
				t.Errorf("Args = %v, want %v", cmd.Args, want)
			}
			if cmd.Env != nil {
				t.Errorf("Env = %v, want the inherited environment", cmd.Env)
			}
		})
	}
	if withoutUsers.scriptPath != "" {
		t.Errorf("scriptPath = %q, want no script without users", withoutUsers.scriptPath)
	}
}

// mentionTestModel isolates the mention cache from the other tests sharing
// the test HOME, and the editor's temp files from the system temp dir.
func mentionTestModel(t *testing.T) Model {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	m := adoTestModel(t, adoTestConfig())
	m.mentionUsers = mentioncache.New(filepath.Join(t.TempDir(), "mention-users.yaml"))
	return m
}

func TestOpenCommentEditorUsesCachedUsersWithoutFetching(t *testing.T) {
	m := mentionTestModel(t)
	m.mentionUsers.Put(m.adoOrg(), mentionEditorTestUsers, time.Now())

	got, cmd := m.openCommentEditor()

	if cmd == nil {
		t.Fatal("openCommentEditor() returned no command, want the editor")
	}
	if msg := got.(Model).message; msg != "" {
		t.Errorf("message = %q, want the editor opened without loading people", msg)
	}
}

func TestOpenCommentEditorFetchesUncachedUsers(t *testing.T) {
	m := mentionTestModel(t)

	got, cmd := m.openCommentEditor()

	if cmd == nil || got.(Model).message == "" {
		t.Fatalf("cmd = %v, message = %q; want a fetch with a loading message", cmd, got.(Model).message)
	}
}

func TestMentionUsersLoadedCachesUsersAndOpensEditor(t *testing.T) {
	m := mentionTestModel(t)
	org := m.adoOrg()

	got, cmd := m.Update(mentionUsersLoadedMsg{workItemID: 1, org: org, users: mentionEditorTestUsers})

	if cmd == nil {
		t.Fatal("Update() returned no command, want the editor")
	}
	if users, ok := got.(Model).mentionUsers.Fresh(org, time.Now()); !ok || !reflect.DeepEqual(users, mentionEditorTestUsers) {
		t.Errorf("cached users = %v, %v; want the fetched users", users, ok)
	}
}

func TestMentionUsersFallbackOpensEditorWithoutCaching(t *testing.T) {
	m := mentionTestModel(t)

	got, cmd := m.Update(mentionUsersLoadedMsg{workItemID: 1, org: m.adoOrg(), users: mentionEditorTestUsers, orgErr: errBoom})

	if cmd == nil {
		t.Fatal("Update() returned no command, want the editor")
	}
	model := got.(Model)
	if _, ok := model.mentionUsers.Fresh(m.adoOrg(), time.Now()); ok {
		t.Error("the work item's people should not be cached as the organization's users")
	}
	if !slices.ContainsFunc(model.logs.GetLogs(), func(entry applog.LogEntry) bool { return strings.Contains(entry.Message, errBoom.Error()) }) {
		t.Error("expected the reason for the fallback logged")
	}
}

func TestMentionUsersLoadFailureStillOpensEditor(t *testing.T) {
	m := mentionTestModel(t)

	got, cmd := m.Update(mentionUsersLoadedMsg{workItemID: 1, org: m.adoOrg(), err: errBoom})

	if cmd == nil {
		t.Fatal("Update() returned no command, want the editor without completion")
	}
	if _, ok := got.(Model).mentionUsers.Fresh(m.adoOrg(), time.Now()); ok {
		t.Error("a failed fetch should not be cached")
	}
}

// keyPause gives Neovim time to fire TextChangedI after each key; it skips
// the event while typed keys are still pending.
const (
	keyPause        = 100 * time.Millisecond
	neovimStartWait = 5 * time.Second
)

// TestMentionCompletionInNeovim types into a real headless Neovim, key by
// key over its RPC socket as a user would, and checks the saved comment.
func TestMentionCompletionInNeovim(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a real Neovim")
	}
	if _, err := exec.LookPath(neovimEditor); err != nil {
		t.Skip("nvim not installed")
	}

	tests := []struct {
		name string
		keys []string
		want string
	}{
		{"completes by username", []string{"i", "h", "i", " ", "@", "j", "a", "n", "<CR>"}, "hi @<jane@contoso.com>"},
		{"completes by display name", []string{"i", "@", "D", "o", "e", "<CR>"}, "@<jane@contoso.com>"},
		{"tab picks the next match", []string{"i", "@", "j", "<Tab>", "<CR>"}, "@<jsmith@contoso.com>"},
		{"multiple mentions", []string{"i", "@", "j", "a", "n", "<CR>", " ", "@", "s", "m", "i", "<CR>"}, "@<jane@contoso.com> @<jsmith@contoso.com>"},
		{"ignores @ inside a word", []string{"i", "x", "@", "j", "a", "n", "<CR>", "y"}, "x@jan\ny"},
		{"no match keeps enter", []string{"i", "@", "z", "z", "<CR>", "y"}, "@zz\ny"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := typeInCommentEditor(t, tt.keys); got != tt.want {
				t.Errorf("comment = %q, want %q", got, tt.want)
			}
		})
	}
}

func typeInCommentEditor(t *testing.T, keys []string) string {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	session, err := newCommentEditorSession(1, mentionEditorTestUsers)
	if err != nil {
		t.Fatalf("newCommentEditorSession() error = %v", err)
	}
	address := freeLocalAddress(t)

	cmd := session.command(neovimEditor)
	cmd.Args = slices.Insert(cmd.Args, 1, "--headless", "--clean", "--listen", address)
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting nvim: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() { cmd.Process.Kill() })

	waitForListener(t, address)
	for _, key := range append(keys, "<Esc>:wq<CR>") {
		if out, err := exec.Command(neovimEditor, "--server", address, "--remote-send", key).CombinedOutput(); err != nil {
			t.Fatalf("sending %q: %v: %s", key, err, out)
		}
		time.Sleep(keyPause)
	}
	select {
	case <-done:
	case <-time.After(neovimStartWait):
		t.Fatal("nvim did not exit after :wq")
	}

	content, err := os.ReadFile(session.commentPath)
	if err != nil {
		t.Fatalf("reading comment: %v", err)
	}
	return strings.TrimRight(string(content), "\n")
}

// freeLocalAddress is a TCP address for Neovim to listen on; a unix socket
// under the test temp dir can exceed the platform's socket path limit.
func freeLocalAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("finding a free port: %v", err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func waitForListener(t *testing.T, address string) {
	t.Helper()
	deadline := time.Now().Add(neovimStartWait)
	for time.Now().Before(deadline) {
		if conn, err := net.Dial("tcp", address); err == nil {
			conn.Close()
			return
		}
		time.Sleep(keyPause)
	}
	t.Fatal("nvim did not start listening")
}

func TestLoadedCommentsShowMentionsByName(t *testing.T) {
	m := mentionTestModel(t)
	m.mentionUsers.Put(m.adoOrg(), mentionEditorTestUsers[:1], time.Now())
	comments := []azuredevops.Comment{
		{Text: "hi", CreatedBy: mentionEditorTestUsers[1]},
		{Text: "@<11111111-aaaa> and @<22222222-bbbb>", CreatedBy: mentionEditorTestUsers[0]},
	}
	m.commentsWorkItemID = 1

	got, _ := m.Update(commentsLoadedMsg{workItemID: 1, comments: comments})

	if text := got.(Model).comments[1].Text; text != "@Jane Doe and @John Smith" {
		t.Errorf("comment text = %q, want mentions shown by name", text)
	}
}
