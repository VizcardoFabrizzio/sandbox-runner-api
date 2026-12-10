package entity

import "testing"

func TestLimitsClampTimeout(t *testing.T) {
	limits := Limits{
		MinTimeoutMS:     100,
		DefaultTimeoutMS: 3000,
		MaxTimeoutMS:     5000,
	}

	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "zero uses default", input: 0, want: 3000},
		{name: "negative uses default", input: -5, want: 3000},
		{name: "below min uses min", input: 50, want: 100},
		{name: "inside range", input: 3000, want: 3000},
		{name: "above max uses max", input: 9000, want: 5000},
		{name: "min value", input: 100, want: 100},
		{name: "max value", input: 5000, want: 5000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := limits.ClampTimeout(tt.input)
			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestLimitsClampMemory(t *testing.T) {
	limits := Limits{
		MinMemoryMB:     16,
		DefaultMemoryMB: 128,
		MaxMemoryMB:     256,
	}

	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "zero uses default", input: 0, want: 128},
		{name: "negative uses default", input: -1, want: 128},
		{name: "below min uses min", input: 8, want: 16},
		{name: "inside range", input: 128, want: 128},
		{name: "above max uses max", input: 512, want: 256},
		{name: "min value", input: 16, want: 16},
		{name: "max value", input: 256, want: 256},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := limits.ClampMemory(tt.input)
			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}
