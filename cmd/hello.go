package cmd

import (
	"github.com/gioddiggi/hello-cli/internal"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "hello",
	Short: "A simple Go CLI to greet the world 🌍",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(internal.GreetCommand)
	rootCmd.AddCommand(internal.QuoteCommand)
	rootCmd.AddCommand(internal.VersionCommand)
	rootCmd.AddCommand(internal.GoodbyeCommand)
	rootCmd.AddCommand(internal.JokeCommand)
	rootCmd.AddCommand(internal.FortuneCommand)
	rootCmd.AddCommand(internal.MotivateCommand)
	rootCmd.AddCommand(internal.CalcCommand)
}
