package bins

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Data struct {
	Binaries []string `json:"binaries"`
}

type BinEntry struct {
	Name     string `json:"name"`
	Original string `json:"original"`
	Relative string `json:"relative"`
}

func Run() {
	file, err := os.ReadFile(".devsync/binaries.json")
	if err != nil {
		fmt.Println("Run analyze first")
		return
	}

	var data Data
	json.Unmarshal(file, &data)

	custom := []string{}

	for _, b := range data.Binaries {
		if isCustom(b) {
			custom = append(custom, b)
		}
	}

	if len(custom) == 0 {
		fmt.Println("No custom binaries found")
		return
	}

	fmt.Println("Custom binaries:")
	for i, c := range custom {
		fmt.Printf("[%d] %s\n", i+1, c)
	}

	fmt.Println("Enter selection (e.g. 1,2 or all):")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	selected := parseSelection(input, custom)

	os.MkdirAll(".devsync/bin", 0755)

	cwd, _ := os.Getwd()
	manifest := []BinEntry{}

	for _, path := range selected {
		name := filepath.Base(path)
		dest := filepath.Join(".devsync/bin", name)

		copyFile(path, dest)

		absPath, _ := filepath.Abs(path)
		rel, _ := filepath.Rel(cwd, absPath)


		manifest = append(manifest, BinEntry{
			Name:     name,
			Original: path,
			Relative: rel,
		})

		fmt.Println("Copied:", path)
	}

	writeJSON(".devsync/bin-manifest.json", manifest)
}

func isCustom(p string) bool {
	badPrefixes := []string{
		"/usr/",
		"/bin/",
		"/sbin/",
		"/lib/",
		"/lib64/",
		"/snap/",
	}

	for _, prefix := range badPrefixes {
		if strings.HasPrefix(p, prefix) {
			return false
		}
	}

	if strings.Contains(p, "node_modules/.bin") {
		return false
	}

	if strings.Contains(p, ".local/bin") {
		return false
	}

	if strings.Contains(p, "flutter") {
		return false
	}

	base := filepath.Base(p)
	if base == "node" || base == "sh" {
		return false
	}

	return true
}

func parseSelection(input string, list []string) []string {
	if input == "all" {
		return list
	}

	var result []string
	parts := strings.Split(input, ",")

	for _, p := range parts {
		var idx int
		fmt.Sscanf(p, "%d", &idx)
		if idx > 0 && idx <= len(list) {
			result = append(result, list[idx-1])
		}
	}
	return result
}

func copyFile(src, dst string) {
	data, err := os.ReadFile(src)
	if err != nil {
		return
	}
	os.WriteFile(dst, data, 0755)
}

func writeJSON(path string, data interface{}) {
	file, _ := os.Create(path)
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	enc.Encode(data)
}
