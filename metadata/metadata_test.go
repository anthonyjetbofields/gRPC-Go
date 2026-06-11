package metadata

import (
	"testing"
)

func TestValidateKey(t *testing.T) {
	tests := []struct {
		key     string
		wantErr bool
	}{
		{"valid-key", false},
		{"valid_key", false},
		{"valid.key", false},
		{"12345", false},
		{"invalid key", true},
		{"invalid-key ", true},
		{" invalid-key", true},
		{"", true},
	}
	for _, tt := range tests {
		err := validateKey(tt.key)
		if (err != nil) != tt.wantErr {
			t.Errorf("validateKey(%q) error = %v, wantErr %v", tt.key, err, tt.wantErr)
		}
	}
}

func TestNewPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("New did not panic on invalid key")
		}
	}()
	New(map[string]string{"invalid-key ": "value"})
}

func TestPairsPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Pairs did not panic on invalid key")
		}
	}()
	Pairs("invalid-key ", "value")
}
