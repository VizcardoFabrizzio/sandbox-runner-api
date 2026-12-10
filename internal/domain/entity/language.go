package entity

type Language string

const (
	LanguagePython Language = "python"
	LanguageBash   Language = "bash"
	LanguageGo     Language = "go"
)

func ParseLanguage(raw string) (Language, error) {
	switch Language(raw) {
	case LanguagePython, LanguageBash, LanguageGo:
		return Language(raw), nil
	default:
		return "", ErrUnsupportedLanguage
	}
}
