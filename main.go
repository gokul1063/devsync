package main

import (
	"fmt"
	"os"

	"devsync/cmd"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: devsync <command>")
		return
	}

	switch os.Args[1] {
	case "init":
		cmd.Init()
	case "capture":
		cmd.Capture()
	case "up":
		cmd.Up()
	case "seal-env":
		cmd.SealEnv()
	default:
		fmt.Println("Unknown command:", os.Args[1])
	}
}
