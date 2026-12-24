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

	"github.com/jaforsgren/cmdban/internal/adoclient"
	"github.com/jaforsgren/cmdban/internal/azuredevops"
	"github.com/jaforsgren/cmdban/internal/mentioncache"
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

// mentionUsersLoadedMsg carries the organization's users, or, when orgErr
// says they couldn't be listed, the people around the work item instead.
type mentionUsersLoadedMsg struct {
	workItemID int
	org        string
	users      []adoclient.IdentityRef
	orgErr     error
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

// loadMentionUsers opens the comment editor straight away when the
// organization's users are cached, and fetches them first otherwise.
func (m Model) loadMentionUsers(workItemID int) (tea.Model, tea.Cmd) {
	org := m.adoOrg()
	if users, ok := m.mentionUsers.Fresh(org, time.Now()); ok {
		return m.launchCommentEditor(workItemID, users)
	}

	provider := m.adoProvider()
	statusCmd := m.setStatus("Loading people to mention...")
	return m, tea.Batch(statusCmd, func() tea.Msg {
		return fetchMentionUsers(provider, workItemID, org)
	})
}

// fetchMentionUsers lists the organization's users, falling back to the
// team's direct members and the work item's editors and commenters when the
// PAT can't list them.
func fetchMentionUsers(provider *azuredevops.Provider, workItemID int, org string) mentionUsersLoadedMsg {
	msg := mentionUsersLoadedMsg{workItemID: workItemID, org: org}
	if msg.users, msg.orgErr = provider.FetchOrgUsers(); msg.orgErr == nil {
		return msg
	}
	msg.users, msg.err = provider.FetchWorkItemPeople(workItemID)
	return msg
}

// handleMentionUsersLoaded opens the editor with whoever could be fetched,
// or without @mention completion when nobody could. Only the organization's
// users are cached: the fallback depends on the work item.
func (m Model) handleMentionUsersLoaded(msg mentionUsersLoadedMsg) (tea.Model, tea.Cmd) {
	m.message = ""
	if msg.orgErr != nil {
		m.logs.LogError("Mentioning only the team and the work item's people", msg.org, msg.orgErr)
	}
	if msg.err != nil {
		m.logs.LogError("Mention completion unavailable", msg.org, msg.err)
		return m.launchCommentEditor(msg.workItemID, nil)
	}
	if msg.orgErr == nil {
		m.mentionUsers.Put(msg.org, msg.users, time.Now())
		if err := m.mentionUsers.Save(); err != nil {
			m.logs.LogError("Error saving mention users", "", err)
		}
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

func newCommentEditorSession(workItemID int, users []adoclient.IdentityRef) (commentEditorSession, error) {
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

func (s *commentEditorSession) writeFiles(users []adoclient.IdentityRef) error {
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
