package plugin

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/convexio/observability-analyst/pkg/api"
)

func buildSkillTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0o644,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const runbookSkill = `---
name: team-runbook
description: Use the team incident workflow.
license: internal
activation:
  keywords: [incident, outage]
  explicitOnly: false
---

# Team Runbook

Check service SLOs first.
`

func TestLoadSkillsTarGz(t *testing.T) {
	archive := buildSkillTarGz(t, map[string]string{
		"team-runbook/SKILL.md":                       runbookSkill,
		"team-runbook/references/escalation.md":       "# Escalation\r\n\r\nAfter 15 minutes.\n\n",
		"team-runbook/references/deep/queries.promql": "up == 0\n",
		"team-runbook/references/diagram.png":         "\x89PNG",
		"team-runbook/notes.md":                       "not a resource directory",
		"README.md":                                   "not a skill",
	})

	response := loadSkillsTarGz(archive)

	if !response.Configured || len(response.Errors) != 0 {
		t.Fatalf("unexpected response: %+v", response)
	}
	if len(response.Skills) != 1 {
		t.Fatalf("expected one skill, got %d", len(response.Skills))
	}
	skill := response.Skills[0]
	if skill.Name != "team-runbook" || skill.Description != "Use the team incident workflow." {
		t.Fatalf("unexpected skill: %+v", skill)
	}
	if !strings.HasPrefix(skill.Content, "---\nname: team-runbook") || !strings.HasSuffix(skill.Content, "SLOs first.") {
		t.Fatalf("content should be SKILL.md as written: %q", skill.Content)
	}
	if skill.Activation == nil || strings.Join(skill.Activation.Keywords, ",") != "incident,outage" ||
		skill.Activation.ExplicitOnly == nil || *skill.Activation.ExplicitOnly {
		t.Fatalf("unexpected activation: %+v", skill.Activation)
	}
	want := []api.SkillResource{
		{Path: "references/deep/queries.promql", Content: "up == 0"},
		{Path: "references/escalation.md", Content: "# Escalation\n\nAfter 15 minutes."},
	}
	if len(skill.Resources) != len(want) {
		t.Fatalf("unexpected resources: %+v", skill.Resources)
	}
	for i := range want {
		if skill.Resources[i] != want[i] {
			t.Fatalf("resource %d: got %+v, want %+v", i, skill.Resources[i], want[i])
		}
	}
}

func TestLoadSkillsTarGzStripsWrapperDir(t *testing.T) {
	archive := buildSkillTarGz(t, map[string]string{
		"skills-main/team-runbook/SKILL.md":                 runbookSkill,
		"skills-main/team-runbook/references/escalation.md": "# Escalation\n",
	})

	response := loadSkillsTarGz(archive)

	if len(response.Errors) != 0 || len(response.Skills) != 1 || len(response.Skills[0].Resources) != 1 {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestLoadSkillsTarGzReportsInvalidSkills(t *testing.T) {
	archive := buildSkillTarGz(t, map[string]string{
		"other-name/SKILL.md":                runbookSkill,
		"no-frontmatter/SKILL.md":            "# Title\n",
		"empty-body/SKILL.md":                "---\nname: empty-body\ndescription: x\n---\n",
		"bad-yaml/SKILL.md":                  "---\nname: bad-yaml\ndescription: x\nactivation:\n  keywords: incident\n---\nBody\n",
		"no-skill-file/references/note.md":   "# Note\n",
		"big-resource/SKILL.md":              "---\nname: big-resource\ndescription: x\n---\nBody\n",
		"big-resource/references/large.md":   strings.Repeat("x", maxSkillResourceBytes+1),
		"big-resource/references/binary.txt": "\xff\xfe",
	})

	response := loadSkillsTarGz(archive)

	if len(response.Skills) != 1 || response.Skills[0].Name != "big-resource" || len(response.Skills[0].Resources) != 0 {
		t.Fatalf("only big-resource should load, without resources: %+v", response.Skills)
	}
	errorsByPath := map[string]string{}
	for _, skillErr := range response.Errors {
		errorsByPath[skillErr.Path] = skillErr.Error
	}
	for file, message := range map[string]string{
		"other-name/SKILL.md":                "must match the directory name",
		"no-frontmatter/SKILL.md":            "must start with YAML frontmatter",
		"empty-body/SKILL.md":                "body must not be empty",
		"bad-yaml/SKILL.md":                  "invalid frontmatter",
		"no-skill-file/SKILL.md":             "missing SKILL.md",
		"big-resource/references/large.md":   "larger than",
		"big-resource/references/binary.txt": "not UTF-8",
	} {
		if !strings.Contains(errorsByPath[file], message) {
			t.Errorf("%s: expected error containing %q, got %q", file, message, errorsByPath[file])
		}
	}
}

func TestHandleSkills(t *testing.T) {
	archive := buildSkillTarGz(t, map[string]string{
		"team-runbook/SKILL.md": runbookSkill,
	})
	var seenAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/gzip")
		_, _ = w.Write(archive)
	}))
	defer srv.Close()

	// Unconfigured
	app := &App{}
	rec := httptest.NewRecorder()
	app.handleSkills(rec, httptest.NewRequest(http.MethodGet, "/skills", nil))
	var resp api.SkillsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || resp.Configured || len(resp.Skills) != 0 || resp.Skills == nil {
		t.Fatalf("unconfigured: unexpected %d %+v", rec.Code, resp)
	}

	// Configured remote bundle with auth header
	app = &App{
		settings: appSettings{
			SkillsBundleURL:        srv.URL + "/skills.tar.gz",
			SkillsBundleAuthHeader: "Bearer test-token",
		},
		httpClient: srv.Client(),
	}
	rec = httptest.NewRecorder()
	app.handleSkills(rec, httptest.NewRequest(http.MethodGet, "/skills", nil))
	resp = api.SkillsResponse{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || !resp.Configured || len(resp.Skills) != 1 || seenAuth != "Bearer test-token" {
		t.Fatalf("configured: unexpected %d %+v auth=%q", rec.Code, resp, seenAuth)
	}

	// Method check
	rec = httptest.NewRecorder()
	app.handleSkills(rec, httptest.NewRequest(http.MethodPost, "/skills", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: got %d", rec.Code)
	}
}
