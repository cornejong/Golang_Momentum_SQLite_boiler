package dist // This file will be moved into the distribution on build. Therefore we need to define the package as 'dist'.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
)

//go:embed .vite/manifest.json
var ManifestJson []byte

var FrontendEntryPoint string

func init() {
	entry, err := getEntryFromViteManifest(ManifestJson)

	if err != nil {
		log.Fatalf("Error parsing manifest: %v", err)
	}

	FrontendEntryPoint = entry
}

type ViteManifestEntry struct {
	File           string   `json:"file"`
	Name           string   `json:"name"`
	Src            string   `json:"src,omitempty"`
	IsEntry        bool     `json:"isEntry,omitempty"`
	DynamicImports []string `json:"dynamicImports,omitempty"`
	Imports        []string `json:"imports,omitempty"`
}

func getEntryFromViteManifest(data []byte) (string, error) {
	var manifest map[string]ViteManifestEntry
	if err := json.Unmarshal(data, &manifest); err != nil {
		return "", err
	}

	for _, entry := range manifest {
		if entry.IsEntry {
			return entry.File, nil
		}
	}

	return "", fmt.Errorf("no entry point found")
}
