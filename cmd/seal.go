package cmd

import "devsync/internal/crypto"

func SealEnv(args []string) {
	crypto.SealEnv()
}
