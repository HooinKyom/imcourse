package auth

import (
	"context"
	"testing"
	"time"
)

func TestTokenIssueAndParse(t *testing.T) {
	svc := NewTokenService("test-secret")
	svc.now = func() time.Time { return time.Unix(1000, 0).UTC() }

	token, err := svc.Issue(context.Background(), 42, time.Hour)
	if err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}

	claims, err := svc.Parse(context.Background(), token)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if claims.UserID != 42 {
		t.Fatalf("UserID = %d, want 42", claims.UserID)
	}
	if !claims.Exp.Equal(time.Unix(4600, 0).UTC()) {
		t.Fatalf("Exp = %s, want %s", claims.Exp, time.Unix(4600, 0).UTC())
	}
}
