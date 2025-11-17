package internal

import (
	"math/rand"
	"time"

	"github.com/spf13/cobra"
)

var quotes = []string{
	"The only way to do great work is to love what you do. - Steve Jobs",
	"Code is like humor. When you have to explain it, it's bad. - Cory House",
	"First, solve the problem. Then, write the code. - John Johnson",
	"Experience is the name everyone gives to their mistakes. - Oscar Wilde",
	"In order to be irreplaceable, one must always be different. - Coco Chanel",
}

var QuoteCommand = &cobra.Command{
	Use:   "quote",
	Short: "Display a random inspirational quote",
	Run: func(cmd *cobra.Command, args []string) {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		quote := quotes[r.Intn(len(quotes))]
		cmd.Printf("\n💡 %s\n\n", quote)
	},
}
