# Changelog

## 2.2.0

Built against meibel-go v2.2.0 (Meibel API 0.6.38).

### Commands people type

- **New command tree.** Data sources, documents and integrations sit under Data, and agents, sessions, batches, schemas and policies under Agents, each with plain verbs (`list`, `show`, `create`, `update`, `delete`, and `files`, `status`, `run`, `rows` where they fit). `meibel --help` groups them, and `meibel api …` has every API operation, named as in the API reference.
- **Names work wherever an id does:** `meibel datasources show Contracts`, `meibel agents deployments list "Contract reviewer"`. A name that matches several items is refused, with their ids. Shell completion offers names.
- **Arguments go parent first:** `datasources files DATASOURCE`, `agents versions show AGENT VERSION`.
- **`meibel agents ask AGENT MESSAGE`** runs an agent and shows what it is doing while it works: its tools, then its answer as it arrives. The finished answer is rendered as markdown, with its sources. It starts a session on the agent's deployment (or its latest version), and `--session` continues one. `--file` attaches a file, `--json` prints the answer, sources and citations, and piped output prints the answer alone.
- **The 2.1 command names are gone.** Their operations are under `meibel api` with their API names (`api datasources data-elements list <id>`, `api agents sessions …`, which was `agents agents-sessions`). A mistyped command fails with a suggestion (`Did you mean show?`) instead of printing help.
- **`agents sessions create AGENT --deployment prod`** (or `--version latest`) starts a session without JSON.
- **Help and output look the same everywhere:** help is laid out with grouped commands, examples, and flags with their types. Errors are marked, and a wrong call shows how to make it. Tables are drawn with lipgloss, and the colours are Meibel's blue.

### Where commands go

- **The environment and project at a glance.** At a terminal, a command sent to an API other than production starts with one line naming it, such as `● dev · Acme / Production`. It goes to stderr and is left out of `--json` and piped output.
- **`meibel config show` names the project** the API key works in, and `meibel api me get` returns the organization and project as JSON. The project comes from the API key; the `project_id` setting only builds `--browser` links.
- **The `datasources load` confirmation names the project** as well as the data source.

### Output and safety

- **`show` prints every resource**, as aligned lines with nested fields dotted (`connector.type`, `files.total`). A data source used to print nothing at a terminal.
- **Lists show the columns that matter** (`agents list` leads with `agent_id`; `batches runs` shows status and counts), times to the minute in local time, and sizes as KB, MB and GB. Ids are never cut short. `--wide` shows every column.
- **Errors carry the API's own message**, such as `Agent … has no deployment 'nope'.`, instead of `request failed`.
- **Deletes take `-y`/`--yes`** as well as `-f`/`--force`. A delete with no terminal to confirm on fails with exit 1 and says to pass `--force`, instead of printing `Cancelled` and exiting 0.
- **Wrong ids are named.** Passing an agent's version id says which `agent_id` to use; an unknown id says no item has that id or name.
- `meibel api confidence-scoring list-modules` lists the confidence scoring modules, and `batches create`/`update` take `confidence_configs`.

### `meibel datasources load` for large folders


