package ui

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"cmdban/internal/azuredevops"
	"cmdban/internal/mentioncache"
)

// mentionCompleteScript is sourced into Neovim to complete @mentions in the
// comment buffer; see the script for how it stays out of the user's config.
//
//go:embed mention_complete.lua
var mentionCompleteScript []byte

const (
	// mentionUsersEnv names the JSON file of people the script completes.
	mentionUsersEnv      = "CMDBAN_MENTION_USERS"
	neovimEditor         = "nvim"
	commentFileName      = "comment.md"
	mentionUsersFileName = "mention-users.json"
	mentionScriptName    = "mention-complete.lua"
	editorTempFilePerms  = 0600
)

type mentionUsersLoadedMsg struct {
	workItemID int
	teamKey    string
	users      []azuredevops.IdentityRef
	err        error
}

func loadMentionCache() (*mentioncache.Store, error) {
	path := mentioncache.DefaultStorePath()
	store, err := mentioncache.Load(path)
	if err != nil {
		return mentioncache.New(path), err
	}
	return store, nil
}

func (m Model) mentionTeamKey() string {
	ado := m.config.ActiveBoard().AzureDevOps
	return mentioncache.TeamKey(ado.Org, ado.Project, ado.Team)
}

// loadMentionUsers opens the comment editor straight away when the team's
// members are cached, and fetches them first otherwise.
func (m Model) loadMentionUsers(workItemID int) (tea.Model, tea.Cmd) {
	teamKey := m.mentionTeamKey()
	if users, ok := m.mentionUsers.Fresh(teamKey, time.Now()); ok {
		return m.launchCommentEditor(workItemID, users)
	}

	m.message = "Loading people to mention..."
	provider := m.adoProvider()
	return m, func() tea.Msg {
		users, err := provider.FetchTeamMembers()
		return mentionUsersLoadedMsg{workItemID: workItemID, teamKey: teamKey, users: users, err: err}
	}
}

// handleMentionUsersLoaded caches the fetched team and opens the editor; a
// failed fetch still opens it, just without @mention completion.
func (m Model) handleMentionUsersLoaded(msg mentionUsersLoadedMsg) (tea.Model, tea.Cmd) {
	m.message = ""
	if msg.err != nil {
		m.logs.Error("Mention completion unavailable: " + msg.err.Error())
		return m.launchCommentEditor(msg.workItemID, nil)
	}
	m.mentionUsers.Put(msg.teamKey, msg.users, time.Now())
	if err := m.mentionUsers.Save(); err != nil {
		m.logs.Error("Error saving mention users: " + err.Error())
	}
	return m.launchCommentEditor(msg.workItemID, msg.users)
}

// commentEditorSession is the temp directory one comment is written in,
// holding the comment and, for Neovim, the completion script and its people.
type commentEditorSession struct {
	dir         string
	commentPath string
	usersPath   string
	scriptPath  string
}

func newCommentEditorSession(workItemID int, users []azuredevops.IdentityRef) (commentEditorSession, error) {
	dir, err := os.MkdirTemp("", fmt.Sprintf("cmdban-comment-%d-*", workItemID))
	if err != nil {
		return commentEditorSession{}, err
	}
	session := commentEditorSession{dir: dir, commentPath: filepath.Join(dir, commentFileName)}
	if err := session.writeFiles(users); err != nil {
		os.RemoveAll(dir)
		return commentEditorSession{}, err
	}
	return session, nil
}

func (s *commentEditorSession) writeFiles(users []azuredevops.IdentityRef) error {
	if err := os.WriteFile(s.commentPath, nil, editorTempFilePerms); err != nil {
		return err
	}
	if len(users) == 0 {
		return nil
	}

	usersJSON, err := json.Marshal(users)
	if err != nil {
		return fmt.Errorf("encoding mention users: %w", err)
	}
	s.usersPath = filepath.Join(s.dir, mentionUsersFileName)
	s.scriptPath = filepath.Join(s.dir, mentionScriptName)
	if err := os.WriteFile(s.usersPath, usersJSON, editorTempFilePerms); err != nil {
		return err
	}
	return os.WriteFile(s.scriptPath, mentionCompleteScript, editorTempFilePerms)
}

// command opens the comment in editor. Neovim also sources the completion
// script (-S runs it once the comment buffer is loaded); other editors, and
// sessions without people to mention, get the plain comment file.
func (s commentEditorSession) command(editor string) *exec.Cmd {
	if s.scriptPath == "" || filepath.Base(editor) != neovimEditor {
		return exec.Command(editor, s.commentPath)
	}
	cmd := exec.Command(editor, "-S", s.scriptPath, s.commentPath)
	cmd.Env = append(os.Environ(), mentionUsersEnv+"="+s.usersPath)
	return cmd
}
