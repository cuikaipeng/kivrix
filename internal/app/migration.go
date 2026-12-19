package app

// One-time carry-over from the app's former name. MyGo's user-data
// directory is named after the app, so Redis Pilot -> Kivrix would
// otherwise start with empty profiles, preferences and local secrets.

import (
	"errors"
	"os"
	"path/filepath"
)

const (
	legacyAppName      = "Redis Pilot"
	migrationMarker    = ".migrated-v1"
)

var legacyDataFiles = []string{
	"profiles.json",
	"preferences.json",
	"window-state.json",
}

// migrateLegacyUserData copies known files that are missing from dir out of the
// former Redis Pilot directory beside it once per user-data directory. It never
// overwrites existing files, copies secrets.vault and secrets.key only as a pair,
// and never removes the old directory.
func migrateLegacyUserData(dir string) error {
	if dir == "" {
		return nil
	}
	marker := filepath.Join(dir, migrationMarker)
	if _, err := os.Stat(marker); err == nil {
		return nil
	}
	parent, base := filepath.Dir(dir), filepath.Base(dir)
	oldNames := []string{legacyAppName, legacyAppName + " Dev"}
	for _, oldName := range oldNames {
		if oldName == base {
			continue
		}
		if err := copyMissingFiles(filepath.Join(parent, oldName), dir); err != nil {
			return err
		}
	}
	return writeAtomicPrivateFile(marker, []byte("1\n"))
}

func copyMissingFiles(from, to string) error {
	if _, err := os.Stat(from); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	for _, name := range legacyDataFiles {
		if err := copyFileIfMissing(filepath.Join(from, name), filepath.Join(to, name)); err != nil {
			return err
		}
	}
	// Secrets vault and key are a cryptographic pair: migrate them together only
	// when both exist in the same legacy directory and neither exists in the target.
	srcVault, srcKey := filepath.Join(from, "secrets.vault"), filepath.Join(from, "secrets.key")
	dstVault, dstKey := filepath.Join(to, "secrets.vault"), filepath.Join(to, "secrets.key")
	if regularFileExists(srcVault) && regularFileExists(srcKey) && !pathExists(dstVault) && !pathExists(dstKey) {
		keyData, err := readBoundedFile(srcKey, maxProfileBytes)
		if err != nil {
			return err
		}
		vaultData, err := readBoundedFile(srcVault, maxProfileBytes)
		if err != nil {
			return err
		}
		if err := writeAtomicPrivateFile(dstKey, keyData); err != nil {
			return err
		}
		if err := writeAtomicPrivateFile(dstVault, vaultData); err != nil {
			_ = os.Remove(dstKey)
			return err
		}
	}
	return nil
}

func regularFileExists(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

func pathExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func copyFileIfMissing(src, dst string) error {
	if !regularFileExists(src) || pathExists(dst) {
		return nil
	}
	data, err := readBoundedFile(src, maxProfileBytes)
	if err != nil {
		return err
	}
	return writeAtomicPrivateFile(dst, data)
}

func writeAtomicPrivateFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".kivrix-migrate-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
