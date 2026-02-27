package proto

import "time"

type Party struct {
	Agent string `json:"agent,omitempty"`
}

type Message struct {
	ID        string                 `json:"id,omitempty"`
	Channel   string                 `json:"channel"`
	Type      string                 `json:"type,omitempty"`
	TraceID   string                 `json:"trace_id,omitempty"`
	Timestamp time.Time              `json:"timestamp,omitempty"`
	From      Party                  `json:"from,omitempty"`
	To        Party                  `json:"to,omitempty"`
	Payload   map[string]interface{} `json:"payload,omitempty"`
}
