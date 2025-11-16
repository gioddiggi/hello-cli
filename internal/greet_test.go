package internal

import (
	"bytes"
	"testing"
)

func TestGreetCommand(t *testing.T) {
	testCases := []struct {
		name           string
		args           []string
		expectedOutput string
	}{
		{
			name:           "Default greetings",
			args:           []string{},
			expectedOutput: "Hello, world! 👋\n",
		},
		{
			name:           "Custom name with flag",
			args:           []string{"--name", "Alice"},
			expectedOutput: "Hello, Alice! 👋\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := GreetCommand

			var buf bytes.Buffer
			cmd.SetOut(&buf)
			cmd.SetErr(&buf)
			cmd.SetArgs(tc.args)

			cmd.Execute()

			output := buf.String()

			if output != tc.expectedOutput {
				t.Errorf("Expected output %q, got %q", tc.expectedOutput, output)
			}
		})
	}
}
