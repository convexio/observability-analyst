# Observability Analyst

Observability Analyst embeds an LLM observability analyst directly in Grafana for metric exploration, dashboard-derived metric discovery, PromQL validation, incident investigation, dashboard authoring, and Grafana-managed alert rule troubleshooting.

The analyst runs as the current Grafana user, respecting existing datasource, folder, and dashboard permissions. LLM requests are proxied through the plugin backend so OpenAI-compatible API keys stay server-side in Grafana's encrypted `secureJsonData`.

## Capabilities

- **Prometheus & PromQL (`grafana-prom`, `grafana-usage`):** Discover datasources, metrics, labels, and series; extract metric usage patterns from existing dashboards; validate PromQL and run bounded query summaries.
- **Dashboard authoring & bulk edits (`grafana-dashboard`, `jsonnet`, `workspace apply`):** Inspect and edit existing dashboards as working copies, generate new dashboards from Jsonnet with vendored libraries, validate structure and panel data, and apply changes only after in-chat approval of the exact diff (with full revert support).
- **Alert rule troubleshooting (`grafana-alert`):** Inspect Grafana-managed alert rules linked to dashboard panels and stage reviewed updates while keeping provisioned rules read-only.
- **Policy-restricted logs & SQL (`grafana-logs`, `grafana-sql`):** Optional admin-configured access to Elasticsearch log counts/structure (without exposing free-text fields unless explicitly allow-listed) and Microsoft SQL Server tables (with admin-approved visible string columns only).
- **Durable chat storage:** Per-user chats persist in PostgreSQL when `sessionPostgresDsn` is configured (recommended for production and HA deployments), with a zero-disk in-memory SQLite store for local development and evaluation.
- **Custom skills:** Admins can supply instance-specific guidance via plugin configuration (`customSkills`) or a remote HTTP(S) `.tar.gz` skills bundle (`skillsBundleUrl` with optional `skillsBundleAuthHeader` in `secureJsonData`).

## Security & architecture

- **Client-side sandboxed execution:** The analyst uses a single toolset (`read`, `write`, `edit`, `bash`) over an in-memory per-chat virtual filesystem. Shell commands (`just-bash`), `jq` (WebAssembly), and CPython (WebAssembly) execute exclusively client-side in isolated browser Web Workers with no network or host OS access. The plugin backend does not execute user- or model-supplied shell or Python code.
- **Stateless Jsonnet evaluation:** Backend Jsonnet rendering evaluates against vendored libraries only, with no host filesystem, network, or subprocess access.
- **Reviewed writes as the current user:** Dashboard and alert-rule mutations execute in the browser using the signed-in user's Grafana permissions and revision preconditions only after the user explicitly approves the change set.
- **Credentials & RBAC:** API keys and optional PostgreSQL session DSNs are stored only in `secureJsonData`. Access is controlled via the `convexio-analyst-app.app:access` RBAC action (the plugin's `iam` permission `users.permissions:read` is used solely to check this action).

## Requirements

- Grafana 13.2 or newer.
- An OpenAI-compatible LLM endpoint (Chat Completions or Responses API) and API key.
- At least one Prometheus datasource for metric exploration (Elasticsearch and Microsoft SQL Server datasources are optional).
- Grafana Image Renderer (optional, for dashboard screenshot verification).

## Getting started

1. Enable **Observability Analyst** in Grafana (**Administration → Plugins and data → Plugins**).
2. Open the plugin's **Configuration** tab.
3. Configure the OpenAI-compatible **Base URL**, **API Key**, and at least one **Model** (optional: thinking mode, context window, max output tokens, system prompt addendum, datasource policies, and custom skills).
4. Open **Observability Analyst** from the left navigation menu.
5. Ask the analyst to explore metrics, investigate an incident, validate PromQL, or create/update dashboards.
