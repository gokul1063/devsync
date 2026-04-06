package utils

import "os"

func IsGitRepo() bool {
	_, err := os.Stat(".git")
	return err == nil
}
