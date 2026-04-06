package up

import (
	"devsync/internal/bins"
	"devsync/internal/crypto"
	"devsync/internal/utils"
	"os"
	"os/exec"
)

func Run(args []string) {
	noUnseal := false

	// flags parsing
	for _, arg := range args {
		if arg == "--no-unseal" {
			noUnseal = true
		}
	}

	// 1. .devsync exists ?
	if _, err := os.Stat(".devsync"); os.IsNotExist(err) {
		utils.Info("DevSync not initialized. Run 'devsync init' first.")
		return
	}

	// 2. check runtime.json 
	if _, err := os.Stat(".devsync/runtime.json"); os.IsNotExist(err) {
		utils.Warn("No runtime.json found. Continuing...")
	}

	// 3. install dependencies.. 
	utils.Info("Installing dependencies...")

	cmd := exec.Command("npm", "install")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		utils.Warn("Failed to install dependencies")
		return
	}

	utils.Info("Dependencies installed")

	// 4. Handle decryption
	if noUnseal {
		utils.Warn("Skipping decryption (--no-unseal)")
		utils.Info("DevSync setup complete")
		return
	}

	utils.Info("Decrypting project files...")

	crypto.UnsealAll()
	crypto.UnsealBins()

	bins.Restore()

	utils.Info("DevSync setup complete")
}
