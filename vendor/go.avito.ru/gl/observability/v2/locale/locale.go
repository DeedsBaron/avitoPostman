package locale

import (
	"fmt"
	"strings"
)

// ISO 639-1 (alpha-2)
var allowedLanguages = map[string]struct{}{
	"ru": {}, // russian
	"hy": {}, // armenian
	"en": {}, // english
	"uz": {}, // uzbekistan
	"kk": {}, // kazahstan
}

// ISO 3166-1 (alpha-2)
var allowedCountries = map[string]struct{}{
	"RU": {}, // Russia
	"AM": {}, // Armenia
	"KZ": {}, // Kazakhstan
	"UZ": {}, // Uzbekistan
	"US": {}, // USA
	"CN": {}, // China
}

type Locale struct {
	Language string
	Country  string
}

func (l *Locale) IsEmpty() bool {
	return len(l.Country) == 0 || len(l.Language) == 0
}

func (l *Locale) Encode() string {
	if l.IsEmpty() {
		return ""
	}
	return fmt.Sprintf("%s-%s", l.Language, l.Country)
}

// Parse checks if given locale is valid and returns it's object implementation
func Parse(locale string) (*Locale, error) {
	parts := strings.Split(locale, "-")
	if len(parts) == 2 {
		return New(parts[0], parts[1])
	}

	return nil, fmt.Errorf("unsupported locale format: %s", locale)
}

// Validate checks if given locale is valid
func Validate(locale string) error {
	_, err := Parse(locale)
	return err
}

func New(language string, country string) (*Locale, error) {
	language = strings.ToLower(language)
	country = strings.ToUpper(country)

	if _, ok := allowedLanguages[language]; !ok {
		return nil, fmt.Errorf("unknown language: %s", language)
	}

	if _, ok := allowedCountries[country]; !ok {
		return nil, fmt.Errorf("unknown country: %s", country)
	}

	return &Locale{
		Language: language,
		Country:  country,
	}, nil
}
