package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/example/agentctl/internal/auth"
	"github.com/example/agentctl/internal/comm"
	"github.com/example/agentctl/internal/config"
	"github.com/example/agentctl/internal/doctor"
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
		err = doctor.Run(os.Stdout)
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
	fmt.Print(`agentctl - AI Agent CLI

Usage:
  agentctl auth login [--open-browser]
  agentctl auth status
  agentctl auth logout
  agentctl send --channel <id> --message <text>
  agentctl recv --channel <id> [--follow] [--format jsonl]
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
		openBrowser := fs.Bool("open-browser", true, "Open the browser automatically")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		tok, err := client.Login(ctx, *openBrowser)
		if err != nil {
			return err
		}
		fmt.Printf("login succeeded. expires_at=%s\n", tok.Expiry.Format(time.RFC3339))
		return nil
	case "status":
		tok, err := client.Status(ctx)
		if err != nil {
			return err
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
	channel := fs.String("channel", "default", "Channel ID")
	message := fs.String("message", "", "Message payload")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *message == "" {
		return errors.New("--message is required")
	}
	return comm.NewClient(cfg).Send(ctx, *channel, *message)
}

func runRecv(ctx context.Context, cfg config.Config, args []string) error {
	fs := flag.NewFlagSet("recv", flag.ContinueOnError)
	channel := fs.String("channel", "default", "Channel ID")
	follow := fs.Bool("follow", false, "Stream events")
	format := fs.String("format", "jsonl", "Output format (jsonl)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *format != "jsonl" {
		return fmt.Errorf("unsupported format: %s", *format)
	}
	return comm.NewClient(cfg).Recv(ctx, *channel, *follow, os.Stdout)
}
