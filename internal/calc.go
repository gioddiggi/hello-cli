package internal

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var CalcCommand = &cobra.Command{
	Use:   "calc",
	Short: "Simple calculator commands",
}

var addCmd = &cobra.Command{
	Use:   "add [numbers...]",
	Short: "Add numbers together",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		result, err := Add(args...)
		if err != nil {
			cmd.PrintErrf("Error: %v\n", err)
			return
		}
		cmd.Printf("Result: %d\n", result)
	},
}

var multiplyCmd = &cobra.Command{
	Use:   "multiply [numbers...]",
	Short: "Multiply numbers together",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		result, err := Multiply(args...)
		if err != nil {
			cmd.PrintErrf("Error: %v\n", err)
			return
		}
		cmd.Printf("Result: %d\n", result)
	},
}

func init() {
	CalcCommand.AddCommand(addCmd)
	CalcCommand.AddCommand(multiplyCmd)
}

// Add sums all provided numbers
func Add(numbers ...string) (int, error) {
	sum := 0
	for _, numStr := range numbers {
		num, err := strconv.Atoi(numStr)
		if err != nil {
			return 0, fmt.Errorf("invalid number: %s", numStr)
		}
		sum += num
	}
	return sum, nil
}

// Multiply multiplies all provided numbers
func Multiply(numbers ...string) (int, error) {
	if len(numbers) == 0 {
		return 0, fmt.Errorf("no numbers provided")
	}

	product := 1
	for _, numStr := range numbers {
		num, err := strconv.Atoi(numStr)
		if err != nil {
			return 0, fmt.Errorf("invalid number: %s", numStr)
		}
		product *= num
	}
	return product, nil
}
