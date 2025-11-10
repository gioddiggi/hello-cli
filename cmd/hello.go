package cmd

import (
	"github.com/gioddiggi/hello-cli/internal"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "hello",
	Short: "A simpleGo CLI to greet the world 🌍",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(internal.GreetCommand)
}
