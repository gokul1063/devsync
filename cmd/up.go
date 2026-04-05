package cmd

import "fmt"

func Up(args []string) {
	unseal := false

	for _, arg := range args {
		if arg == "--no-unseal"{
			unseal = true
			break
		}
	}

	fmt.Println("Running devsync up")
	fmt.Printf("Unseal: %s", unseal)
}
