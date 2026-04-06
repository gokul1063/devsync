package shell

import (
	"os"
	"os/exec"
)

func Run() {
	devsyncBin := ".devsync/bin"

	currentPath := os.Getenv("PATH")
	newPath := devsyncBin + ":" + currentPath

	cmd := exec.Command("bash")

	cmd.Env = append(os.Environ(),
		"PATH="+newPath,
	)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.Run()
}
