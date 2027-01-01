package config

import "testing"

func TestValidateEmergency_IgnoresVaultAuth(t *testing.T) {
	conf := &OccultConfig{
		UnlockRequests: []UnlockConfig{{
			Profile:    "disk",
			Command:    "cryptsetup open /dev/sdb1 data --key-file=-",
			SecretType: Kv2SecretType,
			Kv2Mount:   DefaultKv2Mount,
			SecretPath: "occult/disk",
			Accessor:   "passphrase",
		}},
	}

	if err := Validate(conf); err == nil {
		t.Fatal("regular validation must require vault_auth")
	}

	if err := ValidateEmergency(conf); err != nil {
		t.Fatalf("emergency validation must not require vault_auth, got %v", err)
	}
}

func TestValidateEmergency_ValidatesSecrets(t *testing.T) {
	conf := &OccultConfig{
		UnlockRequests: []UnlockConfig{{Profile: "disk"}},
	}

	if err := ValidateEmergency(conf); err == nil {
		t.Fatal("expected error for secret without command")
	}
}
