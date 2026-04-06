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
	// 1. Validate Node project
	if !utils.IsGitRepo() {
		utils.Warn("Not a Git repository. It is recommended to use DevSync inside a Git repo.")

	}

	if _, err := os.Stat("package.json"); os.IsNotExist(err) {
		utils.Error("Not a Node.js project (package.json missing)")
		return
	}

	// 2. Create .devsync directory
	err := os.Mkdir(".devsync", 0755)
	if err != nil && !os.IsExist(err) {
		utils.Error("Error creating .devsync:", err)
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
		utils.Error("Error writing", path)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(data)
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
