package internal

import (
	"github.com/spf13/cobra"
)

var (
	goodbyeName    string
	formal         bool
	GoodbyeCommand = &cobra.Command{
		Use:   "goodbye",
		Short: "Say goodbye to someone",
		Run: func(cmd *cobra.Command, args []string) {
			farewell := "Goodbye, %s! 👋\n"
			if formal {
				farewell = "Farewell, %s. It was a pleasure. 🎩\n"
			}
			cmd.Printf(farewell, goodbyeName)
		},
	}
)

func init() {
	GoodbyeCommand.Flags().StringVarP(&goodbyeName, "name", "n", "friend", "Name of the person to say goodbye to")
	GoodbyeCommand.Flags().BoolVarP(&formal, "formal", "f", false, "Use a formal farewell")
}
