package record

import (
	"fmt"
	"os"
	"os/exec"
)

func Run(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: devsync record -- <command>")
		return
	}

	// ensure .devsync exists
	os.MkdirAll(".devsync", 0755)

	traceFile := ".devsync/trace.log"

	// remove leading "--" if present
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}

	cmdArgs := append([]string{
		"-f",
		"-e", "trace=execve",
		"-o", traceFile,
		"--",
	}, args...)

	cmd := exec.Command("strace", cmdArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	fmt.Println("Recording execution...")

	err := cmd.Run()
	if err != nil {
		fmt.Println("Error running strace")
		return
	}

	fmt.Println("Trace saved to .devsync/trace.log")
}
