package internal

import (
	"math/rand"
	"time"

	"github.com/spf13/cobra"
)

var fortunes = []string{
	"Your next pull request will be merged without comments! 🎉",
	"A senior developer will praise your code today! 👏",
	"You will solve that bug in the next 10 minutes! ⏰",
	"Your code review will be surprisingly pleasant! 😊",
	"Stack Overflow will have the exact answer you need! 📚",
	"Your tests will all pass on the first try! ✅",
}

var FortuneCommand = &cobra.Command{
	Use:   "fortune",
	Short: "Get your coding fortune for today",
	Run: func(cmd *cobra.Command, args []string) {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		fortune := fortunes[r.Intn(len(fortunes))]
		cmd.Printf("\n🔮 Your Fortune: %s\n\n", fortune)
	},
}
