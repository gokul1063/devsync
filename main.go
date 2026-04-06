package main

import (
	"fmt"
	"os"

	"devsync/cmd"
	"devsync/internal/help"
	"devsync/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		help.ShowMainHelp()
		return
	}

	command := os.Args[1]
	args := os.Args[2:]

	// Handle global help
	if command == "help" {
		help.ShowMainHelp()
		return
	}

	// Handle --help flag
	for _, arg := range args {
		if arg == "--help" {
			help.ShowCommandHelp(command)
			return
		}
	}

	switch command {
	case "version":
		version.Show()
	case "init":
		cmd.Init(args)
	case "capture":
		cmd.Capture(args)
	case "up":
		cmd.Up(args)
	case "seal-env":
		cmd.SealEnv(args)
	case "record":
		cmd.Record(args)
	case "analyze":
		cmd.Analyze(args)
	case "capture-bins":
		cmd.CaptureBins(args)
	case "shell":
		cmd.Shell(args)
	default:
		fmt.Println("Unknown command:", command)
		help.ShowMainHelp()
	}
}
