package identity

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	encoded := HashPassword("summer-pass")
	if encoded == "" {
		t.Fatal("hash is empty")
	}
	if !CheckPassword(encoded, "summer-pass") {
		t.Fatal("expected password to match")
	}
	if CheckPassword(encoded, "wrong") {
		t.Fatal("wrong password matched")
	}
	if CheckPassword("bad", "summer-pass") {
		t.Fatal("malformed hash matched")
	}
}

func TestPasswordSaltsDiffer(t *testing.T) {
	first := HashPassword("same")
	second := HashPassword("same")
	if first == second {
		t.Fatal("salt was reused")
	}
	if !CheckPassword(first, "same") || !CheckPassword(second, "same") {
		t.Fatal("salted hashes failed")
	}
}

func TestTokenRoundTrip(t *testing.T) {
	token := NewToken()
	if len(token) != 64 {
		t.Fatalf("token length = %d", len(token))
	}
	if TokenHash(token) == token {
		t.Fatal("token hash exposed token")
	}
	if TokenHash(token) != TokenHash(token) {
		t.Fatal("token hash is not deterministic")
	}
}

func TestPasswordMalformedInputs(t *testing.T) {
	values := []string{"", ":", "aa", "aa:", "zz:00", "aa:zz"}
	for _, value := range values {
		if CheckPassword(value, "x") {
			t.Errorf("malformed value %q matched", value)
		}
	}
}
