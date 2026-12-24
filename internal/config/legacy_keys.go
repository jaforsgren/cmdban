package config

import "gopkg.in/yaml.v3"

// legacyKeys are settings older versions saved under other names. Load reads them once, moves
// them to the current keys and saves, which drops the old names from the file.
type legacyKeys struct {
	LiveReloadSeconds *int  `yaml:"live_reload_seconds"`
	HideTopBar        *bool `yaml:"hide_topbar"`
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
	if legacy.HideTopBar != nil {
		c.TopBarHidden = c.TopBarHidden || *legacy.HideTopBar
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
