package main

import (
	"fmt"
	"reflection/solution"
)

func main() {
	input := map[string]any{"success": true}

	type ResultInfo struct {
		Success bool
	}

	output := new(ResultInfo)

	err := solution.I2s(input, output)
	if err != nil {
		fmt.Println("ERR =", err)
	} else {
		fmt.Println("OUTPUT =", *output)
	}
}
