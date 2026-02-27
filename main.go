package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/example/agentctl/internal/auth"
	"github.com/example/agentctl/internal/comm"
	"github.com/example/agentctl/internal/config"
	"github.com/example/agentctl/internal/doctor"
	"github.com/example/agentctl/internal/proto"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config load failed: %v\n", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "auth":
		err = runAuth(ctx, cfg, os.Args[2:])
	case "send":
		err = runSend(ctx, cfg, os.Args[2:])
	case "recv":
		err = runRecv(ctx, cfg, os.Args[2:])
	case "doctor":
		err = doctor.Run(ctx, cfg, os.Stdout)
	case "version":
		fmt.Println("agentctl v0.1.0")
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Print(`agentctl - Agent Transport CLI

Usage:
  agentctl version
  agentctl auth login [--browser|--no-browser] [--callback-port 54545] [--auth-url <url>] [--token-url <url>] [--api-base <url>]
  agentctl auth status [--json]
  agentctl auth logout
  agentctl send --channel <name> [--json <payload>|--file <path>] [--idempotency-key <k>]
  agentctl recv --channel <name> [--follow] [--format jsonl|text]
  agentctl doctor
`)
}

func runAuth(ctx context.Context, cfg config.Config, args []string) error {
	if len(args) == 0 {
		return errors.New("missing auth subcommand")
	}
	client := auth.NewClient(cfg)
	switch args[0] {
	case "login":
		fs := flag.NewFlagSet("auth login", flag.ContinueOnError)
		browser := fs.Bool("browser", true, "Open browser")
		noBrowser := fs.Bool("no-browser", false, "Disable browser open")
		callbackPort := fs.Int("callback-port", cfg.RedirectPort, "Local callback port")
		authURL := fs.String("auth-url", "", "OAuth authorize URL")
		tokenURL := fs.String("token-url", "", "OAuth token URL")
		apiBase := fs.String("api-base", "", "API base URL")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		tok, err := client.Login(ctx, auth.LoginOptions{
			OpenBrowser:  *browser && !*noBrowser,
			CallbackPort: *callbackPort,
			AuthURL:      *authURL,
			TokenURL:     *tokenURL,
			APIBaseURL:   *apiBase,
		})
		if err != nil {
			return err
		}
		fmt.Printf("login succeeded. expires_at=%s\n", tok.Expiry.Format(time.RFC3339))
		return nil
	case "status":
		fs := flag.NewFlagSet("auth status", flag.ContinueOnError)
		jsonOut := fs.Bool("json", false, "JSON output")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		tok, err := client.Status(ctx)
		if err != nil {
			return err
		}
		if *jsonOut {
			return json.NewEncoder(os.Stdout).Encode(map[string]any{"authenticated": true, "expires_at": tok.Expiry.Format(time.RFC3339), "access_token_set": tok.AccessToken != ""})
		}
		fmt.Printf("authenticated=true access_token_set=%v expires_at=%s\n", tok.AccessToken != "", tok.Expiry.Format(time.RFC3339))
		return nil
	case "logout":
		return client.Logout(ctx)
	default:
		return fmt.Errorf("unknown auth subcommand: %s", args[0])
	}
}

func runSend(ctx context.Context, cfg config.Config, args []string) error {
	fs := flag.NewFlagSet("send", flag.ContinueOnError)
	channel := fs.String("channel", "", "Channel name")
	jsonBody := fs.String("json", "", "JSON payload or '-' from stdin")
	file := fs.String("file", "", "Path to JSON payload file")
	idempotencyKey := fs.String("idempotency-key", "", "Idempotency key")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *channel == "" {
		return errors.New("--channel is required")
	}
	if *jsonBody == "" && *file == "" {
		return errors.New("--json or --file is required")
	}
	body, err := loadMessagePayload(*jsonBody, *file, *channel)
	if err != nil {
		return err
	}
	token, _ := auth.NewClient(cfg).AccessToken(ctx)
	return comm.NewClient(cfg).Send(ctx, comm.SendRequest{Channel: *channel, Body: body, BearerToken: token, IdempotencyKey: *idempotencyKey})
}

func loadMessagePayload(jsonArg, fileArg, channel string) ([]byte, error) {
	var raw []byte
	var err error
	switch {
	case jsonArg == "-":
		raw, err = io.ReadAll(os.Stdin)
	case jsonArg != "":
		raw = []byte(jsonArg)
	case fileArg != "":
		raw, err = os.ReadFile(fileArg)
	}
	if err != nil {
		return nil, err
	}
	var m proto.Message
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("invalid message json: %w", err)
	}
	if m.Channel == "" {
		m.Channel = channel
	}
	if m.Timestamp.IsZero() {
		m.Timestamp = time.Now().UTC()
	}
	if m.Type == "" {
		m.Type = "request"
	}
	return json.Marshal(m)
}

func runRecv(ctx context.Context, cfg config.Config, args []string) error {
	fs := flag.NewFlagSet("recv", flag.ContinueOnError)
	channel := fs.String("channel", "", "Channel ID")
	follow := fs.Bool("follow", false, "Stream events")
	format := fs.String("format", "jsonl", "Output format (jsonl|text)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *channel == "" {
		return errors.New("--channel is required")
	}
	if *format != "jsonl" && *format != "text" {
		return fmt.Errorf("unsupported format: %s", *format)
	}
	token, _ := auth.NewClient(cfg).AccessToken(ctx)
	return comm.NewClient(cfg).Recv(ctx, *channel, *follow, *format, token, os.Stdout)
}
