package help

import "fmt"

func ShowMainHelp() {
	fmt.Println("DevSync - Environment Sync Tool")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  devsync <command> [options]")
	fmt.Println("")
	fmt.Println("Available Commands:")
	fmt.Println("  init          Initialize DevSync in project")
	fmt.Println("  capture       Capture project dependencies")
	fmt.Println("  seal-env      Encrypt .env file")
	fmt.Println("  up            Recreate environment")
	fmt.Println("  record        Record runtime binary usage")
	fmt.Println("  analyze       Analyze trace and extract binaries")
	fmt.Println("  capture-bins  Capture custom binaries")
	fmt.Println("  shell         Start isolated shell with DevSync environment")
	fmt.Println("  version       Show DevSync version")
	fmt.Println("  help          Show help information")
	fmt.Println("")
	fmt.Println("Use 'devsync <command> --help' for more details")
}


func ShowCommandHelp(cmd string) {
	switch cmd {

	case "init":
		fmt.Println("devsync init")
		fmt.Println("Initialize DevSync in the current Node.js project")

	case "capture":
		fmt.Println("devsync capture")
		fmt.Println("Capture dependencies into .devsync/runtime.json")

	case "seal-env":
		fmt.Println("devsync seal-env")
		fmt.Println("Encrypt .env into .devsync/env.enc")

	case "up":
		fmt.Println("devsync up")
		fmt.Println("Recreate environment (install deps, restore env, restore binaries)")

	case "record":
		fmt.Println("devsync record -- <command>")
		fmt.Println("Trace runtime execution to capture used binaries")

	case "analyze":
		fmt.Println("devsync analyze")
		fmt.Println("Parse trace.log and extract binary paths")

	case "capture-bins":
		fmt.Println("devsync capture-bins")
		fmt.Println("Select and store custom binaries into .devsync/bin")

	case "shell":
		fmt.Println("devsync shell")
		fmt.Println("Start a temporary shell with DevSync environment")

	case "version":
		fmt.Println("devsync version")
		fmt.Println("Show DevSync version")

	default:
		fmt.Println("Unknown command:", cmd)
	}
}
