package internal

import (
	"github.com/spf13/cobra"
)

var (
	name         string
	GreetCommand = &cobra.Command{
		Use:   "greet",
		Short: "Print a personalized greeting message",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Printf("Hello, %s! 👋\n", name)
		},
	}
)

func init() {
	GreetCommand.Flags().StringVarP(&name, "name", "n", "world", "Name of the person to greet")
}
