package internal

import (
	"github.com/spf13/cobra"
)

var (
	name         string
	enthusiastic bool
	GreetCommand = &cobra.Command{
		Use:   "greet",
		Short: "Print a personalized greeting message",
		Run: func(cmd *cobra.Command, args []string) {
			greeting := "Hello, %s! 👋\n"
			if enthusiastic {
				greeting = "Hello, %s!!! 🎉👋\n"
			}
			cmd.Printf(greeting, name)
		},
	}
)

func init() {
	GreetCommand.Flags().StringVarP(&name, "name", "n", "world", "Name of the person to greet")
	GreetCommand.Flags().BoolVarP(&enthusiastic, "enthusiastic", "e", false, "Make the greeting more enthusiastic")
}
