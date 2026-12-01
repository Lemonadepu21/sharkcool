package sensors

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

// settingsFile lives next to the screensaver backups so both share one
// per-user config directory owned by SharkCool.
const settingsFile = "settings.json"

// settingsPath is a variable so tests can point at a temp directory.
var settingsPath = defaultSettingsPath

func defaultSettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sharkcool", settingsFile), nil
}

// storedSettings is the on-disk preference file. Unknown fields are ignored on
// read so a newer version can add keys without breaking older builds.
type storedSettings struct {
	SystemInfoEnabled bool `json:"systemInfoEnabled"`
}

// LoadSystemInfoEnabled reports whether the user left temperature/system-info
// syncing on. A missing, unreadable or malformed file means "off".
func LoadSystemInfoEnabled() bool {
	path, err := settingsPath()
	if err != nil {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	var settings storedSettings
	if err := json.NewDecoder(io.LimitReader(file, 64<<10)).Decode(&settings); err != nil {
		return false
	}
	return settings.SystemInfoEnabled
}

// SaveSystemInfoEnabled persists the switch so the next start resumes it.
func SaveSystemInfoEnabled(enabled bool) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(storedSettings{SystemInfoEnabled: enabled})
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "settings-*.json")
	if err != nil {
		return err
	}
	name := file.Name()
	complete := false
	defer func() {
		file.Close()
		if !complete {
			os.Remove(name)
		}
	}()
	if _, err = file.Write(data); err != nil {
		return err
	}
	if err = file.Sync(); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	complete = true
	return nil
}
