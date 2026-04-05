package main

import (
	"fmt"
	"os"

	"devsync/cmd"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: devsync <command> [options]")
		return
	}

	command := os.Args[1]
	// flags and options 
	args := os.Args[2:] 

	switch command {
	case "init":
		cmd.Init(args)
	case "capture":
		cmd.Capture(args)
	case "up":
		cmd.Up(args)
	case "seal-env":
		cmd.SealEnv(args)
	default:
		fmt.Println("Unknown command:", command)
	}
}
 

