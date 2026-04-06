package up

import (
	"fmt"
	"os"
	"os/exec"
)

func Run(args []string) {
	noUnseal := false

	for _, arg := range args {
		if arg == "--no-unseal" {
			noUnseal = true
		}
	}

	// 1. Check .devsync exists
	if _, err := os.Stat(".devsync"); os.IsNotExist(err) {
		fmt.Println("DevSync not initialized. Run 'devsync init' first.")
		return
	}

	// 2. Check runtime.json
	if _, err := os.Stat(".devsync/runtime.json"); os.IsNotExist(err) {
		fmt.Println("No runtime found. Run 'devsync capture' first.")
		return
	}

	// 3. Install dependencies
	fmt.Println("Installing dependencies...")

	cmd := exec.Command("npm", "install")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Println("Failed to install dependencies")
		return
	}

	fmt.Println("Dependencies installed")

	// 4. Handle env restoration
	if noUnseal {
		fmt.Println("Skipping environment restoration (--no-unseal)")
		return
	}

	if _, err := os.Stat(".devsync/env.enc"); os.IsNotExist(err) {
		fmt.Println("No encrypted environment found. Skipping .env setup.")
		return
	}

	// Call decrypt (we implement in Phase 5)
	fmt.Println("Restoring environment variables...")
	fmt.Println("Note: Decryption not implemented yet")

	fmt.Println("DevSync setup complete")
}
