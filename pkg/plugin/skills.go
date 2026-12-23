package plugin

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"sigs.k8s.io/yaml"

	"github.com/convexio/observability-analyst/pkg/api"
)

// Custom skills larger than Grafana's 64 KiB jsonData limit can be served from
// a remote HTTP(S) .tar.gz bundle configured via skillsBundleUrl (with optional
// Authorization header in secureJsonData.skillsBundleAuthHeader).
//
// Archive layout (an optional single top-level wrapper directory, such as a
// GitHub or GitLab archive root, is stripped automatically):
//
//	<name>/SKILL.md
//	<name>/references/*.md (also templates/, assets/, scripts/)
const (
	maxSkillsArchiveBytes = 16 << 20
	maxBundleSkills       = 100
	maxSkillFileBytes     = 64 << 10
	maxSkillResources     = 100
	maxSkillResourceBytes = 256 << 10
	maxSkillsTotalBytes   = 8 << 20
	maxSkillResourceDepth = 8
	skillsFetchTimeout    = 15 * time.Second
)

var (
	skillNamePattern        = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,62}[a-z0-9])?$`)
	skillResourceDirs       = map[string]bool{"assets": true, "references": true, "scripts": true, "templates": true}
	skillResourceExtensions = map[string]bool{
		".css": true, ".csv": true, ".jq": true, ".json": true, ".jsonnet": true, ".libsonnet": true,
		".md": true, ".promql": true, ".py": true, ".sh": true, ".ts": true, ".tsx": true, ".txt": true,
		".yaml": true, ".yml": true,
	}
)

func (a *App) handleSkills(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	bundleURL := strings.TrimSpace(a.settings.SkillsBundleURL)
	if bundleURL == "" {
		writeJSON(w, http.StatusOK, api.SkillsResponse{Skills: []api.Skill{}})
		return
	}
	ctx, cancel := context.WithTimeout(req.Context(), skillsFetchTimeout)
	defer cancel()
	response := a.loadSkillsBundle(ctx, bundleURL, a.settings.SkillsBundleAuthHeader)
	for _, skillErr := range response.Errors {
		log.DefaultLogger.Warn("Skipped custom skill file", "path", skillErr.Path, "error", skillErr.Error)
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *App) loadSkillsBundle(ctx context.Context, rawURL, authHeader string) api.SkillsResponse {
	response := api.SkillsResponse{Configured: true, Skills: []api.Skill{}}
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		response.Errors = append(response.Errors, api.SkillError{Path: ".", Error: "skillsBundleUrl must be an http:// or https:// URL"})
		return response
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		response.Errors = append(response.Errors, api.SkillError{Path: ".", Error: err.Error()})
		return response
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	client := a.httpClient
	if client == nil {
		client = &http.Client{Timeout: skillsFetchTimeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		response.Errors = append(response.Errors, api.SkillError{Path: ".", Error: err.Error()})
		return response
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		response.Errors = append(response.Errors, api.SkillError{Path: ".", Error: fmt.Sprintf("HTTP %d fetching skills bundle", resp.StatusCode)})
		return response
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSkillsArchiveBytes+1))
	if err != nil {
		response.Errors = append(response.Errors, api.SkillError{Path: ".", Error: err.Error()})
		return response
	}
	if int64(len(data)) > maxSkillsArchiveBytes {
		response.Errors = append(response.Errors, api.SkillError{Path: ".", Error: fmt.Sprintf("skills bundle exceeds %d bytes", maxSkillsArchiveBytes)})
		return response
	}
	return loadSkillsTarGz(data)
}

type archiveEntry struct {
	relPath string
	data    []byte
	err     error
}

func loadSkillsTarGz(archive []byte) api.SkillsResponse {
	response := api.SkillsResponse{Configured: true, Skills: []api.Skill{}}
	fail := func(p string, err error) {
		response.Errors = append(response.Errors, api.SkillError{Path: p, Error: err.Error()})
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		fail(".", fmt.Errorf("invalid gzip archive: %w", err))
		return response
	}
	defer func() { _ = gz.Close() }()

	tr := tar.NewReader(gz)
	var rawEntries []archiveEntry
	var totalRead int64
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			fail(".", fmt.Errorf("invalid tar archive: %w", err))
			return response
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		cleaned, ok := cleanArchivePath(hdr.Name)
		if !ok {
			continue
		}
		limit := int64(maxSkillResourceBytes)
		if path.Base(cleaned) == "SKILL.md" {
			limit = maxSkillFileBytes
		}
		content, err := io.ReadAll(io.LimitReader(tr, limit+1))
		if err != nil {
			rawEntries = append(rawEntries, archiveEntry{relPath: cleaned, err: err})
			continue
		}
		if int64(len(content)) > limit {
			rawEntries = append(rawEntries, archiveEntry{relPath: cleaned, err: fmt.Errorf("larger than %d bytes", limit)})
			continue
		}
		totalRead += int64(len(content))
		if totalRead > maxSkillsTotalBytes*2 {
			fail(".", fmt.Errorf("archive uncompressed text exceeds safety limit"))
			return response
		}
		rawEntries = append(rawEntries, archiveEntry{relPath: cleaned, data: content})
	}

	entries := stripCommonArchiveRoot(rawEntries)
	bySkill := map[string][]archiveEntry{}
	var skillNames []string
	for _, entry := range entries {
		slash := strings.IndexByte(entry.relPath, '/')
		if slash <= 0 {
			continue
		}
		dirName := entry.relPath[:slash]
		if strings.HasPrefix(dirName, ".") {
			continue
		}
		rest := entry.relPath[slash+1:]
		if _, exists := bySkill[dirName]; !exists {
			skillNames = append(skillNames, dirName)
		}
		bySkill[dirName] = append(bySkill[dirName], archiveEntry{relPath: rest, data: entry.data, err: entry.err})
	}
	sort.Strings(skillNames)

	total := 0
	for _, dirName := range skillNames {
		if len(response.Skills) == maxBundleSkills {
			fail(dirName, fmt.Errorf("more than %d skills; the rest are skipped", maxBundleSkills))
			break
		}
		skill, size, errs := buildSkillFromEntries(dirName, bySkill[dirName])
		for _, skillErr := range errs {
			fail(skillErr.Path, errors.New(skillErr.Error))
		}
		if skill == nil {
			continue
		}
		if total+size > maxSkillsTotalBytes {
			fail(dirName, fmt.Errorf("the skills exceed %d bytes together; this and later skills are skipped", maxSkillsTotalBytes))
			break
		}
		total += size
		response.Skills = append(response.Skills, *skill)
	}
	return response
}

func cleanArchivePath(name string) (string, bool) {
	cleaned := path.Clean(strings.TrimPrefix(strings.ReplaceAll(name, "\\", "/"), "./"))
	cleaned = strings.TrimPrefix(cleaned, "/")
	if cleaned == "" || cleaned == "." || strings.HasPrefix(cleaned, "../") || cleaned == ".." {
		return "", false
	}
	for _, seg := range strings.Split(cleaned, "/") {
		if seg == "" || seg == ".." || strings.HasPrefix(seg, ".") {
			return "", false
		}
	}
	return cleaned, true
}

// stripCommonArchiveRoot removes a single shared top-level wrapper directory
// (e.g. "repo-main/" from GitHub/GitLab tarballs) when it is not itself a skill.
func stripCommonArchiveRoot(entries []archiveEntry) []archiveEntry {
	if len(entries) == 0 {
		return entries
	}
	var root string
	for _, e := range entries {
		slash := strings.IndexByte(e.relPath, '/')
		if slash <= 0 {
			return entries
		}
		prefix := e.relPath[:slash]
		rest := e.relPath[slash+1:]
		if root == "" {
			root = prefix
		} else if root != prefix {
			return entries
		}
		if rest == "SKILL.md" {
			return entries
		}
	}
	stripped := make([]archiveEntry, 0, len(entries))
	for _, e := range entries {
		stripped = append(stripped, archiveEntry{
			relPath: e.relPath[len(root)+1:],
			data:    e.data,
			err:     e.err,
		})
	}
	return stripped
}

type skillFrontmatter struct {
	Name                   string               `json:"name"`
	Description            string               `json:"description"`
	DisableModelInvocation bool                 `json:"disable-model-invocation"`
	Activation             *api.SkillActivation `json:"activation"`
}

func buildSkillFromEntries(dirName string, entries []archiveEntry) (*api.Skill, int, []api.SkillError) {
	sort.Slice(entries, func(i, j int) bool { return entries[i].relPath < entries[j].relPath })
	skillFile := path.Join(dirName, "SKILL.md")
	var skillEntry *archiveEntry
	for i := range entries {
		if entries[i].relPath == "SKILL.md" {
			skillEntry = &entries[i]
			break
		}
	}
	if skillEntry == nil {
		return nil, 0, []api.SkillError{{Path: skillFile, Error: "missing SKILL.md"}}
	}
	source, err := decodeSkillText(skillEntry.data, skillEntry.err)
	if err != nil {
		return nil, 0, []api.SkillError{{Path: skillFile, Error: err.Error()}}
	}
	frontmatter, body, err := parseSkillFrontmatter(source)
	if err == nil {
		err = validateSkillFrontmatter(frontmatter, body, dirName)
	}
	if err != nil {
		return nil, 0, []api.SkillError{{Path: skillFile, Error: err.Error()}}
	}
	skill := &api.Skill{
		Name:                   frontmatter.Name,
		Description:            strings.TrimSpace(frontmatter.Description),
		Content:                strings.TrimRight(source, " \t\r\n"),
		DisableModelInvocation: frontmatter.DisableModelInvocation,
		Activation:             frontmatter.Activation,
		Resources:              []api.SkillResource{},
	}
	size := len(skill.Content)
	var errs []api.SkillError
	for _, entry := range entries {
		if entry.relPath == "SKILL.md" {
			continue
		}
		slash := strings.IndexByte(entry.relPath, '/')
		if slash <= 0 || !skillResourceDirs[entry.relPath[:slash]] {
			continue
		}
		if strings.Count(entry.relPath, "/") > maxSkillResourceDepth {
			errs = append(errs, api.SkillError{Path: path.Join(dirName, entry.relPath), Error: fmt.Sprintf("nested more than %d directories deep", maxSkillResourceDepth)})
			continue
		}
		if !skillResourceExtensions[strings.ToLower(path.Ext(entry.relPath))] {
			continue
		}
		if len(skill.Resources) == maxSkillResources {
			errs = append(errs, api.SkillError{Path: path.Join(dirName, entry.relPath), Error: fmt.Sprintf("more than %d resources; the rest are skipped", maxSkillResources)})
			continue
		}
		content, err := decodeSkillText(entry.data, entry.err)
		if err != nil {
			errs = append(errs, api.SkillError{Path: path.Join(dirName, entry.relPath), Error: err.Error()})
			continue
		}
		content = strings.TrimRight(content, " \t\r\n")
		size += len(content)
		skill.Resources = append(skill.Resources, api.SkillResource{Path: entry.relPath, Content: content})
	}
	return skill, size, errs
}

func decodeSkillText(data []byte, readErr error) (string, error) {
	if readErr != nil {
		return "", readErr
	}
	if !utf8.Valid(data) {
		return "", errors.New("not UTF-8 text")
	}
	return string(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))), nil
}

func parseSkillFrontmatter(source string) (skillFrontmatter, string, error) {
	var frontmatter skillFrontmatter
	if !strings.HasPrefix(source, "---\n") {
		return frontmatter, "", fmt.Errorf("SKILL.md must start with YAML frontmatter (---)")
	}
	rest := source[len("---\n"):]
	end := strings.Index(rest, "\n---")
	if end == -1 {
		return frontmatter, "", fmt.Errorf("SKILL.md frontmatter must end with ---")
	}
	body := rest[end+len("\n---"):]
	if newline := strings.IndexByte(body, '\n'); newline >= 0 && strings.TrimSpace(body[:newline]) == "" {
		body = body[newline+1:]
	} else if strings.TrimSpace(body) != "" {
		return frontmatter, "", fmt.Errorf("SKILL.md frontmatter must end with a line of ---")
	}
	if err := yaml.Unmarshal([]byte(rest[:end]), &frontmatter); err != nil {
		return frontmatter, "", fmt.Errorf("invalid frontmatter: %w", err)
	}
	return frontmatter, strings.TrimSpace(body), nil
}

func validateSkillFrontmatter(frontmatter skillFrontmatter, body, dirName string) error {
	switch {
	case !skillNamePattern.MatchString(frontmatter.Name) || strings.Contains(frontmatter.Name, "--"):
		return fmt.Errorf("frontmatter name must be lowercase kebab-case and 2-64 characters")
	case frontmatter.Name != dirName:
		return fmt.Errorf("frontmatter name %q must match the directory name", frontmatter.Name)
	case strings.TrimSpace(frontmatter.Description) == "":
		return fmt.Errorf("frontmatter description is required")
	case len(frontmatter.Description) > 1024:
		return fmt.Errorf("frontmatter description must be 1024 characters or fewer")
	case body == "":
		return fmt.Errorf("SKILL.md body must not be empty")
	}
	return nil
}
