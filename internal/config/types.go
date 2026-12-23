package config

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

type BoardType string

const (
	BoardTypeLocal       BoardType = "local"
	BoardTypeAzureDevOps BoardType = "azuredevops"
)

type AzureDevOpsConfig struct {
	Org          string `yaml:"org"`
	Project      string `yaml:"project"`
	Team         string `yaml:"team"`
	Iteration    string `yaml:"iteration,omitempty"`
	BacklogLevel string `yaml:"backlog_level,omitempty"`
	AssignedToMe bool   `yaml:"assigned_to_me,omitempty"`
	// IncludeUnassigned adds the team's unassigned work items to an
	// assigned-to-me board.
	IncludeUnassigned   bool              `yaml:"include_unassigned,omitempty"`
	PAT                 string            `yaml:"pat"`
	ColumnMap           map[string]string `yaml:"column_map,omitempty"`
	DefaultWorkItemType string            `yaml:"default_work_item_type,omitempty"`
	// BoardLevel names the team Kanban board (e.g. "Stories") whose columns
	// the lanes mirror. It is independent of BacklogLevel, which scopes the
	// fetched work items.
	BoardLevel       string               `yaml:"board_level,omitempty"`
	BoardColumnField string               `yaml:"board_column_field,omitempty"`
	BoardColumns     []BoardColumnMapping `yaml:"board_columns,omitempty"`
	LaneMode         LaneMode             `yaml:"lane_mode,omitempty"`
}

// LaneMode picks what a board-column ADO board's lanes represent. The zero
// value means Kanban columns.
type LaneMode string

const (
	LaneModeColumns LaneMode = "columns"
	LaneModeStates  LaneMode = "states"
)

// BoardColumnMapping ties a cmdban lane to an ADO Kanban board column and the
// work item state each type must be in to sit in that column.
type BoardColumnMapping struct {
	Lane   string            `yaml:"lane"`
	Column string            `yaml:"column"`
	States map[string]string `yaml:"states"`
}

// UsesBoardColumns reports whether lanes map to Kanban board columns rather
// than raw work item states (the legacy ColumnMap behaviour).
func (c *AzureDevOpsConfig) UsesBoardColumns() bool {
	return c.BoardColumnField != "" && len(c.BoardColumns) > 0
}

// ShowsStateLanes reports whether a board-column board is currently toggled
// to one lane per work item state instead of one per Kanban column.
func (c *AzureDevOpsConfig) ShowsStateLanes() bool {
	return c.UsesBoardColumns() && c.LaneMode == LaneModeStates
}

// ToggleLaneMode flips between Kanban column lanes and state lanes.
func (c *AzureDevOpsConfig) ToggleLaneMode() {
	if c.ShowsStateLanes() {
		c.LaneMode = LaneModeColumns
		return
	}
	c.LaneMode = LaneModeStates
}

// StateLanes returns one lane per distinct work item state, in board column
// order, so lanes read left to right the way the Kanban board does.
func (c *AzureDevOpsConfig) StateLanes() []StateLane {
	var lanes []StateLane
	seen := map[string]bool{}
	for _, bc := range c.BoardColumns {
		for _, workItemType := range slices.Sorted(maps.Keys(bc.States)) {
			state := bc.States[workItemType]
			lane := LaneSlug(state)
			if seen[lane] {
				continue
			}
			seen[lane] = true
			lanes = append(lanes, StateLane{Lane: lane, State: state})
		}
	}
	return lanes
}

// StateLane ties a lane to the work item state it shows when a board is in
// state lane mode.
type StateLane struct {
	Lane  string
	State string
}