- **Starts sending sooner.** With `--yes`, `--json`, or when output is piped, files are sent as they are found instead of after the whole folder is read, and the data source's list of files is fetched while the folder is read. In a terminal without `--yes`, the loader still shows what it found and asks first.
- **Fuller requests.** While files are still being found, each request waits for a full load (50 files or about a minute's worth of bytes), so small files go faster: about 70 a second on dev, up from about 18.
- **`--report FILE`** writes one line per file: stored, failed with the reason, unconfirmed, not sent, already in the data source, already sent, or skipped. CSV when the name ends in `.csv`, else JSON Lines.
- **Exit codes:** 0 when every file was sent and none failed, 1 when the load couldn't run, 2 when some files failed, 130 when stopped with Ctrl+C.
- **Quicker check of what the data source holds.** The loader reads only the folders it loads into, from storage, so a file counts as already there as soon as it is stored rather than once Meibel has indexed it. Checking 3,300 files on dev took seconds instead of minutes. When Meibel is busy (429), it waits and tries again; a folder it still can't read is reported, and its files count as new.
- **The load record** (`.meibel/loads/<id>.jsonl`) gains a line per change instead of being rewritten each time, so recording stays quick with hundreds of thousands of files. A record from 2.1.2 is carried over.
- **A file that can't be read** while being sent fails on its own; the other files in its request are sent again. Before, the whole request failed.
- Progress shows what the load is waiting on, such as the data source's list of files. The summary lists the first 20 failures; `--report` has all of them.

## 2.1.2

Adds `meibel datasources load`, which loads files, folders, glob patterns and zip or tar archives into a data source. Built against meibel-go v2.1.1, with no API changes.

- **Into which data source:** the project's default data source, or the one `--into` names by name or id. `--create` makes it if no data source has that name.
- **Only new files:** it skips files this folder already sent (recorded in `.meibel/loads/`) and files the data source already holds at the same path and size. Running the same command again resumes an interrupted load.
- **What it leaves out:** hidden files, empty files, Office lock files, files over `--max-size` (500MB by default), and anything matching `.meibelignore` or `.gitignore`. `--include` and `--exclude` take patterns.
- **Speed:** several requests run at once (`--concurrency`, 4 by default). Each carries up to 50 files and is sized to finish well within the five-minute limit on a request. Failed requests are retried.
- **Results:** each file is reported as stored or failed, with the reason. Progress bars show in a terminal, a progress line every few seconds when piped, and a summary with `--json`. `--dry-run` shows the plan and sends nothing.

## 2.1.1

Removes internal references (ticket numbers, internal service names) from command help. Also: `meibel config` now offers the production API or a custom URL (the dev and local presets are gone). Built against meibel-go v2.1.1.

## 2.1.0

Generated from Meibel API 0.6.25 (with integrations). Compared with 2.0.12. Existing code keeps compiling: everything that changed shape keeps its published signature, and everything deprecated keeps working. The one exception is the `database` and `web_crawl` datasource connectors, which never worked and are removed (see Datasource connectors).

### Agents by permanent id

Every agent has a permanent id, returned as `agent_id` on agent responses. The agent commands now accept it wherever they take an agent id. A version id (the `id` on agent responses) still works there and behaves exactly as before; that use is deprecated, and the API marks those responses with `Deprecation` and `Link` headers. Migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id

With a permanent id:

- `agents get` returns the agent's current version, with the permanent `agent_id`.
- `agents update` saves a new version from the agent's current version.
- `agents delete` deletes the whole agent: every version, deployment and share. It is refused (409 `agent_has_enabled_deployments`) while any of its deployments is enabled. **With a version id it still deletes only that version.**
- `agents list-versions` lists the agent's versions.
- `agents sessions create` requires a `deployment` (by name) or a `version` (an id, a number or `"latest"`) in the body. Naming neither is refused (422 `deployment_or_version_required`), and so is naming both. Use a named deployment for applications and `version="latest"` for testing. Session settings you leave out come from the deployment's own `session_defaults`, else 20 iterations per message and a 259200-second wait.
- `agents sessions list` gains `--where` (`all`, `latest`, `tests`), `--deployment` and `--since`.

Two new sub-commands take the permanent id only: `agents versions` (`history`, `get` (by id or number), `restore`) and `agents deployments` (`list`, `create`, `get`, `update`, `delete`, `history`). A deployment is a named pin on one version, with its own session defaults and policies; it can be repointed, enabled and disabled.

### Datasource connectors

Datasource connectors are documented for the first time. A datasource's `connector` (`ConnectorConfig`) takes one of two types:

- `integration`: the datasource reads from one of your integrations. Set `integration.integration_id`, optionally `integration.config_id` (a saved config; the integration's default config is used otherwise) and `integration.config` (a partial override). The integration decides the source, such as a database, a SaaS app or a web crawl. `integrations list` and `integrations get` return your integrations, with `can_back_datasource`, `sync_status` and their configs.
- `cloud_storage`: the direct bucket connection, unchanged.

Datasource responses report the connector as `ConnectorSummary`, which gains `integration` and the types `integration` and `file_upload`.

**Removed:** the `database` and `web_crawl` connector types from the API; the CLI had no options for them. They never worked: requests that used them were not processed, so no working integration is affected. Use an `integration` connector for databases and web crawls.

### New endpoints

| Endpoint | CLI command |
|---|---|
| `GET /v2/datasources/{id}/uploads` | `datasources file-uploads list` |
| `GET /v2/datasources/{id}/uploads/{upload_id}` | `datasources file-uploads get` |
| `GET /v2/datasources/{id}/ingest-runs` | `datasources ingest list-runs` |
| `GET /v2/datasources/{id}/ingest-runs/{run_id}/files` | `datasources ingest list-run-files` |
| `GET /v2/agents/{agent_id}/versions/history` | `agents versions history` |
| `GET /v2/agents/{agent_id}/versions/{version}` | `agents versions get` |
| `POST /v2/agents/{agent_id}/versions/{version}/restore` | `agents versions restore` |
| `GET, POST /v2/agents/{agent_id}/deployments` | `agents deployments list, create` |
| `GET, PATCH, DELETE /v2/agents/{agent_id}/deployments/{name}` | `agents deployments get, update, delete` |
| `GET /v2/agents/{agent_id}/deployments/{name}/history` | `agents deployments history` |
| `GET /v2/integrations` | `integrations list` |
| `GET /v2/integrations/{integration_id}` | `integrations get` |
| `GET /v2/sessions/{session_id}/outputs` | `sessions get-outputs` |
| `POST /v2/sessions/{id}/run, /run/stream` | `agents sessions send-run, send-run-stream` |
| `DELETE /v2/datasources/{id}/data-elements/{data_element_id}` | `datasources data-elements delete` |
| `GET /v2/batch-executions/id/{execution_id}/items` | `batches executions list-items` |

### New fields

- Session creation: `deployment` and `version`; one of them is required with a permanent id.
- Agents: permanent `agent_id`. Sessions: permanent `agent_id`, `deployment_id`, `owner`. Session execution details: `permanent_agent_id` (`agent_id` there stays the version id), `deployment_id`, `owner`.
- Data elements: `stage`, `stage_status`, `stage_reason`, `is_stale`, `path`, `size`. Data element list and search accept `stage` and `stage_status` filters, so every file that failed a stage is one call.
- Ingest status: `outcome` (`succeeded`, `completed_with_errors`, `failed`), `failure` (stage, code, message), `summary` (processed, succeeded, failed) and `queued`. `errors` now reports the number of failed files; it was always 0 before.
- The synchronous upload response adds `upload_id` and `failed_files`.
- Datasource list: optional `page_size` / `page_cursor`, and `next_cursor`. Without them the list returns every datasource, as before.
- Citations: sources carry `datasource_id`, `original_filename`, `page_number`, `chunk_id`, `regions`, `tables`, `section_headings`, `tool_name`.
- Execution policies: `mcp_servers` with per-tool `require_approval`.

### Deprecated

Everything deprecated keeps working. Responses carry a `Deprecation` header and a `Link` to the migration guide. No removal date is set.

- Passing a version id where an agent id is expected. Use the agent's permanent id (`agent_id`).

| Command | Endpoint | Replacement |
|---|---|---|
| `agents publish` | `POST /v2/agents/{agent_id}/publish` | Create (`POST /v2/agents/{agent_id}/deployments`) or repoint (`PATCH /v2/agents/{agent_id}/deployments/{name}`) a named deployment, and start sessions on it |
| `agents sessions create-by-name` | `POST /v2/agents/name/{name}/sessions` | `POST /v2/agents/{agent_id}/sessions` with the permanent id and a `deployment` or `version` |
| `agents sessions send-chat-message` | `POST /v2/sessions/{id}/chat` | `POST /v2/sessions/{id}/run` |
| `agents sessions send-chat-message-stream` | `POST /v2/sessions/{id}/chat/stream` | `POST /v2/sessions/{id}/run/stream` |

Removed fields are kept so existing code compiles: `recurrence_cron` on batch definitions (scheduled definitions were removed) and `tools` on execution policies (moved to `mcp_servers.<server>.tools`). They are never sent.

### Behaviour changes

- `batches executions update-by-id` is removed, because the API removed `PUT /batch-executions/id/{id}`.
- `agents sessions send-run` and `send-run-stream` are new and attach a file with `--file` (`-f`).
- Commands for deprecated endpoints still work. The API marks the responses with a `Deprecation` header.
- Built against meibel-go v2.1.0.
