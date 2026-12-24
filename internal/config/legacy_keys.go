package config

import "gopkg.in/yaml.v3"

// legacyKeys are settings older versions saved under other names or in config.yaml at all. Load
// reads them once, moves them to the current keys (the top bar to session.json) and saves, which
// drops them from the file.
type legacyKeys struct {
	LiveReloadSeconds *int  `yaml:"live_reload_seconds"`
	HideTopBar        *bool `yaml:"hide_topbar"`
	TopBarHidden      *bool `yaml:"top_bar_hidden"`
	// CardColors took the name every app uses for its colour presets.
	CardColors []CardColor `yaml:"card_colors"`
}

// migrateLegacyKeys applies the legacy keys found in data to c, reporting whether any were.
func (c *Config) migrateLegacyKeys(data []byte) (bool, error) {
	var legacy legacyKeys
	if err := yaml.Unmarshal(data, &legacy); err != nil {
		return false, err
	}
	migrated := false
	if legacy.LiveReloadSeconds != nil {
		if c.AutoRefreshSeconds == 0 {
			c.AutoRefreshSeconds = *legacy.LiveReloadSeconds
		}
		migrated = true
	}
	if legacy.HideTopBar != nil || legacy.TopBarHidden != nil {
		hidden := legacy.HideTopBar != nil && *legacy.HideTopBar || legacy.TopBarHidden != nil && *legacy.TopBarHidden
		if err := moveTopBarToSession(hidden); err != nil {
			return false, err
		}
		migrated = true
	}
	if legacy.CardColors != nil {
		if c.CardColors == nil {
			c.CardColors = legacy.CardColors
		}
		migrated = true
	}
	return migrated, nil
}
