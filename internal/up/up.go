package up

import (
	"devsync/internal/utils"
	"os"
	"os/exec"
	"devsync/internal/crypto"
	"devsync/internal/bins"
)

func Run(args []string) {
	noUnseal := false

	// Parse flags
	for _, arg := range args {
		if arg == "--no-unseal" {
			noUnseal = true
		}
	}

	// 1. Check .devsync exists
	if _, err := os.Stat(".devsync"); os.IsNotExist(err) {
		utils.Info("DevSync not initialized. Run 'devsync init' first.")
		return
	}

	// 2. Check runtime.json
	if _, err := os.Stat(".devsync/runtime.json"); os.IsNotExist(err) {
		utils.Info("No runtime found. Run 'devsync capture' first.")
		return
	}

	// 3. Install dependencies
	utils.Info("Installing dependencies...")

	cmd := exec.Command("npm", "install")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// restore custom binaries
	bins.Restore()

	err := cmd.Run()
	if err != nil {
		utils.Warn("Failed to install dependencies")
		return
	}

	utils.Info("Dependencies installed")

	// 4. Handle env restoration
	if noUnseal {
		utils.Warn("Skipping environment restoration (--no-unseal)")
		utils.Info("DevSync setup complete")
		return
	}

	if _, err := os.Stat(".devsync/env.enc"); os.IsNotExist(err) {
		utils.Warn("No encrypted environment found. Skipping .env setup.")
		utils.Info("DevSync setup complete")
		return
	}

	utils.Info("Restoring environment variables...")
	crypto.UnsealEnv()

	utils.Info("DevSync setup complete")
}
