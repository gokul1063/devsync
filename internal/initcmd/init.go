package initcmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func Run() {
	// 1. Validate Node project
	if _, err := os.Stat("package.json"); os.IsNotExist(err) {
		fmt.Println("Not a Node.js project (package.json missing)")
		return
	}

	// 2. Create .devsync directory
	err := os.Mkdir(".devsync", 0755)
	if err != nil && !os.IsExist(err) {
		fmt.Println("Error creating .devsync:", err)
		return
	}

	// 3. Create config.json
	config := map[string]interface{}{
		"projectName": getProjectName(),
		"language":    "node",
		"version":     "0.1",
		"autoUnseal":  true,
	}

	writeJSON(".devsync/config.json", config)

	// 4. Create meta.json
	meta := map[string]interface{}{
		"createdAt":      time.Now().Format(time.RFC3339),
		"devsyncVersion": "0.1",
	}

	writeJSON(".devsync/meta.json", meta)

	// 5. Update .gitignore
	updateGitignore()

	// 6. Generate .env.example
	generateEnvExample()

	fmt.Println("DevSync initialized")
	fmt.Println("Next step: devsync capture")
}

func getProjectName() string {
	dir, _ := os.Getwd()
	return filepath.Base(dir)
}

func writeJSON(path string, data interface{}) {
	file, err := os.Create(path)
	if err != nil {
		fmt.Println("Error writing", path)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(data)
}

func updateGitignore() {
	content := "\n.env\n.devsync/env.enc\n"

	file, err := os.OpenFile(".gitignore", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error updating .gitignore")
		return
	}
	defer file.Close()

	file.WriteString(content)
}

func generateEnvExample() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}

	lines := string(data)
	output := ""

	for _, line := range splitLines(lines) {
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		key := line
		if i := indexOf(line, '='); i != -1 {
			key = line[:i]
		}
		output += key + "=\n"
	}

	os.WriteFile(".env.example", []byte(output), 0644)
}

func splitLines(s string) []string {
	return strings.Split(s, "\n")
}

func indexOf(s string, ch byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == ch {
			return i
		}
	}
	return -1
}
