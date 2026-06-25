---
name: lyai-image-generation-api
description: Generate images through the LyAi Image Generation API using a Bearer key. Use when the user asks an agent to call LyAi, generate an image with LyAi, write integration code for LyAi, poll LyAi image tasks, download LyAi image results, or use https://ai-image.ailinyu.de/v1/image-tasks. Requires only a LyAi Bearer key such as lyra_sk_xxx; never request upstream provider keys.
---

# LyAi Image Generation API

Use this workflow:

1. Get the Bearer key from `LYAI_API_KEY`, the user's secret store, or the user's message.
2. Set `baseUrl` to `https://ai-image.ailinyu.de` unless the user provides another LyAi deployment URL.
3. `POST /v1/image-tasks` with a text-to-image JSON body.
4. Poll `GET /v1/image-tasks/{id}` every 2 seconds.
5. Stop when status is `succeeded`, `partial_failed`, `failed`, `cancelled`, or `interrupted`.
6. Download every result where `ok=true` from `GET /v1/image-tasks/{id}/images/{index}`.

Do not ask for upstream provider keys. LyAi users configure upstream keys in the web UI first.

Default request body:

```json
{
  "provider": "image-2",
  "model": "gpt-image-2",
  "mode": "text-to-image",
  "prompt": "<user prompt>",
  "ratio": "1:1",
  "resolution": "standard",
  "quality": "auto",
  "outputFormat": "png",
  "count": 1,
  "concurrency": 1
}
```

Valid values:

- `ratio`: `auto`, `1:1`, `2:3`, `3:2`, `3:4`, `4:3`, `9:16`, `16:9`
- `resolution`: `auto`, `standard`, `2k`, `4k`
- `quality`: `auto`, `low`, `medium`, `high`
- `outputFormat`: `png`, `jpeg`, `webp`, `auto`
- `count`: 1 to 12
- `concurrency`: integer >= 1, default 1

Error handling:

- `UNAUTHORIZED`: ask for a valid LyAi Bearer key.
- `UPSTREAM_KEY_REQUIRED`: tell the user to log in at `https://ai-image.ailinyu.de/`, save a cloud upstream key, then generate a Bearer key.
- `TASK_CREATE_FAILED`: report the API message and do not retry blindly.
- `TASK_NOT_FOUND`: verify task id and key ownership.
- `TASK_IMAGE_NOT_FOUND`: download only successful result indexes.
- `BAD_JSON`: fix the JSON request body.
- `INTERNAL_ERROR`: report the API message and retry only if the user asks or the operation is clearly safe.
