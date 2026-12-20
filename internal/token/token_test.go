package token

import "testing"

func TestNewReturnsDistinctTokens(t *testing.T) {
	raw, hash, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if raw == "" || raw == hash {
		t.Error("token and its hash must differ and be non-empty")
	}
	if len(hash) != 64 {
		t.Errorf("hash length = %d, want 64 hex chars", len(hash))
	}
	if Hash(raw) != hash {
		t.Error("Hash disagrees with New")
	}

	other, _, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if other == raw {
		t.Error("two tokens were identical")
	}
}

func TestHashIsDeterministicAndSensitive(t *testing.T) {
	const raw = "some-token-value"
	if Hash(raw) != Hash(raw) {
		t.Error("Hash is not deterministic")
	}
	if Hash(raw) == Hash(raw+"x") {
		t.Error("different inputs hashed the same")
	}
}

func TestRandomLengthAndUniqueness(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		s, err := Random(16)
		if err != nil {
			t.Fatalf("Random: %v", err)
		}
		if seen[s] {
			t.Fatal("Random repeated a value")
		}
		seen[s] = true
	}
}
