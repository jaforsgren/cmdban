# Configuration

Configuration is stored in `~/.cmdban/config.yaml` and created on first launch. Use `:config` to edit it in `$EDITOR`; it is reloaded when the editor exits.

```yaml
current_board: personal

boards:
  - name: personal
    directory: /Users/you/tasks/personal
    columns:
      - name: today
      - name: tomorrow
      - name: backlog
      - name: done

  - name: work
    directory: /Users/you/tasks/work
    columns:
      - name: in-progress
      - name: review
      - name: blocked
      - name: done
        hidden: true
    disabled: true   # kept in the config, toggled with space in the board switcher

auto_refresh_enabled: false
auto_refresh_seconds: 30
ignore_files:
  - CLAUDE.md
colors:
  - name: blue
    color: "#6c9bd2"
  - name: red
    color: "#c96a6a"
  - name: yellow
    color: "#ecd250"
  - name: green
    color: "#6fdc6a"
  - name: purple
    color: "#b98cff"
  - name: orange
    color: "#d09a6a"
```

| Option | Description |
|---|---|
| `current_board` | Board shown on launch |
| `boards[].directory` | Where the board's task files live. Use an absolute path: `~` is not expanded, and relative paths resolve from the directory cmdban is started in |
| `boards[].columns` | Lanes, in order; `hidden: true` keeps a column out of view |
| `boards[].disabled` | Keeps the board in the config but out of `ctrl+n`, move targets and switching (`space` in the board switcher toggles it) |
| `boards[].type` / `azuredevops` | Azure DevOps boards — see [Azure DevOps](azure-devops.md) |
| `auto_refresh_enabled` | Start with auto-refresh on; `R` toggles it and saves the choice |
| `auto_refresh_seconds` | Re-sync interval while auto-refresh (`R`) is on |
| `ignore_files` | Markdown files in a board directory that aren't tasks |
| `colors` | Presets for the ◆ on markdown cards, picked with `C` then `1`–`6` in this order (only the first six are reachable). Cards store the name, so changing a colour here recolours its cards |

Older versions used `live_reload_seconds`; it is renamed in the file the first time cmdban loads it.

### Session

Where you were when cmdban quit lives in `session.json` beside `config.yaml` (owner-only), so a config kept in a dotfiles repo is not rewritten by moving around: the view (board or focus mode), the selected card of each board and whether the top bar is hidden (`T`). On start cmdban reopens the view, selects the board's card once it has loaded, then hides the top bar if it was hidden. Older configs kept `top_bar_hidden` (or `hide_topbar`) in `config.yaml`; it is moved to `session.json` the first time cmdban loads it.

Default columns: `today`, `tomorrow`, `backlog`, `done`.

## Wikis

Wikis shown in wiki mode (`:wiki`) live in their own list, apart from the boards. Adding one with `a` in wiki mode (or `:wiki <url>`) fills it in from the page URL and picks the PAT an ADO board in the same organisation already uses.

```yaml
wikis:
  - name: Kravdokumentation
    org: lfantdevelophub
    project: common
    wiki: ProjectManagement
    page_id: 93
    pat: work
```

| Option | Description |
|---|---|
| `name` | Shown on the wiki's line; the page's title when added |
| `org` / `project` / `wiki` | Where the wiki lives |
| `page_id` | The page shown with everything beneath it, as in the page URL (`.../_wiki/wikis/<wiki>/<page_id>/<slug>`); leave it out for the whole wiki |
| `pat` | Name of the PAT (see `:pats`) used to read and edit the wiki |

## Other files

| File | Contents |
|---|---|
| `~/.cmdban/pats.yaml` | Personal access tokens, managed with `:pats` |
| `~/.cmdban/seen.json` | Which Azure DevOps comments you have seen (the same format LGTMFaster keeps its last-opened times in) |
| `~/.cmdban/mention-users.yaml` | Each Azure DevOps organization's users, for `@` mentions in comments (refetched after a day) |
| `~/.cmdban/checkbox-drafts.yaml` | Checkbox toggles on work items not yet saved to Azure DevOps |
| `~/.cmdban/session.json` | The view, selected card per board and top bar state (see [Session](#session)) |

All of them live in one directory, `~/.cmdban/` (or `$CMDBAN_CONFIG_DIR`). On start cmdban moves the files older versions kept in `$HOME` (`~/.cmdban.yaml`, `~/.cmdban-pats.yaml`, `~/.cmdban-comment-reads.yaml`, `~/.cmdban-mention-users.yaml`, `~/.cmdban-checkbox-drafts.yaml`) into it, once, and logs each move (`:logs`). A file is skipped when its new name already exists. Symlinked files (for example into a dotfiles repository) are moved as links, still pointing at the same target, and saving through them updates the target and keeps the link. `~/.cmdban` itself may be a symlink to a directory. A `comment-reads.yaml` from older versions is then moved into `seen.json` and removed (only the link, if it is one), also once and logged.

## Environment

| Variable | Default | Description |
|---|---|---|
| `VISUAL`, `EDITOR` | `nvim`, else `vim` | Editor for tasks, work items, comments and `:config` (`$VISUAL` wins over `$EDITOR`) |
| `CMDBAN_CONFIG_DIR` | `~/.cmdban` | Directory holding the config and state files |
