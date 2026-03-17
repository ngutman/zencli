package config

import "testing"

func TestNormalizeSubdomain(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"acme", "acme"},
		{"https://acme.zendesk.com", "acme"},
		{"http://acme.zendesk.com/", "acme"},
		{"acme.zendesk.com", "acme"},
		{" https://acme.zendesk.com/agent ", "acme"},
	}
	for _, tt := range tests {
		if got := NormalizeSubdomain(tt.in); got != tt.want {
			t.Fatalf("NormalizeSubdomain(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestBaseURLForSubdomain(t *testing.T) {
	if got := BaseURLForSubdomain("https://acme.zendesk.com"); got != "https://acme.zendesk.com" {
		t.Fatalf("BaseURLForSubdomain returned %q", got)
	}
}
