package main

import (
	"testing"
)

// TestGetGreetingsNormal calls getGreetings with valid names, checking for a valid return map.
func TestGetGreetingsNormal(t *testing.T) {
	names := []string{"Minhaz", "Suraya", "Ahmad"}
	messages, err := getGreetings(names)

	if err != nil {
		t.Errorf(`getGreetings(%v) returned error: %v, want nil`, names, err)
	}

	if len(messages) != len(names) {
		t.Errorf(`getGreetings(%v) returned %d messages, want %d`, names, len(messages), len(names))
	}

	for _, name := range names {
		msg, exists := messages[name]
		if !exists {
			t.Errorf(`getGreetings(%v) missing message for name %q`, names, name)
		}
		if msg == "" {
			t.Errorf(`getGreetings(%v) returned empty message for name %q`, names, name)
		}
	}
}

// TestGetGreetingsEmpty calls getGreetings with an empty slice, checking for an empty map.
func TestGetGreetingsEmpty(t *testing.T) {
	names := []string{}
	messages, err := getGreetings(names)

	if err != nil {
		t.Errorf(`getGreetings(%v) returned error: %v, want nil`, names, err)
	}

	if len(messages) != 0 {
		t.Errorf(`getGreetings(%v) returned %d messages, want 0`, names, len(messages))
	}
}

// TestGetGreetingsWithEmptyName calls getGreetings with a slice containing an empty name, checking for an error.
func TestGetGreetingsWithEmptyName(t *testing.T) {
	names := []string{"Minhaz", "", "Ahmad"}
	messages, err := getGreetings(names)

	if err == nil {
		t.Errorf(`getGreetings(%v) returned nil error, want error`, names)
	}

	if messages != nil {
		t.Errorf(`getGreetings(%v) returned non-nil map %v, want nil`, names, messages)
	}
}

// TestGetGreetingsSingleName calls getGreetings with a single name, checking for a valid return map.
func TestGetGreetingsSingleName(t *testing.T) {
	names := []string{"Alice"}
	messages, err := getGreetings(names)

	if err != nil {
		t.Errorf(`getGreetings(%v) returned error: %v, want nil`, names, err)
	}

	if len(messages) != 1 {
		t.Errorf(`getGreetings(%v) returned %d messages, want 1`, names, len(messages))
	}

	msg, exists := messages["Alice"]
	if !exists {
		t.Errorf(`getGreetings(%v) missing message for name "Alice"`, names)
	}
	if msg == "" {
		t.Errorf(`getGreetings(%v) returned empty message for name "Alice"`, names)
	}
}
