package plugin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"sort"
	"strings"

	"github.com/convexio/observability-analyst/pkg/api"
)

// Vendored library packages exposed to the assistant. The session filesystem
// mounts them read-only at /lib/jsonnet/<package>/..., mirroring import paths.
var jsonnetLibPackages = []string{
	"github.com/convexio/pi-dashboard",
	"github.com/grafana/grafonnet",
	"github.com/jsonnet-libs/docsonnet",
	"github.com/jsonnet-libs/xtd",
}

func (a *App) handleJsonnetLibFiles(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body api.JsonnetLibFilesRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, req.Body, 4<<10)).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("invalid request body: %s", err))
		return
	}
	files, err := jsonnetLibFiles(body.Package)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, api.JsonnetLibFilesResponse{Packages: jsonnetLibPackages, Files: files})
}

// jsonnetLibFiles lists the files of all packages, or returns the files of one
// package with their contents. Paths are import paths relative to the vendor root.
func jsonnetLibFiles(pkg string) ([]api.JsonnetLibFile, error) {
	packages := jsonnetLibPackages
	withContent := pkg != ""
	if withContent {
		known := false
		for _, candidate := range jsonnetLibPackages {
			known = known || candidate == pkg
		}
		if !known {
			return nil, fmt.Errorf("unknown package %q; available: %s", pkg, strings.Join(jsonnetLibPackages, ", "))
		}
		packages = []string{pkg}
	}
	files := []api.JsonnetLibFile{}
	var walk func(dir string) error
	walk = func(dir string) error {
		entries, err := jsonnetAssets.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			entryPath := path.Join(dir, entry.Name())
			if entry.IsDir() {
				if err := walk(entryPath); err != nil {
					return err
				}
				continue
			}
			content, err := jsonnetAssets.ReadFile(entryPath)
			if err != nil {
				return err
			}
			file := api.JsonnetLibFile{Path: strings.TrimPrefix(entryPath, jsonnetVendorRoot+"/"), Size: len(content)}
			if withContent {
				text := string(content)
				file.Content = &text
			}
			files = append(files, file)
		}
		return nil
	}
	for _, name := range packages {
		if err := walk(path.Join(jsonnetVendorRoot, name)); err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}
