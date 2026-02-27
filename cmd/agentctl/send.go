package agentctl

import (
	"fmt"
	"io"
	"os"

	"github.com/RytTnk/agentctl/internal/client"
	"github.com/RytTnk/agentctl/internal/store"
	"github.com/spf13/cobra"
)

var sendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send a message to a channel",
	Long:  `Send a JSON message to the specified channel via the API.`,
	RunE:  runSend,
}

var (
	flagSendChannel        string
	flagSendJSON           string
	flagSendFile           string
	flagSendType           string
	flagSendIdempotencyKey string
)

func init() {
	rootCmd.AddCommand(sendCmd)
	sendCmd.Flags().StringVar(&flagSendChannel, "channel", "", "target channel name (required)")
	sendCmd.Flags().StringVar(&flagSendJSON, "json", "", "JSON payload (use '-' for stdin)")
	sendCmd.Flags().StringVar(&flagSendFile, "file", "", "read payload from file")
	sendCmd.Flags().StringVar(&flagSendType, "type", "request", "message type (request, response, event)")
	sendCmd.Flags().StringVar(&flagSendIdempotencyKey, "idempotency-key", "", "idempotency key for deduplication")
	_ = sendCmd.MarkFlagRequired("channel")
}

func runSend(cmd *cobra.Command, args []string) error {
	payload, err := resolvePayload()
	if err != nil {
		return err
	}

	s, err := store.New("")
	if err != nil {
		return err
	}

	c, err := client.New(s)
	if err != nil {
		return fmt.Errorf("creating client: %w", err)
	}

	resp, err := c.SendMessage(flagSendChannel, flagSendType, payload, flagSendIdempotencyKey)
	if err != nil {
		return fmt.Errorf("send failed: %w", err)
	}

	fmt.Printf("Message sent: id=%s timestamp=%s\n", resp.ID, resp.Timestamp.Format("2006-01-02T15:04:05Z"))
	return nil
}

func resolvePayload() (string, error) {
	if flagSendJSON != "" {
		if flagSendJSON == "-" {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return "", fmt.Errorf("reading stdin: %w", err)
			}
			return string(data), nil
		}
		return flagSendJSON, nil
	}
	if flagSendFile != "" {
		data, err := os.ReadFile(flagSendFile)
		if err != nil {
			return "", fmt.Errorf("reading file %s: %w", flagSendFile, err)
		}
		return string(data), nil
	}
	return "", fmt.Errorf("one of --json or --file is required")
}
