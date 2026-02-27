package main

import "testing"

func TestLoadMessagePayload(t *testing.T) {
	b, err := loadMessagePayload(`{"payload":{"op":"ping"}}`, "", "task")
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 {
		t.Fatal("empty payload")
	}
}
