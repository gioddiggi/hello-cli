package main

import (
	"fmt"

	"github.com/gioddiggi/hello-cli/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Println("Error : ", err)
	}
}
