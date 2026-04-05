package cmd

import "fmt"

func Up(args []string) {
	unseal := false

	for _, arg := range args {
		if arg == "--no-seal"{
			unseal = true
			break
		}
	}

	fmt.Println("Running devsync up")
	fmt.Printf("Unseal: %t\n", unseal)
}
