package bins

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func Restore() {
	data, err := os.ReadFile(".devsync/bin-manifest.json")
	if err != nil {
		return
	}

	var manifest []BinEntry
	json.Unmarshal(data, &manifest)

	for _, entry := range manifest {
		src := filepath.Join(".devsync/bin", entry.Name)
		dst := entry.Relative

		println("Restoring:", entry.Relative)

		if _, err := os.Stat(dst); err == nil {
			continue
		}

		os.MkdirAll(filepath.Dir(dst), 0755)

		content, err := os.ReadFile(src)
		if err != nil {
			continue
		}

		os.WriteFile(dst, content, 0755)
	}
}
