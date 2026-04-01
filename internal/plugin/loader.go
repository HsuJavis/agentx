package plugin

import "sync"

// PluginManager handles discovery and access to plugin manifests.
type PluginManager struct {
	dirs      []string
	mu        sync.RWMutex
	manifests map[string]Manifest
}

// NewPluginManager creates a new PluginManager that scans the given directories.
func NewPluginManager(dirs []string) *PluginManager {
	return &PluginManager{
		dirs:      dirs,
		manifests: make(map[string]Manifest),
	}
}

// LoadAll discovers and loads all plugin manifests from the configured directories.
func (pm *PluginManager) LoadAll() error {
	found, err := ScanDirs(pm.dirs)
	if err != nil {
		return err
	}
	pm.mu.Lock()
	defer pm.mu.Unlock()
	for _, m := range found {
		pm.manifests[m.Name] = m
	}
	return nil
}

// GetManifest returns the manifest for the named plugin.
func (pm *PluginManager) GetManifest(name string) (*Manifest, bool) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	m, ok := pm.manifests[name]
	if !ok {
		return nil, false
	}
	return &m, true
}

// AllManifests returns all loaded manifests.
func (pm *PluginManager) AllManifests() []Manifest {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	result := make([]Manifest, 0, len(pm.manifests))
	for _, m := range pm.manifests {
		result = append(result, m)
	}
	return result
}
