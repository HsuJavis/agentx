package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// DefaultPluginDirs returns the default directories to scan for plugins.
func DefaultPluginDirs() []string {
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".config", "agentx", "plugins"))
	}
	dirs = append(dirs, filepath.Join(".agentx", "plugins"))
	return dirs
}

// ScanDirs scans the given directories for plugin.json manifests and returns
// all discovered manifests. Each immediate subdirectory containing a
// plugin.json is treated as a plugin.
func ScanDirs(dirs []string) ([]Manifest, error) {
	var manifests []Manifest
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			manifestPath := filepath.Join(dir, entry.Name(), "plugin.json")
			m, err := loadManifest(manifestPath)
			if err != nil {
				continue // skip plugins with invalid or missing manifests
			}
			manifests = append(manifests, m)
		}
	}
	return manifests, nil
}

func loadManifest(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}
