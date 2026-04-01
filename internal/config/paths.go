package config

import (
	"os"
	"path/filepath"
	"runtime"
)

const appName = "agentx"

func ConfigDir() string {
	if dir := os.Getenv("AGENTX_CONFIG_DIR"); dir != "" {
		return dir
	}
	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, appName)
		}
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "AppData", "Roaming", appName)
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, appName)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", appName)
}

func DataDir() string {
	if dir := os.Getenv("AGENTX_DATA_DIR"); dir != "" {
		return dir
	}
	if runtime.GOOS == "windows" {
		if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
			return filepath.Join(localAppData, appName)
		}
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "AppData", "Local", appName)
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, appName)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", appName)
}

func ConfigFilePath() string {
	return filepath.Join(ConfigDir(), "config.json")
}

func SessionsDir() string {
	return filepath.Join(DataDir(), "sessions")
}

func ProjectConfigPath(projectDir string) string {
	return filepath.Join(projectDir, ".agentx", "config.json")
}
