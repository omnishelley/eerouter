package idgen

import (
	"regexp"
	"strings"
	"testing"
)

func TestAPIKey(t *testing.T) {
	re := regexp.MustCompile(`^ee-[A-Za-z0-9]{32}$`)
	seen := make(map[string]bool)
	for i := 0; i < 300; i++ {
		k := APIKey()
		if !re.MatchString(k) {
			t.Fatalf("bad key format: %q", k)
		}
		if seen[k] {
			t.Fatalf("duplicate key generated: %q", k)
		}
		seen[k] = true
	}
}

func TestUUIDAndRequestID(t *testing.T) {
	u := UUID()
	if len(u) != 36 || u[14] != '4' || !strings.ContainsAny(u[19:20], "89ab") {
		t.Fatalf("bad uuid: %q", u)
	}
	if !regexp.MustCompile(`^req_[0-9a-f]{20}$`).MatchString(RequestID()) {
		t.Fatalf("bad request id: %q", RequestID())
	}
	if len(Token(32)) != 64 {
		t.Fatal("token length wrong")
	}
}
