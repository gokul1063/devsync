package initcmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"devsync/internal/utils"
)

func Run() {
	// 0. Re-init check
	if _, err := os.Stat(".devsync"); err == nil {
		utils.Warn("DevSync already initialized")
		return
	}

	// 1. Git check
	if !utils.IsGitRepo() {
		utils.Warn("Not a Git repository. It is recommended to use DevSync inside a Git repo.")
	}

	// 2. Validate Node project
	if _, err := os.Stat("package.json"); os.IsNotExist(err) {
		utils.Error("Not a Node.js project (package.json missing)")
		return
	}

	// 3. Create .devsync directory
	err := os.Mkdir(".devsync", 0755)
	if err != nil {
		utils.Error("Failed to create .devsync directory")
		return
	}

	// 4. Create config.json
	config := map[string]interface{}{
		"projectName": getProjectName(),
		"language":    "node",
		"version":     "0.1",
		"autoUnseal":  true,
	}

	writeJSON(".devsync/config.json", config)

	// 5. Create meta.json
	meta := map[string]interface{}{
		"createdAt":      time.Now().Format(time.RFC3339),
		"devsyncVersion": "0.1",
	}

	writeJSON(".devsync/meta.json", meta)

	// 6. Update .gitignore
	updateGitignore()

	// 7. Generate .env.example
	generateEnvExample()

	utils.Info("DevSync initialized")
	utils.Info("Next step: devsync capture")
}

func getProjectName() string {
	dir, _ := os.Getwd()
	return filepath.Base(dir)
}

func writeJSON(path string, data interface{}) {
	file, err := os.Create(path)
	if err != nil {
		utils.Error("Failed to create " + path)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	err = encoder.Encode(data)
	if err != nil {
		utils.Error("Failed to write " + path)
	}
}

func updateGitignore() {
	existing := ""

	data, err := os.ReadFile(".gitignore")
	if err == nil {
		existing = string(data)
	}

	toAdd := []string{
		".env",
	}

	file, err := os.OpenFile(".gitignore", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		utils.Error("Error updating .gitignore")
		return
	}
	defer file.Close()

	for _, entry := range toAdd {
		if !containsLine(existing, entry) {
			file.WriteString(entry + "\n")
		}
	}
}

func containsLine(content, line string) bool {
	for _, l := range strings.Split(content, "\n") {
		if strings.TrimSpace(l) == line {
			return true
		}
	}
	return false
}

func generateEnvExample() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}

	lines := strings.Split(string(data), "\n")
	output := ""

	for _, line := range lines {
		if len(line) == 0 || line[0] == '#' {
			continue
		}

		key := line
		if i := strings.Index(line, "="); i != -1 {
			key = line[:i]
		}

		output += key + "=\n"
	}

	err = os.WriteFile(".env.example", []byte(output), 0644)
	if err != nil {
		utils.Error("Failed to write .env.example")
	}
}
