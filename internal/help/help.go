package help

import "fmt"

func ShowMainHelp() {
	fmt.Println("DevSync - Environment Sync Tool")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  devsync <command> [options]")
	fmt.Println("")
	fmt.Println("Available Commands:")
	fmt.Println("  init        Initialize DevSync in project")
	fmt.Println("  capture     Capture project dependencies")
	fmt.Println("  seal-env    Encrypt .env file")
	fmt.Println("  up          Recreate environment")
	fmt.Println("  help        Show help information")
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
		fmt.Println("devsync up [--no-unseal]")
		fmt.Println("Recreate environment and install dependencies")
		fmt.Println("")
		fmt.Println("Options:")
		fmt.Println("  --no-unseal    Skip restoring .env from encrypted file")

	default:
		fmt.Println("Unknown command:", cmd)
	}
}
