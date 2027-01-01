package config

import "github.com/go-playground/validator/v10"

var validation = validator.New()

func Validate(s any) error {
	return validation.Struct(s)
}

// ValidateEmergency validates the config for emergency mode, which does not access Vault and therefore does not need
// valid Vault settings.
func ValidateEmergency(conf *OccultConfig) error {
	return validation.StructExcept(conf, "VaultAuth")
}
