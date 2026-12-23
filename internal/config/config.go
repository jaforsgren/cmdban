package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/jaforsgren/cmdban/internal/appdir"
)

const (
	LegacyConfigFileName = ".kanban-config.md"
	DefaultTaskDir       = "tasks"
	configFilePerms      = 0o644
)

var DefaultColumns = []string{"today", "tomorrow", "backlog", "done"}

// DefaultIgnoreFiles lists markdown files that live alongside task files but
// aren't tasks themselves, so they're excluded from every board by default.
var DefaultIgnoreFiles = []string{"CLAUDE.md"}

// DefaultCardColors are saturated enough to tell apart at a glance in the
// one-character marker.
var DefaultCardColors = []CardColor{
	{Name: "blue", Color: "#6c9bd2"},
	{Name: "red", Color: "#c96a6a"},
	{Name: "yellow", Color: "#ecd250"},
	{Name: "green", Color: "#6fdc6a"},
	{Name: "purple", Color: "#b98cff"},
	{Name: "orange", Color: "#d09a6a"},
}

func DefaultConfigPath() string {
	return appdir.Path(appdir.ConfigFile)
}

func legacyConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return LegacyConfigFileName
	}
	return filepath.Join(home, LegacyConfigFileName)
}

func defaultConfig() *Config {
	columns := make([]Column, len(DefaultColumns))
	for i, name := range DefaultColumns {
		columns[i] = Column{Name: name, Hidden: false}
	}

	return &Config{
		CurrentBoard: "default",
		Boards: []Board{
			{
				Name:      "default",
				Directory: DefaultTaskDir,
				Columns:   columns,
			},
		},
		IgnoreFiles: DefaultIgnoreFiles,
		CardColors:  DefaultCardColors,
		configPath:  DefaultConfigPath(),
	}
}

func Load() (*Config, error) {
	configPath := DefaultConfigPath()

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if migrated, migrateErr := migrateFromLegacy(); migrateErr == nil && migrated != nil {
			return migrated, nil
		}

		cfg := defaultConfig()
		if saveErr := cfg.Save(); saveErr != nil {
			return nil, saveErr
		}
		return cfg, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	cfg := &Config{configPath: configPath}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	if cfg.CurrentBoard == "" && len(cfg.Boards) > 0 {
		cfg.CurrentBoard = cfg.Boards[0].Name
	}

	if cfg.IgnoreFiles == nil {
		cfg.IgnoreFiles = DefaultIgnoreFiles
	}

	if cfg.CardColors == nil {
		cfg.CardColors = DefaultCardColors
	}

	migrated, err := cfg.migrateLegacyKeys(data)
	if err != nil {
		return nil, err
	}
	if migrated {
		if err := cfg.Save(); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}

func migrateFromLegacy() (*Config, error) {
	legacyPath := legacyConfigPath()
	file, err := os.Open(legacyPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	taskDir := DefaultTaskDir
	var hiddenColumns []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "task_directory:") {
			taskDir = strings.TrimSpace(strings.TrimPrefix(line, "task_directory:"))
		}
		if strings.HasPrefix(line, "hidden_columns:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "hidden_columns:"))
			if value != "" {
				cols := strings.Split(value, ",")
				for _, col := range cols {
					col = strings.TrimSpace(col)
					if col != "" {
						hiddenColumns = append(hiddenColumns, col)
					}
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	columns := make([]Column, len(DefaultColumns))
	for i, name := range DefaultColumns {
		hidden := false
		for _, h := range hiddenColumns {
			if strings.EqualFold(h, name) {
				hidden = true
				break
			}
		}
		columns[i] = Column{Name: name, Hidden: hidden}
	}

	cfg := &Config{
		CurrentBoard: "default",
		Boards: []Board{
			{
				Name:      "default",
				Directory: taskDir,
				Columns:   columns,
			},
		},
		IgnoreFiles: DefaultIgnoreFiles,
		CardColors:  DefaultCardColors,
		configPath:  DefaultConfigPath(),
	}

	if err := cfg.Save(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Save() error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	return appdir.WriteFile(c.configPath, data, configFilePerms)
}

func (c *Config) EnsureTaskDirectory() error {
	if board := c.ActiveBoard(); board != nil && board.Type == BoardTypeAzureDevOps {
		return nil
	}
	return os.MkdirAll(c.TaskDirectory(), 0755)
}

func (c *Config) IsADOBoard() bool {
	board := c.ActiveBoard()
	return board != nil && board.Type == BoardTypeAzureDevOps && board.AzureDevOps != nil
}
