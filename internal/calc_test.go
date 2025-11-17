package internal

import "testing"

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		numbers  []string
		expected int
		wantErr  bool
	}{
		{
			name:     "add two positive numbers",
			numbers:  []string{"5", "3"},
			expected: 8,
			wantErr:  false,
		},
		{
			name:     "add multiple numbers",
			numbers:  []string{"1", "2", "3", "4"},
			expected: 10,
			wantErr:  false,
		},
		{
			name:     "add with negative numbers",
			numbers:  []string{"10", "-5"},
			expected: 5,
			wantErr:  false,
		},
		{
			name:     "invalid number",
			numbers:  []string{"5", "abc"},
			expected: 0,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Add(tt.numbers...)
			if (err != nil) != tt.wantErr {
				t.Errorf("Add() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if result != tt.expected {
				t.Errorf("Add() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestMultiply(t *testing.T) {
	tests := []struct {
		name     string
		numbers  []string
		expected int
		wantErr  bool
	}{
		{
			name:     "multiply two numbers",
			numbers:  []string{"5", "3"},
			expected: 15,
			wantErr:  false,
		},
		{
			name:     "multiply multiple numbers",
			numbers:  []string{"2", "3", "4"},
			expected: 24,
			wantErr:  false,
		},
		{
			name:     "multiply with zero",
			numbers:  []string{"5", "0"},
			expected: 0,
			wantErr:  false,
		},
		{
			name:     "multiply with negative",
			numbers:  []string{"5", "-2"},
			expected: -10,
			wantErr:  false,
		},
		{
			name:     "invalid number",
			numbers:  []string{"5", "xyz"},
			expected: 0,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Multiply(tt.numbers...)
			if (err != nil) != tt.wantErr {
				t.Errorf("Multiply() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if result != tt.expected {
				t.Errorf("Multiply() = %v, want %v", result, tt.expected)
			}
		})
	}
}
