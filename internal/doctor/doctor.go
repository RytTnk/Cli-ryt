package doctor

import (
	"fmt"
	"io"
	"os/exec"
)

func Run(out io.Writer) error {
	checks := []string{"docker", "docker compose", "go"}
	for _, c := range checks {
		if err := exec.Command("bash", "-lc", c+" version >/dev/null 2>&1").Run(); err != nil {
			fmt.Fprintf(out, "WARN: %s not available\n", c)
			continue
		}
		fmt.Fprintf(out, "OK: %s\n", c)
	}
	return nil
}
