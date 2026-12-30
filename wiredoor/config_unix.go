//go:build !windows

package wiredoor

import "gopkg.in/ini.v1"

func saveServerSettings(cfg *ini.File, _, _, _ string) error {
	return cfg.SaveTo(configFile)
}
