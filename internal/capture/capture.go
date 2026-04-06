package capture

import (
	"encoding/json"
	"fmt"
	"os"
)

type PackageJSON struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

type Runtime struct {
	Node struct {
		Version string `json:"version"`
	} `json:"node"`
	Dependencies map[string]string `json:"dependencies"`
}

func Run() {
	// 1. Check .devsync exists
	if _, err := os.Stat(".devsync"); os.IsNotExist(err) {
		fmt.Println("DevSync not initialized. Run 'devsync init' first.")
		return
	}

	// 2. Read package.json
	data, err := os.ReadFile("package.json")
	if err != nil {
		fmt.Println("Error reading package.json")
		return
	}

	var pkg PackageJSON
	err = json.Unmarshal(data, &pkg)
	if err != nil {
		fmt.Println("Invalid package.json")
		return
	}

	// 3. Build runtime object
	var runtime Runtime
	runtime.Node.Version = "unknown" // can improve later

	runtime.Dependencies = make(map[string]string)

	// Copy dependencies
	for k, v := range pkg.Dependencies {
		runtime.Dependencies[k] = v
	}

	// Optional: include devDependencies (you can change later)
	for k, v := range pkg.DevDependencies {
		runtime.Dependencies[k] = v
	}

	// 4. Write runtime.json
	file, err := os.Create(".devsync/runtime.json")
	if err != nil {
		fmt.Println("Error creating runtime.json")
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(runtime)

	fmt.Println("Environment captured successfully")
}
