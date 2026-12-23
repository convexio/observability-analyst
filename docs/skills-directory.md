# Skills bundle

Custom skills can be stored in two places:

- **Plugin settings** (`jsonData.customSkills`, edited on the plugin's configuration page). Grafana rejects plugin settings larger than 64 KiB (`pluginsettings.jsonDataTooLarge`, Grafana 13.3 and later), and a provisioning file that exceeds the limit stops Grafana from starting. Use them for a few short skills.
- **A remote `.tar.gz` skills bundle** (`jsonData.skillsBundleUrl`). The plugin backend fetches and unpacks it over HTTP(S) without touching the Grafana host filesystem, so its size is not limited by plugin settings and it works on Grafana Cloud as well as self-hosted deployments. Use it for skills with longer references and Git-managed skill libraries (for example a GitHub or GitLab archive URL, or an internal artifact server).

Both kinds work the same in a chat: they are listed in the system prompt, activate by keyword, regex, or `$skill-name`, and are mounted read-only under `/.agents/skills/<name>/`. A skill in the bundle replaces a skill of the same name in the plugin settings; bundled skills cannot be replaced. Skills move between the two without changing their identity: both are reported as `custom` with the ID `plugin-config/customSkills/<name>` in the `grafana_plugin_assistant_skill_usage_total` metric.

## Archive layout

The `.tar.gz` archive contains one directory per skill, in the layout of the bundled skills under `assistant/skills/` (a single top-level wrapper directory such as `my-skills-main/` from a GitHub or GitLab tarball is stripped automatically):

```text
<optional-root>/
  team-runbook/
    SKILL.md
    references/escalation.md
    scripts/error-ratio.promql
```

`SKILL.md` starts with YAML frontmatter:

```markdown
---
name: team-runbook
description: Incident workflow of the platform team. Use for incidents, outages, and escalations.
activation:
  keywords: [incident, outage, escalation]
  # regex: "\\bINC-\\d+\\b"
  # explicitOnly: true
# disable-model-invocation: true
---

# Team Runbook

Check the service's error ratio first, then follow `references/escalation.md`.
```

- `name` must match the directory name: lowercase kebab-case, 2–64 characters.
- `description` (up to 1024 characters) tells the model when to use the skill.
- `activation` takes the same keys as in the plugin settings: `keywords`, `regex` (JavaScript syntax), and `explicitOnly`. Without `activation`, the skill activates only with `$skill-name`.
- Other frontmatter keys (such as `license` or `metadata`) are ignored.

Text files below `references/`, `templates/`, `assets/`, and `scripts/` become the skill's resources (`.md`, `.txt`, `.json`, `.yaml`, `.yml`, `.csv`, `.promql`, `.jq`, `.py`, `.sh`, `.jsonnet`, `.libsonnet`, `.css`, `.ts`, `.tsx`). Other files, and files and directories whose names start with a dot, are ignored.

Limits: 16 MiB compressed archive, 100 skills, 64 KiB per `SKILL.md`, 100 resources of up to 256 KiB per skill, and 8 MiB for all skills together. Invalid skills and files are skipped; the plugin's configuration page and Grafana's log name them and the reason.

The bundle is fetched for every chat, so published archive updates apply to the next chat without restarting Grafana.

## Configuration

Configure `skillsBundleUrl` (and optionally `secureJsonData.skillsBundleAuthHeader` for private endpoints) in plugin provisioning:

```yaml
apiVersion: 1
apps:
  - type: convexio-analyst-app
    org_id: 1
    disabled: false
    jsonData:
      skillsBundleUrl: https://example.com/observability-skills/latest.tar.gz
    secureJsonData:
      # Optional Authorization header value, e.g. "Bearer <token>"
      skillsBundleAuthHeader: $__env{SKILLS_BUNDLE_AUTH_HEADER}
```

Use `grafana-assistant-app` instead of `convexio-analyst-app` when running the variant build. The plugin's configuration page lists the skills loaded from the bundle above the plugin settings' custom skills, along with any skipped files.

## Moving skills out of the plugin settings

1. Write each skill of `jsonData.customSkills` as `<name>/SKILL.md`: its `name`, `description`, and `activation` become the frontmatter, its `content` the body, and each resource a file at its `path`.
2. Package the skills directory as a `.tar.gz` archive (or point `skillsBundleUrl` at a Git repository tarball URL) and configure `skillsBundleUrl`. The configuration page marks the plugin-settings skills that the bundle now replaces.
3. Remove those skills from `jsonData.customSkills`.
