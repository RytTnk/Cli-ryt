package proto

import "time"

// Message is the core data structure for agent-to-agent communication.
type Message struct {
	ID        string    `json:"id"`
	Channel   string    `json:"channel"`
	Type      string    `json:"type"` // request, response, event
	TraceID   string    `json:"trace_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	From      *Agent    `json:"from,omitempty"`
	To        *Agent    `json:"to,omitempty"`
	Payload   any       `json:"payload"`
}

// Agent identifies a sender or receiver.
type Agent struct {
	AgentName string `json:"agent"`
}

// SendRequest is the request body for POST /v1/messages.
type SendRequest struct {
	Channel        string `json:"channel"`
	Type           string `json:"type,omitempty"`
	Payload        any    `json:"payload"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

// SendResponse is the response from POST /v1/messages.
type SendResponse struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
}

// StreamEvent represents a single SSE event in jsonl format.
type StreamEvent struct {
	Event string   `json:"event"` // message, ping, error
	Data  *Message `json:"data,omitempty"`
}
