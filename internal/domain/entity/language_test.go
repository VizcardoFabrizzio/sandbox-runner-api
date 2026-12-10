package entity

import (
	"errors"
	"testing"
)

func TestParseLanguage(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Language
		wantErr error
	}{
		{name: "python", input: "python", want: LanguagePython},
		{name: "bash", input: "bash", want: LanguageBash},
		{name: "go", input: "go", want: LanguageGo},
		{name: "unsupported", input: "ruby", wantErr: ErrUnsupportedLanguage},
		{name: "empty", input: "", wantErr: ErrUnsupportedLanguage},
		{name: "uppercase", input: "Python", wantErr: ErrUnsupportedLanguage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLanguage(tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if got != "" {
					t.Fatalf("expected empty language, got %q", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
