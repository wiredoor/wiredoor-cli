package wiredoor

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/wiredoor/wiredoor-cli/utils"
	"golang.org/x/sys/windows/svc"
	"gopkg.in/ini.v1"
)

func saveServerSettings(cfg *ini.File, command, server, value string) error {
	err := cfg.SaveTo(configFile)
	if !os.IsPermission(err) {
		return err
	}
	if service, detectErr := svc.IsWindowsService(); service || detectErr != nil {
		return err
	}

	// ProgramData is normally read-only for the CLI. Delegate only the requested change.
	task := map[string]interface{}{"command": command, "url": server}
	if command == "trust" {
		task["fingerprint"] = value
	} else {
		task["token"] = value
	}
	data, err := utils.ExecuteLocalSystemServiceTask(task)
	if err != nil {
		return err
	}
	var result struct {
		Response string `json:"response"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return err
	}
	if result.Response == "ok" || strings.HasPrefix(result.Response, "Configuration saved to ") {
		return nil
	}
	return fmt.Errorf("Wiredoor service: %s", result.Response)
}
