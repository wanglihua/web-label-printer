package auto_start_service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"printer/core"

	"golang.org/x/sys/windows/registry"
)

const (
	// runKeyPath is the per-user Run key Windows executes at logon.
	runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`

	// valueName is the Run value shown in Task Manager's Startup tab.
	valueName = "Web Label Printer"

	// appExeName is the tray app built by ../..; the setup tool sits next to it.
	appExeName = "printer.exe"
)

// Enable makes the app start at user logon by writing the per-user Run value.
// It succeeds if the value already exists.
func Enable() error {
	exePath, err := appExePath()
	if err != nil {
		return err
	}

	// k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, runKeyPath, registry.SET_VALUE|registry.QUERY_VALUE)
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return core.HandleError(fmt.Errorf("open registry key %s: %w", runKeyPath, err))
	}
	defer k.Close()

	// Quote the path so a directory name containing spaces stays a single argument.
	command := fmt.Sprintf(`"%s"`, exePath)
	if err := k.SetStringValue(valueName, command); err != nil {
		return core.HandleError(fmt.Errorf("write auto start registry value: %w", err))
	}

	return nil
}

// Disable stops the app from starting at user logon by deleting the per-user
// Run value. It succeeds if the value does not exist.
func Disable() error {
	// k, err := registry.OpenKey(registry.LOCAL_MACHINE, runKeyPath, registry.SET_VALUE)
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return core.HandleError(fmt.Errorf("open registry key %s: %w", runKeyPath, err))
	}
	defer k.Close()

	if err := k.DeleteValue(valueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return core.HandleError(fmt.Errorf("delete auto start registry value: %w", err))
	}

	return nil
}

// appExePath returns the path of the tray app that runs at logon.
func appExePath() (string, error) {
	exePath := filepath.Join(core.GetAppPath(), appExeName)

	if _, err := os.Stat(exePath); err != nil {
		return "", core.HandleError(fmt.Errorf("locate app executable %q: %w", exePath, err))
	}

	return exePath, nil
}
