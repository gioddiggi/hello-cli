package internal

import (
	"github.com/spf13/cobra"
)

var (
	Version        = "1.0.0"
	VersionCommand = &cobra.Command{
		Use:   "version",
		Short: "Display the CLI version",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Printf("hello-cli version %s 🚀\n", Version)
		},
	}
)
