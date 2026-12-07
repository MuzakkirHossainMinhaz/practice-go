package greetings

import (
	"regexp"
	"testing"
)

// TestHelloName calls greetings.Hello with a name, checking for a valid return value.
func TestHelloName(t *testing.T) {
	name := "Minhaz"
	want := regexp.MustCompile(`\b` + name + `\b`)
	msg, err := Hello("Minhaz")
	if !want.MatchString(msg) || err != nil {
		t.Errorf(`Hello("Minhaz") = %q, %v, want match for %#q, nil`, msg, err, want)
	}
}

// TestHelloEmpty calls greetings.Hello with an empty string, checking for an error.
func TestHelloEmpty(t *testing.T) {
	msg, err := Hello("")
	if msg != "" || err == nil {
		t.Errorf(`Hello("") = %q, %v, want "", error`, msg, err)
	}
}

// TestHellosNormal calls greetings.Hellos with valid names, checking for a valid return map.
func TestHellosNormal(t *testing.T) {
	names := []string{"Minhaz", "Suraya", "Ahmad"}
	messages, err := Hellos(names)

	if err != nil {
		t.Errorf(`Hellos(%v) returned error: %v, want nil`, names, err)
	}

	if len(messages) != len(names) {
		t.Errorf(`Hellos(%v) returned %d messages, want %d`, names, len(messages), len(names))
	}

	for _, name := range names {
		msg, exists := messages[name]
		if !exists {
			t.Errorf(`Hellos(%v) missing message for name %q`, names, name)
		}
		if msg == "" {
			t.Errorf(`Hellos(%v) returned empty message for name %q`, names, name)
		}
	}
}

// TestHellosEmpty calls greetings.Hellos with an empty slice, checking for an empty map.
func TestHellosEmpty(t *testing.T) {
	names := []string{}
	messages, err := Hellos(names)

	if err != nil {
		t.Errorf(`Hellos(%v) returned error: %v, want nil`, names, err)
	}

	if len(messages) != 0 {
		t.Errorf(`Hellos(%v) returned %d messages, want 0`, names, len(messages))
	}
}

// TestHellosWithEmptyName calls greetings.Hellos with a slice containing an empty name, checking for an error.
func TestHellosWithEmptyName(t *testing.T) {
	names := []string{"Minhaz", "", "Ahmad"}
	messages, err := Hellos(names)

	if err == nil {
		t.Errorf(`Hellos(%v) returned nil error, want error`, names)
	}

	if messages != nil {
		t.Errorf(`Hellos(%v) returned non-nil map %v, want nil`, names, messages)
	}
}
