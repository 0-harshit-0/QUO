package tab

import (
	"os"
	"path/filepath"

	"charm.land/glamour/v2"
)

func renderFile(pagePath string) ([]byte, error) {
	info, err := os.Stat(pagePath)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		pagePath = filepath.Join(pagePath, "index.md")
	}

	source, err := os.ReadFile(pagePath)
	if err != nil {
		return nil, err
	}

	rendered, err := glamour.Render(string(source), "dark")
	if err != nil {
		return nil, err
	}

	return []byte(rendered), nil
}
