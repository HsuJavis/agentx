package ui

import "github.com/charmbracelet/lipgloss"

// ColorTheme defines the color palette for terminal output.
type ColorTheme struct {
	Primary   lipgloss.Color
	Secondary lipgloss.Color
	Success   lipgloss.Color
	Error     lipgloss.Color
	Warning   lipgloss.Color
	Muted     lipgloss.Color
}

// DefaultDarkTheme returns a color theme suitable for dark terminal backgrounds.
func DefaultDarkTheme() ColorTheme {
	return ColorTheme{
		Primary:   lipgloss.Color("39"),  // blue
		Secondary: lipgloss.Color("170"), // magenta
		Success:   lipgloss.Color("34"),  // green
		Error:     lipgloss.Color("196"), // red
		Warning:   lipgloss.Color("214"), // orange
		Muted:     lipgloss.Color("245"), // gray
	}
}

// DefaultLightTheme returns a color theme suitable for light terminal backgrounds.
func DefaultLightTheme() ColorTheme {
	return ColorTheme{
		Primary:   lipgloss.Color("25"),  // dark blue
		Secondary: lipgloss.Color("127"), // dark magenta
		Success:   lipgloss.Color("28"),  // dark green
		Error:     lipgloss.Color("160"), // dark red
		Warning:   lipgloss.Color("172"), // dark orange
		Muted:     lipgloss.Color("240"), // dark gray
	}
}

// ThemeForConfig returns the appropriate theme based on config value.
func ThemeForConfig(theme string) ColorTheme {
	if theme == "light" {
		return DefaultLightTheme()
	}
	return DefaultDarkTheme()
}
