# Changelog

## 2.1.0

Generated from Meibel API 0.6.24. Compared with 2.0.12. Existing code keeps compiling: everything that changed shape keeps its published signature, and everything deprecated keeps working.

### Agents by permanent id

Every agent has a permanent id, returned as `agent_id` on agent responses. The agent commands now accept it wherever they take an agent id. A version id (the `id` on agent responses) still works there and behaves exactly as before; that use is deprecated, and the API marks those responses with `Deprecation` and `Link` headers. Migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id

With a permanent id:

- `agents get` returns the agent's current version, with `agent_id` and `system_deployment_id`.
- `agents update` saves a new version from the agent's current version.
- `agents delete` deletes the whole agent: every version, deployment and share. It is refused (409 `agent_has_enabled_deployments`) while a deployment other than the system deployment is enabled. **With a version id it still deletes only that version.**
- `agents list-versions` lists the agent's versions.
- `agents sessions create` takes an optional `deployment` (by name) or `version` (an id, a number or `"latest"`). With neither, the agent's system deployment runs. An agent that was never deployed has no system deployment, and the call is refused (409 `agent_not_deployed`); pass `version="latest"` to run the newest saved version. Session settings default to the deployment's own, else 20 iterations per message and a 259200-second wait.
- `agents sessions list` gains `--where` (`all`, `latest`, `tests`), `--deployment` and `--since`.

Two new sub-commands take the permanent id only: `agents versions` (version history, one version by id or number, restore) and `agents deployments` (named deployments, their history, and the system deployment).

### New endpoints

| Endpoint | CLI command |
|---|---|
| `GET /v2/datasources/{id}/uploads` | `datasources file-uploads list` |
| `GET /v2/datasources/{id}/uploads/{upload_id}` | `datasources file-uploads get` |
| `GET /v2/datasources/{id}/ingest-runs` | `datasources ingest list-runs` |
| `GET /v2/datasources/{id}/ingest-runs/{run_id}/files` | `datasources ingest list-run-files` |
| `GET /v2/agents/{agent_id}/versions/history` | `agents versions get-agent-history` |
| `GET /v2/agents/{agent_id}/versions/{version}` | `agents versions get-agent` |
| `POST /v2/agents/{agent_id}/versions/{version}/restore` | `agents versions restore-agent` |
| `GET, POST /v2/agents/{agent_id}/deployments` | `agents deployments list-agent, create-agent` |
| `GET, PATCH, DELETE /v2/agents/{agent_id}/deployments/{name}` | `agents deployments get-agent, update-agent, delete-agent` |
| `GET /v2/agents/{agent_id}/deployments/{name}/history` | `agents deployments get-agent-history` |
| `PUT /v2/agents/{agent_id}/system-deployment` | `agents deployments set-agent-system` |
| `GET /v2/sessions/{session_id}/outputs` | `sessions get-outputs` |
| `POST /v2/sessions/{id}/run, /run/stream` | `agents sessions send-run, send-run-stream` |
| `DELETE /v2/datasources/{id}/data-elements/{data_element_id}` | `datasources data-elements delete` |
| `GET /v2/batch-executions/id/{execution_id}/items` | `batches executions list-items` |

### New fields

- Session creation: `deployment` and `version` (permanent id only).
- Agents: permanent `agent_id` and `system_deployment_id`. Sessions: permanent `agent_id`, `deployment_id`, `owner`. Session execution details: `permanent_agent_id` (`agent_id` there stays the version id), `deployment_id`, `owner`.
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
| `agents publish` | `POST /v2/agents/{agent_id}/publish` | `PUT /v2/agents/{agent_id}/system-deployment` |
| `agents sessions create-by-name` | `POST /v2/agents/name/{name}/sessions` | `POST /v2/agents/{agent_id}/sessions with the permanent id` |
| `agents sessions send-chat-message` | `POST /v2/sessions/{id}/chat` | `POST /v2/sessions/{id}/run` |
| `agents sessions send-chat-message-stream` | `POST /v2/sessions/{id}/chat/stream` | `POST /v2/sessions/{id}/run/stream` |

Removed fields are kept so existing code compiles: `recurrence_cron` on batch definitions (scheduled definitions were removed) and `tools` on execution policies (moved to `mcp_servers.<server>.tools`). They are never sent.

### Behaviour changes

- `batches executions update-by-id` is removed, because the API removed `PUT /batch-executions/id/{id}`.
- `agents sessions send-run` and `send-run-stream` are new and attach a file with `--file` (`-f`).
- Commands for deprecated endpoints still work. The API marks the responses with a `Deprecation` header.
- Built against meibel-go v2.1.0.
