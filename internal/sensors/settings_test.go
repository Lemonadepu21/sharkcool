package sensors

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"sharkcool-linux/brb02"
)

func withTempSettings(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "sharkcool")
	previous := settingsPath
	settingsPath = func() (string, error) { return filepath.Join(dir, settingsFile), nil }
	t.Cleanup(func() { settingsPath = previous })
	return dir
}

func TestSystemInfoSettingRoundTrip(t *testing.T) {
	dir := withTempSettings(t)
	if LoadSystemInfoEnabled() {
		t.Fatal("missing settings file reported enabled")
	}
	if err := SaveSystemInfoEnabled(true); err != nil {
		t.Fatal(err)
	}
	if !LoadSystemInfoEnabled() {
		t.Fatal("saved true was not restored")
	}
	path := filepath.Join(dir, settingsFile)
	info, err := os.Stat(path)
	// Windows stores the file in the user's AppData directory and uses
	// inherited ACLs; Go does not expose those as POSIX permission bits.
	if err != nil || !info.Mode().IsRegular() || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Fatalf("settings file mode: %v %v", info, err)
	}
	if err = SaveSystemInfoEnabled(false); err != nil {
		t.Fatal(err)
	}
	if LoadSystemInfoEnabled() {
		t.Fatal("saved false was not restored")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("leftover temporary files: %v %v", entries, err)
	}
}

func TestSystemInfoSettingIgnoresBrokenFile(t *testing.T) {
	dir := withTempSettings(t)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, settingsFile)
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if LoadSystemInfoEnabled() {
		t.Fatal("malformed settings file reported enabled")
	}
	if err := SaveSystemInfoEnabled(true); err != nil {
		t.Fatal(err)
	}
	if !LoadSystemInfoEnabled() {
		t.Fatal("save did not replace the broken file")
	}
}

// TestRestoredSwitchAfterRestart mirrors the GUI start-up sequence: the saved
// preference is applied to a fresh Publisher, and turning it off sticks.
func TestRestoredSwitchAfterRestart(t *testing.T) {
	withTempSettings(t)
	newPublisher := func() *Publisher {
		p := &Publisher{wake: make(chan struct{}, 1)}
		p.read = func(context.Context) brb02.SystemInfo { return brb02.SystemInfo{} }
		p.send = func(context.Context, brb02.SystemInfo) (brb02.Delivery, error) {
			return brb02.Delivery{Sent: true}, nil
		}
		p.PersistSettings(SaveSystemInfoEnabled)
		if LoadSystemInfoEnabled() {
			p.SetEnabled(true)
		}
		return p
	}
	if newPublisher().Snapshot().Enabled {
		t.Fatal("first start enabled without a saved preference")
	}
	newPublisher().SetEnabled(true)
	if !newPublisher().Snapshot().Enabled {
		t.Fatal("restart did not restore the saved switch")
	}
	newPublisher().SetEnabled(false)
	if newPublisher().Snapshot().Enabled {
		t.Fatal("restart restored a switch the user turned off")
	}
}
