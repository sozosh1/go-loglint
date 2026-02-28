package loglint

import "encoding/json"

type Settings struct {
	CheckLowercase    bool     `json:"check-lowercase"`
	CheckEnglish      bool     `json:"check-english"`
	CheckSymbols      bool     `json:"check-symbols"`
	CheckSensitive    bool     `json:"check-sensitive"`
	SensitivePatterns []string `json:"sensitive-patterns"`
}

func DefaultSettings() Settings {
	return Settings{
		CheckLowercase: true,
		CheckEnglish:   true,
		CheckSymbols:   true,
		CheckSensitive: true,
	}
}

var DefaultSensitivePatterns = []string{
	"password",
	"passwd",
	"pwd",
	"secret",
	"token",
	"api_key",
	"apikey",
	"access_key",
	"auth",
	"authorization",
	"bearer",
	"session",
	"cookie",
	"private_key",
}

func ParseSettings(conf any) (Settings, error) {
	settings := DefaultSettings()
	if conf == nil {
		return settings, nil
	}
	b, err := json.Marshal(conf)
	if err != nil {
		return settings, err
	}
	if err := json.Unmarshal(b, &settings); err != nil {
		return settings, err
	}
	return settings, nil
}
