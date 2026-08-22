package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

type Token struct {
	Value, Hash string
	ExpiresAt   time.Time
}

func NewToken(ttl time.Duration, now time.Time) (Token, error) {
	if ttl <= 0 {
		return Token{}, errors.New("ttl must be positive")
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return Token{}, err
	}
	v := base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(v))
	return Token{Value: v, Hash: hex.EncodeToString(sum[:]), ExpiresAt: now.Add(ttl)}, nil
}
func Hash(v string) string { sum := sha256.Sum256([]byte(v)); return hex.EncodeToString(sum[:]) }
func Valid(t Token, now time.Time) bool {
	return t.Value != "" && t.Hash == Hash(t.Value) && !now.Before(t.ExpiresAt)
}
func Bearer(header string) string {
	if strings.HasPrefix(header, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	}
	return ""
}
