package config

import (
	"os"

	"github.com/jaforsgren/cmdban/internal/appdir"
	"github.com/jaforsgren/cmdban/internal/session"
)

// Session is cmdban's session.json: the view it quit in, the selected card per board (keyed by
// board name) and whether the top bar is hidden. It lives beside config.yaml rather than in it,
// so a config kept in a dotfiles repo is not rewritten by every move of the cursor.
type Session struct {
	session.Common
}

func SessionPath() string {
	return appdir.Path(session.FileName)
}

// LoadSession reads session.json; without one there is no session yet.
func LoadSession() (Session, error) {
	return session.Load[Session](SessionPath())
}

// SaveSession writes session.json owner-only, creating the config directory on first use.
func SaveSession(saved Session) error {
	if err := os.MkdirAll(appdir.Dir(), appdir.DirPerms); err != nil {
		return err
	}
	return session.Save(SessionPath(), saved)
}

// moveTopBarToSession records a top bar setting found in config.yaml in session.json, before
// config.yaml is saved without it.
func moveTopBarToSession(hidden bool) error {
	saved, err := LoadSession()
	if err != nil {
		return err
	}
	saved.TopBarHidden = saved.TopBarHidden || hidden
	return SaveSession(saved)
}
