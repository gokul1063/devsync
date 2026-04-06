package analyze

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

type Output struct {
	Binaries []string `json:"binaries"`
}

var execRegex = regexp.MustCompile(`execve\("([^"]+)"`)

func Run() {
	file, err := os.Open(".devsync/trace.log")
	if err != nil {
		fmt.Println("No trace.log found. Run devsync record first.")
		return
	}
	defer file.Close()

	binSet := make(map[string]bool)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		match := execRegex.FindStringSubmatch(line)
		if len(match) > 1 {
			path := match[1]

			// filter
			if isValidPath(path) {
				binSet[path] = true
			}
		}
	}

	var bins []string
	for k := range binSet {
		bins = append(bins, k)
	}

	out := Output{Binaries: bins}

	writeJSON(".devsync/binaries.json", out)

	fmt.Println("Binaries extracted → .devsync/binaries.json")
}

func isValidPath(p string) bool {
	skip := []string{"/proc", "/dev", "/sys"}
	for _, s := range skip {
		if len(p) >= len(s) && p[:len(s)] == s {
			return false
		}
	}
	return true
}

func writeJSON(path string, data interface{}) {
	file, _ := os.Create(path)
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	enc.Encode(data)
}
