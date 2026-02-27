package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// Defaults for configuration values.
const (
	DefaultAuthURL      = "http://localhost:9100/authorize"
	DefaultTokenURL     = "http://localhost:9100/token"
	DefaultAPIBase      = "http://localhost:9200"
	DefaultCallbackPort = 54545
	DefaultClientID     = "agentctl"
)

// Keys for viper configuration.
const (
	KeyAuthURL      = "auth_url"
	KeyTokenURL     = "token_url"
	KeyAPIBase      = "api_base"
	KeyCallbackPort = "callback_port"
	KeyClientID     = "client_id"
)

func init() {
	viper.SetDefault(KeyAuthURL, DefaultAuthURL)
	viper.SetDefault(KeyTokenURL, DefaultTokenURL)
	viper.SetDefault(KeyAPIBase, DefaultAPIBase)
	viper.SetDefault(KeyCallbackPort, DefaultCallbackPort)
	viper.SetDefault(KeyClientID, DefaultClientID)
}

// Get returns a configuration value as string.
func Get(key string) string {
	return viper.GetString(key)
}

// GetInt returns a configuration value as int.
func GetInt(key string) int {
	return viper.GetInt(key)
}

// Set sets a configuration value and writes to file.
func Set(key, value string) error {
	viper.Set(key, value)
	if viper.ConfigFileUsed() != "" {
		return viper.WriteConfig()
	}
	return fmt.Errorf("no config file found; use --config or create ~/.agentctl/config.yaml")
}

// AllSettings returns all configuration values.
func AllSettings() map[string]any {
	return viper.AllSettings()
}
