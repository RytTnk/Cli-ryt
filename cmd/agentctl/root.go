package agentctl

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "agentctl",
	Short: "Agent Transport CLI — secure messaging for AI agents",
	Long: `agentctl is a CLI tool that enables AI agents to securely
authenticate via OAuth2/PKCE and exchange messages through
a virtual transport layer (HTTP/SSE).

Use 'agentctl auth login' to authenticate, then 'agentctl send'
and 'agentctl recv' to communicate.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default $HOME/.agentctl/config.yaml)")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Warning: cannot determine home directory:", err)
			return
		}
		viper.AddConfigPath(home + "/.agentctl")
		viper.AddConfigPath(".")
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.SetEnvPrefix("AGENTCTL")
	viper.AutomaticEnv()

	_ = viper.ReadInConfig()
}
