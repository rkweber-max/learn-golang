package greetings

import (
	"regexp"
	"testing"
)

func TestHelloName(t *testing.T) {
	name := "Rodrigo"
	want := regexp.MustCompile(`\b` + name + `\b`)
	message, err := Hello("Rodrigo")

	if !want.MatchString(message) || err != nil {
		t.Errorf(`Hello("Rodrigo") = %q, %v, want match for %#q, nil`, message, err, want)
	}
}

func TestHelloEmpty(t *testing.T) {
	message, err := Hello("")
	if message != "" || err == nil {
		t.Errorf(`Hello("") = %q, %v, want "", error`, message, err)
	}
}
