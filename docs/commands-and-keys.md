# Commands and keys

Press `?` inside cmdban (or run `cmdban --help`) for the same list, grouped by view. The board, focus mode and the task view take their keys from one registry (`internal/ui/commands.go`), which also fills the top bar's SHORTCUTS and the help line under the status line.

## Shared keys

These mean the same in cmdban, postOffice and LGTMFaster:

| Key | Action |
|---|---|
| `ctrl+c` | Quit, from anywhere (even while typing) |
| `q` | Back; quits only on the board |
| `?` / `:help` | Help |
| `:` | Command mode; `tab` completes a command name |
| `r` / `R` | Refresh / toggle auto-refresh |
| `T` | Toggle the top bar (remembered as `top_bar_hidden`) |
| `tab` | Side pane: focus mode on the board, the PR and comments pane in the task view |
| `/` | Filter the board by title and tag |
| `y` | Copy the card link (status "Copied …") |
| `gg` / `G` | Top / bottom |
| `ctrl+u` / `ctrl+d` | Half page up / down |
| `:q`, `:help`, `:logs`, `:config` | Quit, help, log viewer, edit the config in `$EDITOR` (reloaded on exit) |

`/` filters rather than searches (it hides the cards that don't match), so there is no `n` / `N` jump between matches.

## Opening things

cmdban, postOffice and LGTMFaster use the same keys to open an item outside the TUI:

| Key | Action |
|---|---|
| `ctrl+g` | Edit in `$EDITOR`; the change is saved back |
| `o` | View read-only in `$EDITOR` (markdown, report) |
| `ctrl+o` | Open in the browser |
| `O` | Open what the item lives in: the board in the browser, the file in Finder, the repository folder |

## Status line

The bottom of the screen is always three rows: the command bar (the `:` / `/` / `>` prompt or a `y`/`n` question, otherwise empty), the status line, and a help line with the current view's navigation keys. The status line shows the mode and the board at a glance, followed by the latest message, which clears itself after a few seconds:

```text
 NORMAL │ 37 tasks │ 3 marked │ backend │ synced 12s ago
```

The task count reads `5 of 37` while a filter hides some, the active search shows as `/query`, and visual select adds `N selected`. In wiki mode it shows the wiki count and when the wikis last synced. Typing `/` or `:` opens a one-line prompt in the command bar, such as `/authentication` or `:move done`.

## Board

| Key | Action |
|---|---|
| `h` / `l` | Left / right lane |
| `j` / `k` | Up / down |
| `gg` / `G` | Top / bottom of lane |
| `ctrl+u` / `ctrl+d` | Half page up / down |
| `enter` | View task |
| `tab` | Focus mode |
| `a` | New task |
| `e` / `i` | Edit title |
| `ctrl+g` | Open task in `$EDITOR` |
| `d` | Toggle done |
| `t` | Add tag — lists the board's tags matching what you type (all of them before you type); `↑`/`↓` or `ctrl+n`/`ctrl+p` pick, `tab` completes, `enter` adds |
| `f` | Toggle favorite (markdown boards); saved as the card's `@marked` flag |
| `F` | Favorites only: hide the cards that aren't favorites (`esc` clears) |
| `-` | New separator in the lane (markdown boards): a plain divider line that lands at the bottom like a new task; move it with `ctrl+k`/`ctrl+j`. Give it a title with `e` to label the line, or clear the title to make it plain again. Separators aren't counted as tasks |
| `C` then `1`–`6` / `0` | Colour the card's ◆ with that `colors` preset / clear it (markdown boards); the status line lists the presets after `C` |
| `x` | Delete task (asks `y`/`n`) |
| `x` then `1`–`9` | Toggle that checkbox on the card; the task view shows each checkbox's number |
| `u` / `ctrl+r` | Undo / redo moves, edits, tags, marks, colours, reordering, archiving, creating, and moves to another board. History lasts for the session, per board, and undo refuses to overwrite a card changed since |
| `H` / `L` | Move task left / right |
| `ctrl+k` / `ctrl+j` | Reorder task up / down |
| `/` | Filter by title and tag (`esc` clears) |
| `.` | Minimize the lane |
| `r` | Refresh |
| `R` | Toggle auto-refresh: re-syncs every 30s (`auto_refresh_seconds`); the topbar's Synced line turns red while on |
| `T` | Toggle the topbar (remembered as `top_bar_hidden`) |
| `ctrl+b` | Board switcher (`a` new local, `A` new ADO, `e` edit selected, `r` rename selected, `space` enable/disable selected) |
| `ctrl+n` | Next recent board |
| `ctrl+m` | Move task to another board |
| `y` / `Y` | Copy the card link / title to the clipboard |
| `ctrl+o` | Open the card in the browser (ADO work item, or the first link in a markdown card) |
| `:` | Command mode |
| `?` | Help |
| `q` | Quit |

## Azure DevOps boards

| Key | Action |
|---|---|
| `b` | New Bug, created like `a` (first column, assigned to you) |
| `0` | Default view: User Stories and Bugs |
| `1`–`6` | A single work item type, as numbered in the topbar's FILTERS section |
| `7` / `U` | Toggle unassigned cards from your team's area on an assigned-to-me board (saved as `include_unassigned`) |
| `8` | Cards with unread comments |
| `9` | All types |
| `v` | Toggle lanes between Kanban board columns and work item states |
| `c` | Comments view; `a` there writes a comment in `$EDITOR` |
| `o` | Open the work item read-only in `$EDITOR` as markdown, comments included |
| `ctrl+o` | Open the work item in the browser |
| `:prlinks` | Copy the linked PRs to the clipboard: the card title, then one `repository: link` line per PR |
| `O` | Open the board in the browser |
| `ctrl+s` | Save the card's checkbox changes to Azure DevOps |
| `x` then `u` | Discard the card's unsaved checkbox changes |

Cards show a type glyph: ◆ story, ● bug, ▪ task, ★ feature, ♛ epic.

Checkbox toggles on a work item stay local until saved, shown by a `*` after the card's count such as `2/4*`. They are kept in `~/.cmdban/checkbox-drafts.yaml`, so they survive refreshes and restarts.

In Neovim, typing `@` in a comment lists everyone in the board's Azure DevOps organization, narrowing as you type on account name or display name; `tab` / `shift+tab` move through the list and `enter` inserts `@<jane@contoso.com>`. cmdban turns each one into an Azure DevOps mention when posting, so the person is notified, and shows mentions by name when reading comments. Other editors can type `@<account name>` by hand. The list is fetched once a day and cached in `~/.cmdban/mention-users.yaml`. Fetching it needs the PAT scope **Member Entitlement Management (Read)**; without it the list falls back to the board team's direct members and everyone who edited or commented on the work item (fetched each time, not cached), and the log says why. If neither can be fetched the editor opens without completion.

Cards with comments added since you last opened them show 💬 before the title. Opening the comments view or pane marks them read; the read state lives in `~/.cmdban/comment-reads.yaml`, and a work item's existing comments count as read the first time it syncs.

## Visual select

Press `V` on the board to select a range. Favorite (`@marked`) cards are included too, across lanes. Each action below is one `u` undo step.

| Key | Action |
|---|---|
| `j` / `k` | Extend the range |
| `m` | Move to a lane, typed by name |
| `t` | Add a tag |
| `p` | Set priority (local boards) |
| `a` / `d` | Archive, after `y`/`n` (local boards) |
| `esc` / `V` | Exit |

On Azure DevOps boards, moves and tags ask for `y`/`n` before writing.

## Task view

| Key | Action |
|---|---|
| `j` / `k`, `gg` / `G`, `ctrl+u` / `ctrl+d` | Scroll |
| `tab` | Toggle the side pane: linked PRs (status, approvals, comments, pipeline runs) above the comments |
| `J` / `K` | Scroll the comments pane |
| `l` | Link one of your own PRs (any project in the org) |
| `c` | Comments view |
| `ctrl+g` | Edit in `$EDITOR` |
| `H` / `L`, `e`, `d`, `x`, `y`, `Y` | Move, edit, toggle done, delete, copy link, copy title — as on the board |
| `q` | Back |

## Focus mode

| Key | Action |
|---|---|
| `j` / `k`, `h` / `l` | Select card / lane |
| `enter` | Open card |
| `ctrl+u` / `ctrl+d` | Scroll the card |
| `tab` / `q` | Exit focus |

Most board keys (`a`, `b`, `e`, `t`, `f`, `c`, `o`, `y`, `Y`, `ctrl+g`, `H` / `L`) work here too.

## Board switcher

| Key | Action |
|---|---|
| `j` / `k` | Navigate |
| `enter` | Switch to board |
| `space` | Enable / disable board — `[✔]` enabled, `[ ]` disabled. Disabled boards stay in the config but are skipped by `ctrl+n`, can't be moved to with `ctrl+m`, and can't be switched to until re-enabled |
| `a` | New local board |
| `A` | New Azure DevOps board (guided setup) |
| `q` / `esc` | Close |

## Wiki mode

`:wiki` (or `:w`) switches to wiki mode, which lists your Azure DevOps wiki pages and nothing else — boards stay out of it. Each wiki is one line; open it to see the pages beneath it as a tree, with lines showing which page sits under which and a count of sub pages beside every parent.

| Key | Action |
|---|---|
| `j` / `k`, `gg` / `G` | Select page |
| `l` / `→` | Expand the page (▸ → ▾); on an expanded page, step into its first sub page |
| `h` / `←` | Collapse the page; on a collapsed page, step out to its parent |
| `z` | Expand or fold the selected page, keeping the selection |
| `Z` | Expand the selected page and everything beneath it; when all of it is already open, fold it all |
| `enter` | Read the page full screen (`j` / `k` scroll, `q` back) |
| `tab` | Toggle a preview of the selected page beside the tree (`ctrl+u` / `ctrl+d` scroll it) |
| `ctrl+g` | Edit the page in `$EDITOR`; on save you're asked before the change is published to Azure DevOps |
| `o` | Open the page read-only in `$EDITOR` |
| `ctrl+o` | Open the page in the browser |
| `space` `space` | Find pages: fuzzy search every page's breadcrumb, like telescope's find files |
| `f` | Mark or unmark the selected page as a favorite (★ in the tree); saved in the config with its wiki |
| `F` | Favorite pages: the find picker limited to your favorites |
| `space` `s` `g` | Grep pages: search every line of every page (reads all pages the first time; ignores case unless you type an upper case letter) |
| `r` | Refresh every wiki |
| `R` | Toggle watch: refresh the wikis and the pages you've opened every 30s (`auto_refresh_seconds`); the Synced line turns red while on |
| `a` | Add a wiki: paste a page URL from the browser |
| `x` | Remove the selected wiki from cmdban (its top line only; nothing changes in Azure DevOps) |
| `q` / `esc` | Back to the board |

`f` and `F` also work while reading a page full screen.

In find, favorites and grep, type to filter; `↑`/`↓`, `ctrl+n`/`ctrl+p` or `ctrl+j`/`ctrl+k` pick a result, `ctrl+u`/`ctrl+d` scroll the preview, `enter` opens the page (a grep hit opens at the matching line, with the page revealed in the tree behind it) and `esc` closes. Page titles containing what you typed rank first.

Edits are guarded by the page's version: if someone changed the page after you opened it, publishing is refused and your edit is left in the temp file named in the message.

## Commands

| Command | Action |
|---|---|
| `:boards` / `:b` | Board switcher |
| `:pats` / `:p` | PAT manager |
| `:config` / `:c` | Open config in `$EDITOR`, reloaded when the editor exits |
| `:settings dir <path>` | Set the board's task directory |
| `:adocolumns [board]` | Sync lanes from an Azure DevOps Kanban board |
| `:wiki` / `:w [url]` | Wiki mode; with a URL, add that wiki page |
| `:move` / `:m` | Move task to another board |
| `:clear` | Archive all tasks in the lane |
| `:prlinks` | Copy the card's linked PRs (Azure DevOps) |
| `:logs` / `:l` | Log viewer |
| `:help` / `:h` | Help |
| `:quit` / `:q` | Quit |
