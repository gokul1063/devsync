package cmd

import "devsync/internal/crypto"

func SealEnv(args []string) {
	crypto.SealAll()
	crypto.SealBins()
}
