package security_test

import (
	"github.com/VanceMichael/gzheritage/internal/security"
	"testing"
	"time"
)

func TestTokenUsesHashNotRawValueAndExpires(t *testing.T) {
	now := time.Now()
	tok, err := security.NewToken(time.Hour, now)
	if err != nil {
		t.Fatal(err)
	}
	if tok.Hash == tok.Value || !security.Valid(tok, now.Add(time.Minute)) {
		t.Fatalf("token=%+v", tok)
	}
	if security.Valid(tok, now.Add(2*time.Hour)) {
		t.Fatal("expired token valid")
	}
	if security.Bearer("Basic x") != "" || security.Bearer("Bearer "+tok.Value) != tok.Value {
		t.Fatal("authorization parse")
	}
}
