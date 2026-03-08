package agentctl

import (
	"fmt"

	"github.com/RytTnk/agentctl/internal/config"
	"github.com/RytTnk/agentctl/internal/doctor"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Run diagnostic checks on the environment",
	Long:  `Check Docker, mock services, port availability, and browser capability.`,
	RunE:  runDoctor,
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}

func runDoctor(cmd *cobra.Command, args []string) error {
	authURL := config.Get(config.KeyAuthURL)
	apiBase := config.Get(config.KeyAPIBase)
	callbackPort := config.GetInt(config.KeyCallbackPort)

	checks := doctor.RunAll(authURL, apiBase, callbackPort)

	allOK := true
	for _, c := range checks {
		icon := "?"
		switch c.Status {
		case "ok":
			icon = "[OK]"
		case "warn":
			icon = "[!!]"
			allOK = false
		case "fail":
			icon = "[NG]"
			allOK = false
		}
		fmt.Printf("  %s %s — %s\n", icon, c.Name, c.Detail)
	}

	if allOK {
		fmt.Println("\nAll checks passed.")
	} else {
		fmt.Println("\nSome checks failed. Review the output above.")
	}
	return nil
}
