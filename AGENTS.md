# Agent Instructions

Use `llms.txt` as the primary compact API guide.
Use `openapi.yaml` for schema-level details.
Use `skill/lyai-image-generation-api/SKILL.md` when an agent supports Codex-style skills.

Rules:

- Ask the user for `LYAI_API_KEY` only if it is not provided in the environment or secret store.
- Do not ask for upstream provider keys.
- Do not put real keys in code, logs, commits, screenshots, or examples.
- Create at most the number of images requested by the user.
- Poll every 2 seconds by default.
- Stop polling after 15 minutes unless the user requests a longer wait.
- Create/poll responses are `{ ok: true, task: { id, status, results } }`.
- Use `task.status` for polling and `task.results[]` for downloads.
- Download only `task.results[]` items with `ok=true`, using `result.index`.
- Continue polling statuses: `queued`, `running`.
- Final statuses: `succeeded`, `partial_failed`, `failed`, `cancelled`, `interrupted`.
- Cancel with `POST /v1/image-tasks/{id}/cancel` only when the user asks to cancel.
- On `INTERNAL_ERROR`, report the API message; do not blindly retry.
