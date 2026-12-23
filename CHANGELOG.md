## [8.2.1](https://github.com/convexio/observability-analyst/compare/v8.2.0...v8.2.1) (2026-12-23)

### Bug Fixes

* **go:** target go 1.27.4 in go.mod for Grafana plugin-validator compatibility ([e4a4527](https://github.com/convexio/observability-analyst/commit/e4a45277912bb4e90d4581bdd7982fff2c89255a))

## [8.2.0](https://github.com/convexio/observability-analyst/compare/v8.1.1...v8.2.0) (2026-12-23)

### Features

* **backend:** remove host filesystem and env access for Grafana catalog compliance ([62e5c76](https://github.com/convexio/observability-analyst/commit/62e5c763f591a15696c8f05fe754066e6a64f8bb))

## [8.1.1](https://github.com/convexio/observability-analyst/compare/v8.1.0...v8.1.1) (2026-12-23)

### Bug Fixes

* **catalog:** remove unused CLAUDE.md and GEMINI.md ([fa8b20b](https://github.com/convexio/observability-analyst/commit/fa8b20bea41c2151ce9fa88201eefd8711a026f8))
* **catalog:** replace CLAUDE.md and GEMINI.md symlinks with regular files ([d3bf471](https://github.com/convexio/observability-analyst/commit/d3bf471aae19bee730d08e00086a605b2deb7d1d))

## [8.1.0](https://github.com/convexio/observability-analyst/compare/v8.0.2...v8.1.0) (2026-12-23)

### Features

* **catalog:** add plugin catalog screenshots, links, and security documentation ([665e3dc](https://github.com/convexio/observability-analyst/commit/665e3dc6f648a700f66a7a0ea8e58fe51b2e2e16))

## [8.0.2](https://github.com/convexio/observability-analyst/compare/v8.0.1...v8.0.2) (2026-12-22)

### Bug Fixes

* **ci:** gate community plugin signing behind ENABLE_COMMUNITY_SIGNING ([5b27fbe](https://github.com/convexio/observability-analyst/commit/5b27fbedfac52f85cbac8c7b923e533d2dd10b69))

## [8.0.1](https://github.com/convexio/observability-analyst/compare/v8.0.0...v8.0.1) (2026-12-22)

### Bug Fixes

* **deps:** update vulnerable npm dependencies ([ba83b43](https://github.com/convexio/observability-analyst/commit/ba83b43b71fb32920732305c5b03ef1918e3c933))

## [8.0.0](https://github.com/convexio/observability-analyst/compare/v7.1.0...v8.0.0) (2026-12-11)

### ⚠ BREAKING CHANGES

* move repository to convexio/observability-analyst and rename plugin ID to convexio-analyst-app

### Features

* move repository to convexio/observability-analyst and rename plugin ID to convexio-analyst-app ([4bd149a](https://github.com/convexio/observability-analyst/commit/4bd149a149a367ec0792ae21ffca83891a29fb53))

## [7.1.0](https://github.com/elohmeier/grafana-pi-app/compare/v7.0.1...v7.1.0) (2026-11-18)

### Features

* load custom skills from a skills directory on the Grafana server ([d154249](https://github.com/elohmeier/grafana-pi-app/commit/d1542499a6dc083ae58e6ae7b6116c38aa164e4c))

## [7.0.1](https://github.com/elohmeier/grafana-pi-app/compare/v7.0.0...v7.0.1) (2026-11-18)

### Bug Fixes

* bound Prometheus discovery to a time window ([9185b20](https://github.com/elohmeier/grafana-pi-app/commit/9185b20bc8dbac4284069b2ae52fd0df21cbff17))
* **deps:** update vulnerable dependencies and the plugin SDK ([7e67600](https://github.com/elohmeier/grafana-pi-app/commit/7e676001de4a08e921d40e378163db2d82d6e141))
* describe shell and python3 capabilities accurately ([b07c736](https://github.com/elohmeier/grafana-pi-app/commit/b07c736c2aa23324cccd7fb18879013dc957b0a5))
* drop PromQL size and diff output caps ([1261f71](https://github.com/elohmeier/grafana-pi-app/commit/1261f7199e5ccb8a4abd3ce09d634dffbc90e0e7))
* drop the stray colon before upstream PromQL errors ([274af6c](https://github.com/elohmeier/grafana-pi-app/commit/274af6ccc37069aea2120ba326e6be50cd498ead))
* emulate browser panel requests in grafana-dashboard data ([68b7062](https://github.com/elohmeier/grafana-pi-app/commit/68b7062ff5658a4f44da84174910353d9db29a19))
* keep dashboard approval actions visible in large reviews ([73033b2](https://github.com/elohmeier/grafana-pi-app/commit/73033b20e09dca5574981ed6797f06eea4d2df5d))
* keep host command output and name the running command on bash timeout ([b07979f](https://github.com/elohmeier/grafana-pi-app/commit/b07979f009ec2617a5efca1caa42f63c6d75415a))
* keep leading whitespace inside quoted shell strings ([7f9519e](https://github.com/elohmeier/grafana-pi-app/commit/7f9519e2da1b8c85a6fa35da4eedcb24bc557894))
* keep Responses API stream error messages ([74d9920](https://github.com/elohmeier/grafana-pi-app/commit/74d9920034098d3ea7d4df14190b9f3a5785a3a7))
* keep UTF-8 intact when shell commands write byte output ([906c3ff](https://github.com/elohmeier/grafana-pi-app/commit/906c3ff15f7526c04bed64c6bf107ce12c08cd82))
* let python3 read and edit the live dashboard ([68283f3](https://github.com/elohmeier/grafana-pi-app/commit/68283f31addcce24be2b9f99feb206b4f288fa77))
* report each use of a datasource outside the allow-list ([8bd23e3](https://github.com/elohmeier/grafana-pi-app/commit/8bd23e35879007389b890caaebcdbc789be4c7ad))
* resolve panel anchors and rows the way other commands do ([0eee478](https://github.com/elohmeier/grafana-pi-app/commit/0eee4781c45a258823b040c850076c8ffef629d4))
* run grafana-prom query expressions concurrently ([4d09cf4](https://github.com/elohmeier/grafana-pi-app/commit/4d09cf4741403569183ccbe8aeeae211abf2f7a8))
* send only imported files to jsonnet evaluation ([a07ea52](https://github.com/elohmeier/grafana-pi-app/commit/a07ea52c88dcb3cf45d4c57387e7391aa8e89c5e))
* size panel data checks from the dashboard grid in the browser ([1475fae](https://github.com/elohmeier/grafana-pi-app/commit/1475faea5bd02cdf3ea1d1fe69293c10ef91dcce))
* stop live apply from rejecting edits for problems it did not cause ([9874dba](https://github.com/elohmeier/grafana-pi-app/commit/9874dba9bd4abf2ae0bb4830587c74995909e9ee))

## [7.0.0](https://github.com/elohmeier/grafana-pi-app/compare/v6.2.0...v7.0.0) (2026-10-14)

### ⚠ BREAKING CHANGES

* `/alerts/grafana` and the fixed alert room
(`WEBEX_ALERT_ROOM`, `MATTERMOST_ALERT_CHANNEL`) are removed; use alert
channels. Webex webhook mode (`WEBEX_WEBHOOK_URL`, `WEBEX_WEBHOOK_SECRET`,
`/webex/webhook`) is removed; the host uses the websocket. Custom skill
`toolGroups` are no longer read. `ALERT_WEBHOOK_TOKEN` is required
(`ALERT_WEBHOOK_INSECURE` is removed). The Helm chart drops
`mattermost.alertChannel`, `webex.alertRoom`, `webex.webhookUrl`, and the
`webex-webhook-secret` key; `webex.enabled` enables Webex.

### Features

* alert channels as Grafana contact points ([97d0cc4](https://github.com/elohmeier/grafana-pi-app/commit/97d0cc420c046e2727dad71ec1b91959ad3f27fd))
* receive Webex messages over the websocket ([03aa336](https://github.com/elohmeier/grafana-pi-app/commit/03aa336f32d1a128617c7db2443ff8bc742c0e0b))

## [6.2.0](https://github.com/elohmeier/grafana-pi-app/compare/v6.1.0...v6.2.0) (2026-10-06)

### Features

* harden the assistant host against runaway scripts, restarts, and alert noise ([187413a](https://github.com/elohmeier/grafana-pi-app/commit/187413a8e887d94db6bb6d63b9b67fd589919407))
* link Mattermost and Webex accounts to Grafana users ([8d71044](https://github.com/elohmeier/grafana-pi-app/commit/8d710441425786cae4cd649f66e79e01c02c84c2))
* Mattermost incident threads through the assistant host ([46d2cec](https://github.com/elohmeier/grafana-pi-app/commit/46d2cec825ffbd1d4ff615656e54de406f071e43))
* python3, stop, and metrics in the assistant host ([0300da0](https://github.com/elohmeier/grafana-pi-app/commit/0300da07b25e529322e02788b6480cef44502ad5))
* restricted MSSQL access with grafana-sql ([b87b231](https://github.com/elohmeier/grafana-pi-app/commit/b87b231fb0582c13668ae906f6ceefd2fd91a040))
* review and apply thread changes in Grafana through shared chats ([7aa44c8](https://github.com/elohmeier/grafana-pi-app/commit/7aa44c855e66e0e9694421553c70cdc58d23aa85))
* run the assistant host active/standby on Kubernetes ([ae1af26](https://github.com/elohmeier/grafana-pi-app/commit/ae1af26e8d548b6f370856aef891781867601cf0))
* Webex in the assistant host, tested against a local Webex fake ([3aa173f](https://github.com/elohmeier/grafana-pi-app/commit/3aa173fa4ac9bb710bc0fba5e5716f933dd95a8e))

### Bug Fixes

* harden the assistant host, identity links, shared chats, and SQL dates ([4d1033a](https://github.com/elohmeier/grafana-pi-app/commit/4d1033a5a8ad4326fd53afbc81c99734ee036042))
* resume only recent pending runs of the responder's own platform ([cc1714d](https://github.com/elohmeier/grafana-pi-app/commit/cc1714d5ae22f5916aa06a6f8c5b1754f049a6bf))

## [6.1.0](https://github.com/elohmeier/grafana-pi-app/compare/v6.0.0...v6.1.0) (2026-10-03)

### Features

* restricted Elasticsearch log access with grafana-logs ([c8ec4fa](https://github.com/elohmeier/grafana-pi-app/commit/c8ec4fa207ba41f5bdfdbaa098be53202231377d))

## [6.0.0](https://github.com/elohmeier/grafana-pi-app/compare/v5.0.1...v6.0.0) (2026-10-03)

### ⚠ BREAKING CHANGES

* chats from earlier versions (Grafana user storage and
PostgreSQL session snapshots) are no longer shown and are not migrated, and
importing old chat export files is no longer supported.

### Features

* run chats on pi-durable with server-side chat logs ([76a7444](https://github.com/elohmeier/grafana-pi-app/commit/76a7444d4f932b8c0ae6dce179c249f336bcdaac))

## [5.0.1](https://github.com/elohmeier/grafana-pi-app/compare/v5.0.0...v5.0.1) (2026-09-30)

### Bug Fixes

* **deps:** update dependencies with high and critical advisories ([cd9dec0](https://github.com/elohmeier/grafana-pi-app/commit/cd9dec081fde07b30a3e92022601ecca5e378dd2))

## [5.0.0](https://github.com/elohmeier/grafana-pi-app/compare/v4.0.0...v5.0.0) (2026-09-30)

### ⚠ BREAKING CHANGES

* the typed tools update_report, navigate,
screenshot_dashboard, read_artifact, find_panel_alert_rules,
get_alert_rule, the dashboard metric-usage tools, and all
*_live_dashboard_* tools are removed. Live dashboard editing requires
Grafana's GET_SPEC and APPLY_SPEC mutation commands (Grafana 13.2+).
* the run_*_agent specialist tools, the Jsonnet file/render/save
and dashboard plan tools, raw metric/dashboard tools, read_skill_resource, and
the /jsonnet-dashboards/* and /agent/* backend routes are removed. Durable
dashboard changes now require workspace plan/apply approval and are written as
the current user instead of the plugin service account.

### Features

* add Ctrl+R history search, Esc, and Ctrl+C to the chat composer ([b84558f](https://github.com/elohmeier/grafana-pi-app/commit/b84558f4bde793ff3f79ee612e62855404810ebb))
* add dashboard data checks and upstream PromQL validation to the shell ([07076eb](https://github.com/elohmeier/grafana-pi-app/commit/07076eb09d0be75706511f15fd9e2f4d50a17610))
* add HA PostgreSQL session storage and paginated history ([78a8520](https://github.com/elohmeier/grafana-pi-app/commit/78a85203bb0d0c8fe265bb948434bf27c6c2516e))
* apply alert rule changes through the change-set review ([60fbd86](https://github.com/elohmeier/grafana-pi-app/commit/60fbd8696866cbcadfd5d925368b2d93eb958671))
* cap folder depth and import general/ into General when importing dashboard trees ([fd14a0d](https://github.com/elohmeier/grafana-pi-app/commit/fd14a0dd0788ffa210cc22655659467c5773a603))
* complete commands, options, and paths with Tab in shell mode ([38b7add](https://github.com/elohmeier/grafana-pi-app/commit/38b7add4704a9f32570d8cd1b89838eece81f6b8))
* fold the tool steps of finished turns into one summary line ([7cd8dee](https://github.com/elohmeier/grafana-pi-app/commit/7cd8dee12d5e310cb59411b49936aa44d643b821))
* highlight bash tool commands with Prism ([14900d2](https://github.com/elohmeier/grafana-pi-app/commit/14900d2cd1ed5dbbdfc1696d9f954f7e02acd1e5))
* make read/write/edit/bash the only agent tools ([6594584](https://github.com/elohmeier/grafana-pi-app/commit/6594584c25cf149e10feb95c32789cab14729e86))
* make the chat composer and transcript behave like a terminal ([4033bdc](https://github.com/elohmeier/grafana-pi-app/commit/4033bdc702bbc8b5ede1ee577294ab48aac4f5e9))
* mount Grafana alert rules as validated working copies ([43570a8](https://github.com/elohmeier/grafana-pi-app/commit/43570a8f3959e92867d11830b1d177cc05b7e939))
* move conversations into AssistantSession and show compaction in the chat ([673172f](https://github.com/elohmeier/grafana-pi-app/commit/673172f20df52940b2804a4b8a9e6dbe66fdeaae))
* render tool calls as a compact terminal transcript ([6286b60](https://github.com/elohmeier/grafana-pi-app/commit/6286b60a70558d80bc82f705734f9a5736538fd6))
* replace specialist tools with a session filesystem and single agent ([9beb2ba](https://github.com/elohmeier/grafana-pi-app/commit/9beb2ba48bff8c70ec78f6e7e0998543e413e8e9))
* report dashboards edited in their stored version ([8028233](https://github.com/elohmeier/grafana-pi-app/commit/8028233ea0c7669d4f2e34280972f04a73562a98))
* show the running host command and elapsed time of bash calls ([da7331d](https://github.com/elohmeier/grafana-pi-app/commit/da7331d0f5c588bb2cdb9cb752b376e1eb813e8d))
* speak the Pi 0.87 proxy protocol in the LLM backend ([d0512b9](https://github.com/elohmeier/grafana-pi-app/commit/d0512b998eca1b4d8887ee5d63574971c7693be8))
* support dashboard mass edits with a change-set review ([abee486](https://github.com/elohmeier/grafana-pi-app/commit/abee48697b14eab85da5f6b9e55bec4fe188bca4))
* support DeepSeek thinking and local DS4 configuration ([2cae7d2](https://github.com/elohmeier/grafana-pi-app/commit/2cae7d2224aa1e2e920761d003c4289ff1090a0d))
* support the max thinking level ([5b2d041](https://github.com/elohmeier/grafana-pi-app/commit/5b2d041af48a2809a67207bc75799a799e54c39d))

### Bug Fixes

* guard dashboard edits and tools against failures seen in session exports ([b0fe1e4](https://github.com/elohmeier/grafana-pi-app/commit/b0fe1e48f86c6595379782ea98f58d6ab89b1751))
* never dock the assistant back onto Grafana sign-in pages ([ffc4c04](https://github.com/elohmeier/grafana-pi-app/commit/ffc4c04b6266e5f635084b35de6b9389d72478bc))
* persist the complete chat history after each agent run ([cafe6a9](https://github.com/elohmeier/grafana-pi-app/commit/cafe6a991e9d2fd75f18358905a14acc83b8aa67))
* register transformers with lazy loaders outside Grafana ([b1e1f57](https://github.com/elohmeier/grafana-pi-app/commit/b1e1f570f6d92a7c64d22e47ea2683887a1bbeb1))
* report canceled LLM streams as aborted ([ef1e88e](https://github.com/elohmeier/grafana-pi-app/commit/ef1e88e8b920aacd8851ed1d9eebbcccfbfcf087))
* report failed and truncated chat completion streams as errors ([b958bd9](https://github.com/elohmeier/grafana-pi-app/commit/b958bd96b5585aac665ed4d173946f6ff46196b8))
* revert in the same invocation that discards a newer local change ([f0c1034](https://github.com/elohmeier/grafana-pi-app/commit/f0c10348a27dd6dd04758dbbe17c1d240b4566b4))
* seed the rule editing samples through the provisioning API ([49f45a9](https://github.com/elohmeier/grafana-pi-app/commit/49f45a9ef1f9291d69a1529dc0a2daceb15d5288))
* send plain call IDs in Chat Completions history ([e17c9bb](https://github.com/elohmeier/grafana-pi-app/commit/e17c9bb6a234cdbf67064d4fed4db8d9d1b63f1a))
* stop repeated summarization when tool output crowds the context ([2b1d45d](https://github.com/elohmeier/grafana-pi-app/commit/2b1d45d816d0ee8b7b3db62335921db6458c6263))

## [4.0.0](https://github.com/elohmeier/grafana-pi-app/compare/v3.4.0...v4.0.0) (2026-09-10)

### ⚠ BREAKING CHANGES

* require Grafana 13.2

### Features

* require Grafana 13.2 ([4b5a094](https://github.com/elohmeier/grafana-pi-app/commit/4b5a09473d6ab6005a220ab09dac7b5ef0253324))

# [3.4.0](https://github.com/elohmeier/grafana-pi-app/compare/v3.3.0...v3.4.0) (2026-09-08)


### Features

* add opt-in concurrent assistant load benchmark ([ddc4f17](https://github.com/elohmeier/grafana-pi-app/commit/ddc4f17c72f8304d958209c1c8ebcc75efa6783d))

# [3.3.0](https://github.com/elohmeier/grafana-pi-app/compare/v3.2.1...v3.3.0) (2026-09-08)


### Features

* support extra-high reasoning levels ([da665c5](https://github.com/elohmeier/grafana-pi-app/commit/da665c59faf369adfceb5634b33a941b224a9d58))

## [3.2.1](https://github.com/elohmeier/grafana-pi-app/compare/v3.2.0...v3.2.1) (2026-09-07)


### Bug Fixes

* build reload artifacts for Docker engine architecture ([4d19baa](https://github.com/elohmeier/grafana-pi-app/commit/4d19baac3f0f176e2d2d9e64a529789b996cc9ca))

# [3.2.0](https://github.com/elohmeier/grafana-pi-app/compare/v3.1.0...v3.2.0) (2026-09-07)


### Features

* add model comparison benchmark runner ([de8570b](https://github.com/elohmeier/grafana-pi-app/commit/de8570baca84d4bea1d7d46dc4397d67702a7d6a))

# [3.1.0](https://github.com/elohmeier/grafana-pi-app/compare/v3.0.0...v3.1.0) (2026-08-25)


### Features

* add per-chat model and thinking settings ([c6e6ea0](https://github.com/elohmeier/grafana-pi-app/commit/c6e6ea0d67f0b93ca22fec427531587a9f1a52f4))

# [3.0.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.18.3...v3.0.0) (2026-08-20)


* feat!: replace single-model config with multi-model chat selector ([6fdfef2](https://github.com/elohmeier/grafana-pi-app/commit/6fdfef2e7b25cd43ad7ece0e51e1f2045236358a))


### BREAKING CHANGES

* the top-level defaultModel, openAIProtocol,
thinkingLevel, and thinkingFormat settings are removed and no longer
read. Migrate provisioning to the models list; local Compose provisioning
maps the existing PI_* env vars onto a single default model entry.

## [2.18.3](https://github.com/elohmeier/grafana-pi-app/compare/v2.18.2...v2.18.3) (2026-08-12)


### Bug Fixes

* support external assistant launch prompts ([fa18f4e](https://github.com/elohmeier/grafana-pi-app/commit/fa18f4effd69034576b23f0cd6c3737509fc0dcc))

## [2.18.2](https://github.com/elohmeier/grafana-pi-app/compare/v2.18.1...v2.18.2) (2026-08-12)


### Bug Fixes

* match official Grafana Assistant title in the variant packaging manifest ([926d67a](https://github.com/elohmeier/grafana-pi-app/commit/926d67a4df9266bff75d64f4c7f2db693912f2fb))

## [2.18.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.18.0...v2.18.1) (2026-08-12)


### Bug Fixes

* match official Grafana Assistant title for the grafana-assistant-app variant ([a1a1ea4](https://github.com/elohmeier/grafana-pi-app/commit/a1a1ea4dbbcbf5b1898b7ed3cac64ff0761b1389))

# [2.18.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.17.2...v2.18.0) (2026-08-10)


### Bug Fixes

* harden live dashboard mutation retries ([26adfba](https://github.com/elohmeier/grafana-pi-app/commit/26adfbaca77dde3dd25a360814a9af2d34bd78e6))
* improve assistant sidebar layout ([df4d0a2](https://github.com/elohmeier/grafana-pi-app/commit/df4d0a2c1482f09b740598364346565be8ef3d5a))
* improve specialist activity feedback ([1808159](https://github.com/elohmeier/grafana-pi-app/commit/1808159f5c2db00437cc12805ab19ddcbbd94b7b))
* preserve empty dashboard metric facts ([6c3e08b](https://github.com/elohmeier/grafana-pi-app/commit/6c3e08b7652901c5cabc01ac50ac068dd0891277))
* serialize live query variables for Grafana v2 ([fefb30c](https://github.com/elohmeier/grafana-pi-app/commit/fefb30cece11c31da1e4e2301e1deac196512bce))


### Features

* import custom skills into local provisioning ([6f0790e](https://github.com/elohmeier/grafana-pi-app/commit/6f0790e8d28c2f053354fa4a745e34d36f540a3d))
* import dashboard directory trees ([da15ad4](https://github.com/elohmeier/grafana-pi-app/commit/da15ad4b1955ce248e8d0249ffc71b93dd2d606b))

## [2.17.2](https://github.com/elohmeier/grafana-pi-app/compare/v2.17.1...v2.17.2) (2026-08-09)


### Bug Fixes

* bump vulnerable transitive dependencies ([7397e7d](https://github.com/elohmeier/grafana-pi-app/commit/7397e7d4d3a7473a9a4bb280feb81352f005c2fd))
* sync package-lock with js-cookie override for npm ci ([3f0d061](https://github.com/elohmeier/grafana-pi-app/commit/3f0d06113e84d0d60c839ec3db2849662e1e5b2c))

## [2.17.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.17.0...v2.17.1) (2026-08-09)


### Bug Fixes

* support OpenAI Responses API ([8e56c76](https://github.com/elohmeier/grafana-pi-app/commit/8e56c76bccaa0952db834c1264d33096e1fc875b))

# [2.17.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.16.0...v2.17.0) (2026-07-26)


### Bug Fixes

* auto-approve live dashboard edits ([c2262c3](https://github.com/elohmeier/grafana-pi-app/commit/c2262c3e5091384efc92a74305c6d3f869144889))


### Features

* **dashboard:** add batch query edits ([f80411f](https://github.com/elohmeier/grafana-pi-app/commit/f80411fd3261a082982dbceea3df2702b199c456))

# [2.16.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.15.1...v2.16.0) (2026-07-21)


### Features

* notify agent workspaces ([f05cfa2](https://github.com/elohmeier/grafana-pi-app/commit/f05cfa20494babfea1663e21ab718a34a53b2558))

## [2.15.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.15.0...v2.15.1) (2026-07-03)


### Bug Fixes

* improve tool rendering robustness ([45dd137](https://github.com/elohmeier/grafana-pi-app/commit/45dd1379be36c8b2fe348027c1224a76969bcac4))

# [2.15.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.14.2...v2.15.0) (2026-07-02)


### Features

* **agent:** harden dashboard planning ([1078f79](https://github.com/elohmeier/grafana-pi-app/commit/1078f79048ddbe2a6a4ffec18b9952ade92a83f2))

## [2.14.2](https://github.com/elohmeier/grafana-pi-app/compare/v2.14.1...v2.14.2) (2026-07-01)


### Bug Fixes

* **metrics:** support v2 dashboard specs ([2cb6413](https://github.com/elohmeier/grafana-pi-app/commit/2cb6413dc2e18452de9a9b9a741c4c32b7541194))

## [2.14.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.14.0...v2.14.1) (2026-07-01)


### Bug Fixes

* **alerting:** support v2 dashboard panels ([7bd72ca](https://github.com/elohmeier/grafana-pi-app/commit/7bd72ca2120b959145e776847de71fb9b895f2f6))

# [2.14.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.13.0...v2.14.0) (2026-07-01)


### Features

* **alerting:** add panel alert troubleshooting ([0db71a4](https://github.com/elohmeier/grafana-pi-app/commit/0db71a45c520dd0fc75ab8e11660ce1b5e992013))

# [2.13.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.12.0...v2.13.0) (2026-07-01)


### Features

* support generic workspace launches ([d9ebe34](https://github.com/elohmeier/grafana-pi-app/commit/d9ebe341de36bc6dfbbfbe27add13878b094fd79))

# [2.12.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.11.1...v2.12.0) (2026-07-01)


### Features

* add coding agent workspace sample ([f155f8a](https://github.com/elohmeier/grafana-pi-app/commit/f155f8a4d9dc1f2d971787aa7683283656085a58))

## [2.11.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.11.0...v2.11.1) (2026-06-30)


### Bug Fixes

* **chat:** stream subagent progress ([a99bfe6](https://github.com/elohmeier/grafana-pi-app/commit/a99bfe6560dd6845f9b6e6c8a3abcae75d56b1f4))
* compact live dashboard artifacts ([7e19115](https://github.com/elohmeier/grafana-pi-app/commit/7e191154f50063c20ad869611dfb9fd881e47346))
* retry transient Prometheus failures ([65a2c58](https://github.com/elohmeier/grafana-pi-app/commit/65a2c5839da30f2759ceb8df6e95892511650daa))

# [2.11.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.10.0...v2.11.0) (2026-06-30)


### Bug Fixes

* **chat:** show live stream progress ([e36ae45](https://github.com/elohmeier/grafana-pi-app/commit/e36ae45209280f913c21cf022d6746811757c1a0))
* preserve live dashboard edit context ([7da9d8e](https://github.com/elohmeier/grafana-pi-app/commit/7da9d8ec5597c38b678c01ab442d73a6e4738e4a))


### Features

* **chat:** improve save and session controls ([01cdf1c](https://github.com/elohmeier/grafana-pi-app/commit/01cdf1c571376a962b8e9f102a86eb69d2bcf2df))
* **sidebar:** add current page context ([3b20a97](https://github.com/elohmeier/grafana-pi-app/commit/3b20a97cc87c345da52a938c094d69d8cc485057))
* **telemetry:** expose assistant metrics ([7aa6f9b](https://github.com/elohmeier/grafana-pi-app/commit/7aa6f9bdf86957b999823b55e2819a024f417a69))

# [2.10.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.9.0...v2.10.0) (2026-06-30)


### Features

* add custom skills configuration editor ([f0fe127](https://github.com/elohmeier/grafana-pi-app/commit/f0fe127f006f03dabbd9a60c55b4fff4ecc4ce36))

# [2.9.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.8.1...v2.9.0) (2026-06-29)


### Features

* improve dashboard Jsonnet tooling ([ede77a2](https://github.com/elohmeier/grafana-pi-app/commit/ede77a2c5374030d842617f4704e1ad95b2c8fd1))

## [2.8.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.8.0...v2.8.1) (2026-06-28)


### Bug Fixes

* render live tool results ([441d648](https://github.com/elohmeier/grafana-pi-app/commit/441d6486ceeb31fe9bb1629043c6280aae16cbac))

# [2.8.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.7.0...v2.8.0) (2026-06-28)


### Features

* add dashboard assistant editing ([22bf556](https://github.com/elohmeier/grafana-pi-app/commit/22bf5569eb9feb210eb15342f1489b099791bcd9))
* add dashboard metric discovery ([77577c5](https://github.com/elohmeier/grafana-pi-app/commit/77577c50bb0e598d8e01937f2ddae3922514aae7))

# [2.7.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.6.1...v2.7.0) (2026-06-28)


### Features

* add assistant sidebar variant ([db044e2](https://github.com/elohmeier/grafana-pi-app/commit/db044e28e0d310740c1a182f0807334e11e64e41))

## [2.6.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.6.0...v2.6.1) (2026-06-28)


### Bug Fixes

* **chat:** guard dirty navigation ([1ecdd50](https://github.com/elohmeier/grafana-pi-app/commit/1ecdd50123ec3c49c498414cef11cc5cd3a2d707))

# [2.6.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.5.3...v2.6.0) (2026-06-25)


### Features

* update Assistant UI defaults ([006f6c9](https://github.com/elohmeier/grafana-pi-app/commit/006f6c9b732bfd3e4496046d05a5d93a990fc260))

## [2.5.3](https://github.com/elohmeier/grafana-pi-app/compare/v2.5.2...v2.5.3) (2026-06-24)


### Bug Fixes

* expose selected chat skill tools ([f3c9110](https://github.com/elohmeier/grafana-pi-app/commit/f3c9110de944e05eb32ab207cde5cc400879ebbc))

## [2.5.2](https://github.com/elohmeier/grafana-pi-app/compare/v2.5.1...v2.5.2) (2026-06-24)


### Bug Fixes

* prevent mobile session title clipping ([bd5945c](https://github.com/elohmeier/grafana-pi-app/commit/bd5945c03f7aaeae8aa6557d91bdb1bd94d54cc9))

## [2.5.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.5.0...v2.5.1) (2026-06-05)

### Bug Fixes

- **chat:** handle stopped chat replay content ([2db3ccf](https://github.com/elohmeier/grafana-pi-app/commit/2db3ccfbd1e2b0cd9c0e00ed9f619b5edcb1f4a4))

# [2.5.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.4.1...v2.5.0) (2026-06-05)

### Features

- **chat:** replace dashboard bootstrap ([7cf7ac8](https://github.com/elohmeier/grafana-pi-app/commit/7cf7ac8040f422cf6e2a335ab6bd788d18aa6618))

## [2.4.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.4.0...v2.4.1) (2026-06-05)

### Bug Fixes

- **chat:** improve artifact tool renderers ([c8538b9](https://github.com/elohmeier/grafana-pi-app/commit/c8538b917717c6dbf2241c399af4b34b29a49af1))
- render nested Prometheus tool panels ([aab6a8c](https://github.com/elohmeier/grafana-pi-app/commit/aab6a8cfb5e102c6731cbe81476aad913c4b4f50))

# [2.4.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.3.0...v2.4.0) (2026-06-05)

### Features

- **chat:** add artifact registry ([b87ddb6](https://github.com/elohmeier/grafana-pi-app/commit/b87ddb6f6a44d33cb98591d2c15abfd1608b3383))

# [2.3.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.2.2...v2.3.0) (2026-06-05)

### Features

- add assistant safety workflows ([c1d89d2](https://github.com/elohmeier/grafana-pi-app/commit/c1d89d293b2f65d9b6c04f2c244b922faea4bb48))
- add bootstrap tool ([67e9915](https://github.com/elohmeier/grafana-pi-app/commit/67e9915446e915df34b4af8a76a948846ae2aa22))
- add configurable model thinking ([0d9871b](https://github.com/elohmeier/grafana-pi-app/commit/0d9871b19713dae1986d9e3cdb070482ad6dceb3))
- add dashboard design subagent ([117a169](https://github.com/elohmeier/grafana-pi-app/commit/117a169e5a7c8d38c3e21a9b7aaeaff396fc69f3))

## [2.2.2](https://github.com/elohmeier/grafana-pi-app/compare/v2.2.1...v2.2.2) (2026-06-03)

### Bug Fixes

- improve tool renderer & error handling ([3578bdd](https://github.com/elohmeier/grafana-pi-app/commit/3578bdd4fcdae15fc10b1d466dcbd01c4ed47bc8))

## [2.2.1](https://github.com/elohmeier/grafana-pi-app/compare/v2.2.0...v2.2.1) (2026-05-29)

### Reverts

- Revert "feat: add InfluxDB query support" ([72234b3](https://github.com/elohmeier/grafana-pi-app/commit/72234b352db90cfd197ee296cb2ce27d54b21325))

# [2.2.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.1.0...v2.2.0) (2026-05-29)

### Features

- add InfluxDB query support ([dd154f4](https://github.com/elohmeier/grafana-pi-app/commit/dd154f46a714d0bda0b625d970bb7283e56e92fd))

# [2.1.0](https://github.com/elohmeier/grafana-pi-app/compare/v2.0.0...v2.1.0) (2026-05-29)

### Features

- add configurable app access ([db4068f](https://github.com/elohmeier/grafana-pi-app/commit/db4068fcfcca259eb056e1aeb0dd5811fc4b2faa))

# [2.0.0](https://github.com/elohmeier/grafana-pi-app/compare/v1.3.0...v2.0.0) (2026-05-29)

- refactor(chat)!: rename Prometheus allowlist ([bacd322](https://github.com/elohmeier/grafana-pi-app/commit/bacd3226188a8a225967f58a21082d60c295765d))

### BREAKING CHANGES

- allowedDatasourceUids is no longer read. Use allowedPrometheusDatasourceUids.

# [1.3.0](https://github.com/elohmeier/grafana-pi-app/compare/v1.2.0...v1.3.0) (2026-05-29)

### Features

- **config:** add system prompt addendum ([30e07fb](https://github.com/elohmeier/grafana-pi-app/commit/30e07fbcddad06eca7e952343a0bfeeaf87eb2e4))
- **skills:** add configurable custom skills ([1b76806](https://github.com/elohmeier/grafana-pi-app/commit/1b76806be3532575b42b1a3ab475f2ccbab66c74))

# [1.2.0](https://github.com/elohmeier/grafana-pi-app/compare/v1.1.0...v1.2.0) (2026-05-29)

### Features

- analysis bench / skills ([cbe2656](https://github.com/elohmeier/grafana-pi-app/commit/cbe265650d484d156b2bc9ff0463fa68934ebce3))
- icons ([4e56110](https://github.com/elohmeier/grafana-pi-app/commit/4e56110278b48675a1326afa7a665ea5987cc357))
- rename & tool rendering & export ([7c33103](https://github.com/elohmeier/grafana-pi-app/commit/7c33103fa7f3db82e769d3a577f73f9b11181ca8))

# [1.1.0](https://github.com/elohmeier/grafana-pi-app/compare/v1.0.1...v1.1.0) (2026-05-28)

### Features

- render ([8afcab5](https://github.com/elohmeier/grafana-pi-app/commit/8afcab5d31fadda81fc71047348ce5dc2440e18d))

## [1.0.1](https://github.com/elohmeier/grafana-pi-app/compare/v1.0.0...v1.0.1) (2026-05-28)

### Bug Fixes

- omit LLM metadata from upstream requests ([0c8091b](https://github.com/elohmeier/grafana-pi-app/commit/0c8091b97601f57e35fb702963dc147b032bc06b))

# 1.0.0 (2026-05-28)

### Features

- add Grafana Pi app ([666cc42](https://github.com/elohmeier/grafana-pi-app/commit/666cc42c064fac195ea45cf0f8429a639359f69d))
- add release publishing ([8cb83da](https://github.com/elohmeier/grafana-pi-app/commit/8cb83dad16e91fae103de45f170fc3ab287ceb35))

# Changelog
