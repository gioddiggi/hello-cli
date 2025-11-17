package internal

import (
	"math/rand"
	"time"

	"github.com/spf13/cobra"
)

var jokes = []string{
	"Why do programmers prefer dark mode? Because light attracts bugs! 🐛",
	"How many programmers does it take to change a light bulb? None, that's a hardware problem! 💡",
	"Why do Java developers wear glasses? Because they don't C#! 👓",
	"What's a programmer's favorite hangout place? Foo Bar! 🍺",
	"Why did the developer go broke? Because he used up all his cache! 💸",
}

var JokeCommand = &cobra.Command{
	Use:   "joke",
	Short: "Tell a random programming joke",
	Run: func(cmd *cobra.Command, args []string) {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		joke := jokes[r.Intn(len(jokes))]
		cmd.Printf("\n😄 %s\n\n", joke)
	},
}
