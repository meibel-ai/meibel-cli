# Changelog

## 2.1.0

Generated from Meibel API 0.6.23. Compared with 2.0.12. Existing code keeps compiling: everything that changed shape keeps its published signature, and everything deprecated keeps working.

### New endpoints

| Endpoint | CLI command |
|---|---|
| `GET /v2/datasources/{id}/uploads` | `datasources file-uploads list` |
| `GET /v2/datasources/{id}/uploads/{upload_id}` | `datasources file-uploads get` |
| `GET /v2/datasources/{id}/ingest-runs` | `datasources ingest list-runs` |
| `GET /v2/datasources/{id}/ingest-runs/{run_id}/files` | `datasources ingest list-run-files` |
| `GET /v2/agents/id/{agent_id}` | `agents get-by-id` |
| `PUT /v2/agents/id/{agent_id}` | `agents save-by-id` |
| `DELETE /v2/agents/id/{agent_id}` | `agents delete-by-id` |
| `POST /v2/agents/id/{agent_id}/sessions` | `agents sessions create-by-id` |
| `GET /v2/agents/id/{agent_id}/sessions` | `agents sessions list-agent-by-id` |
| `GET /v2/agents/id/{agent_id}/versions, /versions/history, /versions/{version}; POST .../restore` | `agents versions ...` |
| `GET/POST /v2/agents/id/{agent_id}/deployments; GET/PATCH/DELETE .../deployments/{name}, .../history; PUT .../system-deployment` | `agents deployments ...` |
| `GET /v2/sessions/{session_id}/outputs` | `sessions get-outputs` |
| `POST /v2/sessions/{id}/run, /run/stream` | `agents sessions send-run, send-run-stream` |
| `DELETE /v2/datasources/{id}/data-elements/{data_element_id}` | `datasources data-elements delete` |
| `GET /v2/batch-executions/id/{execution_id}/items` | `batches executions list-items` |

### New fields

- Data elements: `stage`, `stage_status`, `stage_reason`, `is_stale`, `path`, `size`. Data element list and search accept `stage` and `stage_status` filters, so every file that failed a stage is one call.
- Ingest status: `outcome` (`succeeded`, `completed_with_errors`, `failed`), `failure` (stage, code, message), `summary` (processed, succeeded, failed) and `queued`. `errors` now reports the number of failed files; it was always 0 before.
- The synchronous upload response adds `upload_id` and `failed_files`. Ingest runs are listed with the new ingest-runs endpoints.
- Datasource list: optional `page_size` / `page_cursor`, and `next_cursor`. Without them the list returns every datasource, as before.
- Agents: permanent `agent_id` and `system_deployment_id`. Sessions: permanent `agent_id`, `deployment_id`, `owner`. Session execution details: `permanent_agent_id` (`agent_id` there stays the version id), `deployment_id`, `owner`.
- Citations: sources carry `datasource_id`, `original_filename`, `page_number`, `chunk_id`, `regions`, `tables`, `section_headings`, `tool_name`.
- Execution policies: `mcp_servers` with per-tool `require_approval`.

### Deprecated

Every deprecated endpoint keeps working. The gateway answers with a `Deprecation` header and a `Link` to the migration guide, https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id. No sunset date is set.

| Command's endpoint | Replacement |
|---|---|
| `POST /v2/agents/{agent_id}/sessions` | `POST /v2/agents/id/{agent_id}/sessions` with `version` |
| `POST /v2/agents/name/{name}/sessions` | `POST /v2/agents/id/{agent_id}/sessions` |
| `GET /v2/agents/{agent_id}/sessions` | `GET /v2/agents/id/{agent_id}/sessions` |
| `PUT, DELETE /v2/agents/{agent_id}` | `PUT, DELETE /v2/agents/id/{agent_id}` |
| `POST /v2/agents/{agent_id}/publish` | `PUT /v2/agents/id/{agent_id}/system-deployment` |
| `GET /v2/agents/{agent_id}/versions` | `GET /v2/agents/id/{agent_id}/versions` |
| `POST /v2/sessions/{id}/chat, /chat/stream` | `/run, /run/stream` |

Removed fields are kept so existing code compiles: `recurrence_cron` on batch definitions (scheduled definitions were removed) and `tools` on execution policies (moved to `mcp_servers.<server>.tools`). They are never sent.

### Behaviour changes

- `batches executions update-by-id` is removed, because the API removed `PUT /batch-executions/id/{id}`.
- `agents sessions send-run` and `send-run-stream` are new and attach a file with `--file` (`-f`).
- Commands for deprecated endpoints still work. The API marks the responses with a `Deprecation` header.
- Built against meibel-go v2.1.0.
