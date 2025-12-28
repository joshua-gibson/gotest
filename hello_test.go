package main

import "testing"

func TestGreet(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		upper    bool
		expected string
	}{
		{"Default", "World", false, "Hello, World!"},
		{"Custom Name", "Alice", false, "Hello, Alice!"},
		{"Uppercase", "Bob", true, "HELLO, BOB!"},
		{"Uppercase Default", "World", true, "HELLO, WORLD!"},
		{"Empty string", "", false, "Hello, !"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Greet(tt.input, tt.upper)
			if result != tt.expected {
				t.Errorf("Greet(%q, %v) = %q; want %q", tt.input, tt.upper, result, tt.expected)
			}
		})
	}
}
