package core

import "testing"

func TestRedactSecrets_APIKey(t *testing.T) {
	input := `{"api_key": "sk-abc123secret", "user": "test"}`
	got := redactSecrets(input)
	if containsUnredacted(got, "sk-abc123secret") {
		t.Errorf("api_key value was not redacted: %s", got)
	}
}

func TestRedactSecrets_BearerToken(t *testing.T) {
	input := `{"authorization": "Bearer eyJhbGciOiJIUzI1NiJ9.secret", "data": "ok"}`
	got := redactSecrets(input)
	if containsUnredacted(got, "eyJhbGciOiJIUzI1NiJ9.secret") {
		t.Errorf("bearer token value was not redacted: %s", got)
	}
}

func TestRedactSecrets_SSHKey(t *testing.T) {
	input := `{"private_key": "-----BEGIN RSA PRIVATE KEY-----\nMIIEp...\n-----END RSA PRIVATE KEY-----", "host": "example.com"}`
	got := redactSecrets(input)
	if containsUnredacted(got, "-----BEGIN RSA PRIVATE KEY-----") {
		t.Errorf("private_key value was not redacted: %s", got)
	}
}

func TestRedactSecrets_HeaderAuthorization(t *testing.T) {
	input := "Authorization: Bearer abc123def456\nContent-Type: application/json"
	got := redactSecrets(input)
	if containsUnredacted(got, "abc123def456") {
		t.Errorf("Authorization header value was not redacted: %s", got)
	}
}

func TestRedactSecrets_HeaderXApiKey(t *testing.T) {
	input := "X-Api-Key: sk-secret-key-here\nContent-Type: text/plain"
	got := redactSecrets(input)
	if containsUnredacted(got, "sk-secret-key-here") {
		t.Errorf("X-Api-Key header value was not redacted: %s", got)
	}
}

func TestRedactSecrets_HeaderXAuthToken(t *testing.T) {
	input := "X-Auth-Token: tok_deadbeef1234\nAccept: application/json"
	got := redactSecrets(input)
	if containsUnredacted(got, "tok_deadbeef1234") {
		t.Errorf("X-Auth-Token header value was not redacted: %s", got)
	}
}

func TestRedactSecrets_NoSecretsPreserved(t *testing.T) {
	input := `{"status": "ok", "data": "safe_value", "count": 42}`
	got := redactSecrets(input)
	if got != input {
		t.Errorf("innocuous data was modified: got %q, want %q", got, input)
	}
}

func TestRedactSecrets_MultipleSecrets(t *testing.T) {
	input := `{"api_key": "key1", "secret": "secret2", "token": "token3", "data": "ok"}`
	got := redactSecrets(input)
	if containsUnredacted(got, "key1") {
		t.Errorf("api_key not redacted: %s", got)
	}
	if containsUnredacted(got, "secret2") {
		t.Errorf("secret not redacted: %s", got)
	}
	if containsUnredacted(got, "token3") {
		t.Errorf("token not redacted: %s", got)
	}
}

func TestRedactSecrets_EmptyString(t *testing.T) {
	got := redactSecrets("")
	if got != "" {
		t.Errorf("expected empty string, got %q", got)
	}
}

func containsUnredacted(s, secret string) bool {
	return len(s) > 0 && len(secret) > 0 && containsAny(s, secret)
}

func TestRedactSecrets_KeyValuePairs(t *testing.T) {
	input := "password=supersecret token=abc123 api_key=sk-live-secret safe=value"
	got := redactSecrets(input)
	for _, secret := range []string{"supersecret", "abc123", "sk-live-secret"} {
		if containsUnredacted(got, secret) {
			t.Fatalf("secret %q was not redacted: %s", secret, got)
		}
	}
	if !containsUnredacted(got, "safe=value") {
		t.Fatalf("non-secret value was not preserved: %s", got)
	}
}
