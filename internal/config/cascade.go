package config

import (
	"encoding/json"
	"os"
)

func LoadCascade(paths ...string) (Config, error) {
	base := DefaultConfig()
	baseMap := structToMap(base)

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return Config{}, err
		}
		var overlay map[string]any
		if err := json.Unmarshal(data, &overlay); err != nil {
			return Config{}, err
		}
		deepMerge(baseMap, overlay)
	}

	merged, err := json.Marshal(baseMap)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(merged, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func deepMerge(dst, src map[string]any) {
	for key, srcVal := range src {
		dstVal, exists := dst[key]
		if !exists {
			dst[key] = srcVal
			continue
		}
		srcMap, srcOk := srcVal.(map[string]any)
		dstMap, dstOk := dstVal.(map[string]any)
		if srcOk && dstOk {
			deepMerge(dstMap, srcMap)
		} else {
			dst[key] = srcVal
		}
	}
}

func structToMap(v any) map[string]any {
	data, _ := json.Marshal(v)
	var m map[string]any
	json.Unmarshal(data, &m)
	return m
}
