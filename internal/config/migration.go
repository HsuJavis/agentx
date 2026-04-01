package config

import "fmt"

type Migration func(map[string]any) (map[string]any, error)

var migrations = []Migration{
	migrateV0ToV1,
}

func Migrate(data map[string]any) (map[string]any, error) {
	version := 0
	if v, ok := data["version"]; ok {
		switch val := v.(type) {
		case float64:
			version = int(val)
		case int:
			version = val
		}
	}

	for i := version; i < len(migrations); i++ {
		var err error
		data, err = migrations[i](data)
		if err != nil {
			return nil, fmt.Errorf("migration v%d→v%d failed: %w", i, i+1, err)
		}
	}
	return data, nil
}

func migrateV0ToV1(data map[string]any) (map[string]any, error) {
	data["version"] = float64(1)
	if _, ok := data["permissions"]; !ok {
		data["permissions"] = map[string]any{
			"default_mode": "ask",
		}
	}
	return data, nil
}
