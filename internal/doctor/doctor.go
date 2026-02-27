package doctor

import (
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"time"
)

// Check represents a single diagnostic check.
type Check struct {
	Name   string
	Status string // ok, warn, fail
	Detail string
}

// RunAll runs all diagnostic checks and returns the results.
func RunAll(authURL, apiURL string, callbackPort int) []Check {
	var checks []Check

	checks = append(checks, checkDocker())
	checks = append(checks, checkEndpoint("mock-auth", authURL+"/health"))
	checks = append(checks, checkEndpoint("mock-api", apiURL+"/health"))
	checks = append(checks, checkPortAvailable(callbackPort))
	checks = append(checks, checkBrowserOpen())

	return checks
}

func checkDocker() Check {
	c := Check{Name: "Docker daemon"}
	cmd := exec.Command("docker", "info")
	if err := cmd.Run(); err != nil {
		c.Status = "fail"
		c.Detail = "Docker is not running or not installed"
	} else {
		c.Status = "ok"
		c.Detail = "Docker daemon is reachable"
	}
	return c
}

func checkEndpoint(name, url string) Check {
	c := Check{Name: name + " health"}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		c.Status = "fail"
		c.Detail = fmt.Sprintf("Cannot reach %s: %v", url, err)
		return c
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		c.Status = "ok"
		c.Detail = fmt.Sprintf("%s is healthy (HTTP %d)", url, resp.StatusCode)
	} else {
		c.Status = "warn"
		c.Detail = fmt.Sprintf("%s returned HTTP %d", url, resp.StatusCode)
	}
	return c
}

func checkPortAvailable(port int) Check {
	c := Check{Name: fmt.Sprintf("Callback port %d", port)}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		c.Status = "warn"
		c.Detail = fmt.Sprintf("Port %d is already in use or cannot bind", port)
	} else {
		ln.Close()
		c.Status = "ok"
		c.Detail = fmt.Sprintf("Port %d is available", port)
	}
	return c
}

func checkBrowserOpen() Check {
	c := Check{Name: "Browser open capability"}
	// Check for xdg-open (Linux), open (macOS), or start (Windows)
	for _, cmd := range []string{"xdg-open", "open", "start"} {
		if _, err := exec.LookPath(cmd); err == nil {
			c.Status = "ok"
			c.Detail = fmt.Sprintf("Found '%s' for browser launch", cmd)
			return c
		}
	}
	c.Status = "warn"
	c.Detail = "No browser open command found; use --no-browser and open URL manually"
	return c
}
