package builtin

import (
	"context"
	"fmt"
	"strings"
)

// ConfigCommand displays or modifies configuration.
type ConfigCommand struct {
	// GetConfig returns a map of current config key-value pairs.
	GetConfig func() map[string]string
	// SetConfig sets a config key to a value.
	SetConfig func(key, value string) error
}

func (c *ConfigCommand) Name() string        { return "config" }
func (c *ConfigCommand) Aliases() []string    { return nil }
func (c *ConfigCommand) Description() string  { return "Display or modify configuration settings." }

func (c *ConfigCommand) Execute(ctx context.Context, args []string) error {
	// /config set key value
	if len(args) >= 3 && args[0] == "set" {
		if c.SetConfig == nil {
			return fmt.Errorf("config modification not supported")
		}
		return c.SetConfig(args[1], strings.Join(args[2:], " "))
	}

	// /config (show all)
	if c.GetConfig == nil {
		fmt.Println("No configuration available.")
		return nil
	}
	cfg := c.GetConfig()
	if len(cfg) == 0 {
		fmt.Println("No configuration set.")
		return nil
	}
	for k, v := range cfg {
		fmt.Printf("  %s = %s\n", k, v)
	}
	return nil
}
