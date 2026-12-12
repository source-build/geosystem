package env

import "os"

type T string

const (
	Development T = "development"
	Production  T = "production"
)

func Then(v T, fn func()) {
	if os.Getenv("PROJECT_ENV") == string(v) {
		fn()
	}
}

func IsDevelopment() bool {
	return os.Getenv("PROJECT_ENV") == string(Development)
}

func IsProduction() bool {
	return os.Getenv("PROJECT_ENV") == string(Production)
}

func CheckLegalityFromString(s string) bool {
	return s == string(Development) || s == string(Production)
}
