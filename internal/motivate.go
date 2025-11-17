package internal

import (
	"math/rand"
	"time"

	"github.com/spf13/cobra"
)

var motivations = []string{
	"You're doing amazing! Keep coding! 💪",
	"Every bug you fix makes you stronger! 🚀",
	"Your code is poetry in motion! ✨",
	"Debug like a champion today! 🏆",
	"You're one commit away from greatness! 🌟",
	"Believe in your code, it believes in you! 💖",
}

var MotivateCommand = &cobra.Command{
	Use:   "motivate",
	Short: "Get a motivational message for coding",
	Run: func(cmd *cobra.Command, args []string) {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		motivation := motivations[r.Intn(len(motivations))]
		cmd.Printf("\n🎯 %s\n\n", motivation)
	},
}
