package agentctl

import (
	"encoding/json"
	"fmt"

	"github.com/RytTnk/agentctl/internal/client"
	"github.com/RytTnk/agentctl/internal/proto"
	"github.com/RytTnk/agentctl/internal/store"
	"github.com/spf13/cobra"
)

var recvCmd = &cobra.Command{
	Use:   "recv",
	Short: "Receive messages from a channel",
	Long:  `Receive messages from the specified channel, optionally streaming with --follow.`,
	RunE:  runRecv,
}

var (
	flagRecvChannel string
	flagRecvFollow  bool
	flagRecvSince   string
	flagRecvFormat  string
)

func init() {
	rootCmd.AddCommand(recvCmd)
	recvCmd.Flags().StringVar(&flagRecvChannel, "channel", "", "channel name (required)")
	recvCmd.Flags().BoolVar(&flagRecvFollow, "follow", false, "stream events via SSE (long-running)")
	recvCmd.Flags().StringVar(&flagRecvSince, "since", "", "fetch messages since timestamp (RFC3339)")
	recvCmd.Flags().StringVar(&flagRecvFormat, "format", "jsonl", "output format: jsonl or text")
	_ = recvCmd.MarkFlagRequired("channel")
}

func runRecv(cmd *cobra.Command, args []string) error {
	s, err := store.New("")
	if err != nil {
		return err
	}

	c, err := client.New(s)
	if err != nil {
		return fmt.Errorf("creating client: %w", err)
	}

	if flagRecvFollow {
		return recvStream(c)
	}
	return recvPoll(c)
}

func recvStream(c *client.Client) error {
	return c.RecvStream(flagRecvChannel, flagRecvSince, func(event string, data []byte) error {
		if flagRecvFormat == "text" {
			var msg proto.Message
			if err := json.Unmarshal(data, &msg); err != nil {
				// Not a message event, print raw
				fmt.Printf("[%s] %s\n", event, string(data))
				return nil
			}
			payloadJSON, _ := json.Marshal(msg.Payload)
			fmt.Printf("[%s] %s %s→%s: %s\n",
				msg.Timestamp.Format("15:04:05"),
				msg.Channel,
				agentName(msg.From),
				agentName(msg.To),
				string(payloadJSON),
			)
			return nil
		}
		// jsonl: one JSON line per event
		evt := proto.StreamEvent{Event: event}
		var msg proto.Message
		if json.Unmarshal(data, &msg) == nil {
			evt.Data = &msg
		}
		line, _ := json.Marshal(evt)
		fmt.Println(string(line))
		return nil
	})
}

func recvPoll(c *client.Client) error {
	messages, err := c.GetMessages(flagRecvChannel, flagRecvSince)
	if err != nil {
		return fmt.Errorf("fetching messages: %w", err)
	}

	for _, msg := range messages {
		if flagRecvFormat == "text" {
			payloadJSON, _ := json.Marshal(msg.Payload)
			fmt.Printf("[%s] %s %s→%s: %s\n",
				msg.Timestamp.Format("15:04:05"),
				msg.Channel,
				agentName(msg.From),
				agentName(msg.To),
				string(payloadJSON),
			)
		} else {
			line, _ := json.Marshal(msg)
			fmt.Println(string(line))
		}
	}
	return nil
}

func agentName(a *proto.Agent) string {
	if a == nil {
		return "?"
	}
	return a.AgentName
}
