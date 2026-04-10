package main

import "testing"

func TestIsValidEmail_Simple(t *testing.T) {
	if !isValidEmail("user@example.com") {
		t.Error("expected valid")
	}
}

func TestIsValidEmail_NoAt(t *testing.T) {
	if isValidEmail("userexample.com") {
		t.Error("expected invalid")
	}
}