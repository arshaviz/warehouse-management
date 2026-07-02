package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// issue signs a token the same way Login does, so we can test Parse in isolation (no DB).
func issue(secret string) string {
	c := Claims{Username: "admin", Role: "admin", RegisteredClaims: jwt.RegisteredClaims{
		Subject:   "u1",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}}
	tok, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(secret))
	return tok
}

func TestParseValid(t *testing.T) {
	a := NewAuthService(nil, "secret", time.Hour)
	c, err := a.Parse(issue("secret"))
	if err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
	if c.Role != "admin" || c.Subject != "u1" {
		t.Fatalf("claims not parsed: %+v", c)
	}
}

func TestParseWrongSecret(t *testing.T) {
	a := NewAuthService(nil, "secret", time.Hour)
	if _, err := a.Parse(issue("attacker")); err == nil {
		t.Fatal("token signed with wrong secret must be rejected")
	}
}

func TestParseGarbage(t *testing.T) {
	a := NewAuthService(nil, "secret", time.Hour)
	if _, err := a.Parse("not.a.jwt"); err == nil {
		t.Fatal("garbage token must be rejected")
	}
}
