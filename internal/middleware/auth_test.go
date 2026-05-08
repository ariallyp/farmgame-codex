package middleware

import "testing"

func TestBearerToken(t *testing.T) {
	token := bearerToken("Bearer abc")
	if token != "abc" {
		t.Fatalf("expected abc, got %q", token)
	}
}

func TestBearerTokenRejectsInvalidHeader(t *testing.T) {
	token := bearerToken("abc")
	if token != "" {
		t.Fatalf("expected empty token, got %q", token)
	}
}
