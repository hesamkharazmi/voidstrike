//go:build !js

package storage

import (
	"os"
	"path/filepath"
)

func savePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return "voidstrike-save.json"
	}
	return filepath.Join(dir, "voidstrike", "save.json")
}

func readSave() []byte {
	raw, err := os.ReadFile(savePath())
	if err != nil {
		return nil
	}
	return raw
}

func writeSave(raw []byte) error {
	path := savePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}