// LaneSlug turns an ADO column or state name into a lane name.
func LaneSlug(s string) string {
	var b strings.Builder
	lastWasDash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			lastWasDash = false
		} else if b.Len() > 0 && !lastWasDash {
			b.WriteRune('-')
			lastWasDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

type Column struct {
	Name   string `yaml:"name"`
	Hidden bool   `yaml:"hidden"`
}

type Board struct {
	Name        string             `yaml:"name"`
	Directory   string             `yaml:"directory,omitempty"`
	Type        BoardType          `yaml:"type,omitempty"`
	AzureDevOps *AzureDevOpsConfig `yaml:"azuredevops,omitempty"`
	Columns     []Column           `yaml:"columns"`
	// Disabled keeps the board in the config but out of ctrl+n cycling, the
	// move-to-board targets and switching; the board switcher re-enables it.
	Disabled bool `yaml:"disabled,omitempty"`
}

// LaneColumns returns the board's lanes. A board-column ADO board toggled to
// state lanes derives them from its state mappings; a state lane is hidden
// only when every Kanban column showing that state is hidden.
func (b *Board) LaneColumns() []Column {
	if b.AzureDevOps == nil || !b.AzureDevOps.ShowsStateLanes() {
		return b.Columns
	}
	hiddenByLane := make(map[string]bool, len(b.Columns))
	for _, col := range b.Columns {
		hiddenByLane[col.Name] = col.Hidden
	}
	allHidden := map[string]bool{}
	for _, bc := range b.AzureDevOps.BoardColumns {
		for _, state := range bc.States {
			lane := LaneSlug(state)
			hidden, seen := allHidden[lane]
			allHidden[lane] = hiddenByLane[bc.Lane] && (hidden || !seen)
		}
	}
	stateLanes := b.AzureDevOps.StateLanes()
	columns := make([]Column, len(stateLanes))
	for i, sl := range stateLanes {
		columns[i] = Column{Name: sl.Lane, Hidden: allHidden[sl.Lane]}
	}
	return columns
}

// Wiki is an Azure DevOps wiki page shown in wiki mode together with the
// pages beneath it. Wikis are kept apart from boards: they never show up in
// the board switcher. A PageID of 0 means the wiki's root.
type Wiki struct {
	Name    string `yaml:"name"`
	Org     string `yaml:"org"`
	Project string `yaml:"project"`
	Wiki    string `yaml:"wiki"`
	PageID  int    `yaml:"page_id,omitempty"`
	PAT     string `yaml:"pat"`
	// Favorites are the paths of the wiki's pages marked as favorites.
	Favorites []string `yaml:"favorites,omitempty"`
}

func (w Wiki) IsFavorite(path string) bool {
	return slices.Contains(w.Favorites, path)
}

// SamePage reports whether both entries point at the same wiki page.
func (w Wiki) SamePage(other Wiki) bool {
	return strings.EqualFold(w.Org, other.Org) &&
		strings.EqualFold(w.Project, other.Project) &&
		strings.EqualFold(w.Wiki, other.Wiki) &&
		w.PageID == other.PageID
}

// CardColor is a preset that colours a markdown card's ◆ marker. Cards
// store the name, so changing the colour here recolours every card using it.
type CardColor struct {
	Name  string `yaml:"name"`
	Color string `yaml:"color"`
}

type Config struct {
	CurrentBoard string   `yaml:"current_board"`
	Boards       []Board  `yaml:"boards"`
	Wikis        []Wiki   `yaml:"wikis,omitempty"`
	IgnoreFiles  []string `yaml:"ignore_files,omitempty"`
	RecentBoards []string `yaml:"recent_boards,omitempty"`
	// CardColors are picked by position with the card colour chord, so only
	// the first MaxCardColors are reachable.
	CardColors []CardColor `yaml:"card_colors,omitempty"`
	// AutoRefreshEnabled keeps auto-refresh (R) on across restarts.
	AutoRefreshEnabled bool `yaml:"auto_refresh_enabled,omitempty"`
	// AutoRefreshSeconds is how often auto-refresh re-syncs; 0 means the
	// default.
	AutoRefreshSeconds int  `yaml:"auto_refresh_seconds,omitempty"`
	TopBarHidden       bool `yaml:"top_bar_hidden,omitempty"`
	configPath         string
}

const DefaultAutoRefreshInterval = 30 * time.Second

func (c *Config) AutoRefreshInterval() time.Duration {
	if c.AutoRefreshSeconds <= 0 {
		return DefaultAutoRefreshInterval
	}
	return time.Duration(c.AutoRefreshSeconds) * time.Second
}

const MaxRecentBoards = 4

// MaxCardColors is how many presets the card colour chord's digit keys
// reach.
const MaxCardColors = 6

// SelectableCardColors returns the presets the card colour chord can pick,
// in key order.
func (c *Config) SelectableCardColors() []CardColor {
	return c.CardColors[:min(len(c.CardColors), MaxCardColors)]
}

// CardColorByName finds the preset a card refers to; a card can name one
// that has since been removed from the config.
func (c *Config) CardColorByName(name string) (CardColor, bool) {
	for _, cardColor := range c.CardColors {
		if cardColor.Name == name {
			return cardColor, true
		}
	}
	return CardColor{}, false
}

// TouchRecentBoard moves name to the front of the most-recently-used list.
func (c *Config) TouchRecentBoard(name string) {
	recent := []string{name}
	for _, existing := range c.RecentBoards {
		if existing != name {
			recent = append(recent, existing)
		}
	}
	c.RecentBoards = recent[:min(len(recent), MaxRecentBoards)]
}

// RecentBoardNames returns the recently used enabled boards that still exist,
// most recent first, including the current board unless it is disabled.
func (c *Config) RecentBoardNames() []string {
	var names []string
	if current := c.ActiveBoard(); current != nil && !current.Disabled && !slices.Contains(c.RecentBoards, current.Name) {
		names = append(names, current.Name)
	}
	for _, name := range c.RecentBoards {
		if board := c.BoardByName(name); board != nil && !board.Disabled {
			names = append(names, name)
		}
	}
	return names[:min(len(names), MaxRecentBoards)]
}

// NextRecentBoard returns the board after the current one in the recent
// list, wrapping around, or "" when there is nothing to cycle to. From a
// disabled current board, which the list leaves out, it returns the most
// recent enabled one.
func (c *Config) NextRecentBoard() string {
	names := c.RecentBoardNames()
	current := slices.Index(names, c.ActiveBoard().Name)
	others := len(names)
	if current >= 0 {
		others--
	}
	if others == 0 {
		return ""
	}
	return names[(current+1)%len(names)]
}

func (c *Config) BoardByName(name string) *Board {
	for i := range c.Boards {
		if c.Boards[i].Name == name {
			return &c.Boards[i]
		}
	}
	return nil
}

func (c *Config) ActiveBoard() *Board {
	if board := c.BoardByName(c.CurrentBoard); board != nil {
		return board
	}
	if len(c.Boards) > 0 {
		return &c.Boards[0]
	}
	return nil
}

func (c *Config) TaskDirectory() string {
	if board := c.ActiveBoard(); board != nil {
		return board.Directory
	}
	return DefaultTaskDir
}

func (c *Config) VisibleColumns() []string {
	board := c.ActiveBoard()
	if board == nil {
		return DefaultColumns
	}

	var visible []string
	for _, col := range board.LaneColumns() {
		if !col.Hidden {
			visible = append(visible, col.Name)
		}
	}
	return visible
}

func (c *Config) AllColumns() []string {
	board := c.ActiveBoard()
	if board == nil {
		return DefaultColumns
	}

	laneColumns := board.LaneColumns()
	columns := make([]string, len(laneColumns))
	for i, col := range laneColumns {
		columns[i] = col.Name
	}
	return columns
}

func (c *Config) IsColumnHidden(column string) bool {
	board := c.ActiveBoard()
	if board == nil {
		return false
	}

	for _, col := range board.LaneColumns() {
		if col.Name == column {
			return col.Hidden
		}
	}
	return false
}

var (
	ErrBoardNotFound = errors.New("board not found")
	ErrBoardExists   = errors.New("a board with that name already exists")
	ErrWikiNotFound  = errors.New("wiki not found")
	ErrWikiExists    = errors.New("that wiki page is already added")
)

// AddWiki appends wiki, refusing a page that is already in the list.
func (c *Config) AddWiki(wiki Wiki) error {
	for _, existing := range c.Wikis {
		if existing.SamePage(wiki) {
			return fmt.Errorf("%w: %q", ErrWikiExists, existing.Name)
		}
	}
	c.Wikis = append(c.Wikis, wiki)
	return nil
}

// RemoveWikiAt drops the wiki at index; it goes by position since wiki
// names aren't required to be unique.
func (c *Config) RemoveWikiAt(index int) error {
	if index < 0 || index >= len(c.Wikis) {
		return fmt.Errorf("%w: index %d", ErrWikiNotFound, index)
	}
	c.Wikis = slices.Delete(c.Wikis, index, index+1)
	return nil
}

// ToggleWikiFavoriteAt marks or unmarks the page at path of the wiki at
// index as a favorite, reporting whether it is a favorite now.
func (c *Config) ToggleWikiFavoriteAt(index int, path string) (bool, error) {
	if index < 0 || index >= len(c.Wikis) {
		return false, fmt.Errorf("%w: index %d", ErrWikiNotFound, index)
	}
	wiki := &c.Wikis[index]
	if wiki.IsFavorite(path) {
		wiki.Favorites = slices.DeleteFunc(wiki.Favorites, func(favorite string) bool { return favorite == path })
		return false, nil
	}
	wiki.Favorites = append(wiki.Favorites, path)
	return true, nil
}

// PATForOrg names the PAT to use for org: the one an ADO board in that org
// already uses, else the first stored one. It returns "" when neither exists.
func (c *Config) PATForOrg(org string, storedPATs []string) string {
	for _, board := range c.Boards {
		if board.AzureDevOps != nil && strings.EqualFold(board.AzureDevOps.Org, org) && board.AzureDevOps.PAT != "" {
			return board.AzureDevOps.PAT
		}
	}
	for _, wiki := range c.Wikis {
		if strings.EqualFold(wiki.Org, org) && wiki.PAT != "" {
			return wiki.PAT
		}
	}
	if len(storedPATs) > 0 {
		return storedPATs[0]
	}
	return ""
}

// NoBoardIndex excludes no board when checking whether a name is taken.
const NoBoardIndex = -1

func (c *Config) AddBoard(name, directory string) error {
	columns := make([]Column, len(DefaultColumns))
	for i, col := range DefaultColumns {
		columns[i] = Column{Name: col}
	}
	return c.AppendBoard(Board{
		Name:      name,
		Directory: directory,
		Columns:   columns,
	})
}

// AppendBoard adds board, refusing a name another board already uses since
// boards are switched to by name.
func (c *Config) AppendBoard(board Board) error {
	if c.BoardNameTaken(board.Name, NoBoardIndex) {
		return fmt.Errorf("%w: %q", ErrBoardExists, board.Name)
	}
	c.Boards = append(c.Boards, board)
	return nil
}

// BoardNameTaken reports whether a board other than the one at exceptIndex
// is called name.
func (c *Config) BoardNameTaken(name string, exceptIndex int) bool {
	for i, b := range c.Boards {
		if i != exceptIndex && b.Name == name {
			return true
		}
	}
	return false
}

// ReplaceBoardAt swaps the board at index for board. It goes by position
// rather than name so a board can be edited even when another board shares
// its name. A rename carries over to the current board and recent list once
// no board is left with the old name.
func (c *Config) ReplaceBoardAt(index int, board Board) error {
	if index < 0 || index >= len(c.Boards) {
		return fmt.Errorf("%w: index %d", ErrBoardNotFound, index)
	}
	if c.BoardNameTaken(board.Name, index) {
		return fmt.Errorf("%w: %q", ErrBoardExists, board.Name)
	}
	oldName := c.Boards[index].Name
	c.Boards[index] = board
	if oldName == board.Name || c.BoardByName(oldName) != nil {
		return nil
	}
	if c.CurrentBoard == oldName {
		c.CurrentBoard = board.Name
	}
	for i, name := range c.RecentBoards {
		if name == oldName {
			c.RecentBoards[i] = board.Name
		}
	}
	return nil
}

// ToggleBoardDisabledAt disables or re-enables the board at index, reporting
// whether it is disabled now.
func (c *Config) ToggleBoardDisabledAt(index int) (bool, error) {
	if index < 0 || index >= len(c.Boards) {
		return false, fmt.Errorf("%w: index %d", ErrBoardNotFound, index)
	}
	board := &c.Boards[index]
	board.Disabled = !board.Disabled
	return board.Disabled, nil
}

func (c *Config) ConfigPath() string {
	return c.configPath
}

func (c *Config) HiddenColumns() []string {
	board := c.ActiveBoard()
	if board == nil {
		return nil
	}

	var hidden []string
	for _, col := range board.LaneColumns() {
		if col.Hidden {
			hidden = append(hidden, col.Name)
		}
	}
	return hidden
}
