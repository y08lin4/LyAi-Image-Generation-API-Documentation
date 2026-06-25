# LyAi Image Generation API

本项目是 LyAi 图像生成 API 的公开调用文档与 AI 接入说明。用户在 [https://ai-image.ailinyu.de/](https://ai-image.ailinyu.de/) 注册、配置上游 Key 并生成 Bearer API Key 后，即可通过 HTTP API 或 SDK 调用 LyAi 生成图片。

主要功能：

- 使用独立 `Bearer lyra_sk_xxx` 调用图像生成 API。
- 创建异步生图任务，立即返回任务 ID。
- 通过任务 ID 轮询任务状态。
- 下载每张成功生成的图片。
- 取消排队中或运行中的任务。
- 提供 curl、Python、TypeScript、Go、Java 示例。
- 提供 `openapi.yaml`、`llms.txt`、`AGENTS.md` 和 Codex Skill，方便把本仓库地址直接交给 AI 使用。

AI 或 SDK 只需要 LyAi Bearer API Key，不需要、也不应该接触用户的上游 provider Key。

Base URL:

```text
https://ai-image.ailinyu.de
```

准备：

1. 注册并登录：https://ai-image.ailinyu.de/
2. 在设置页保存云端上游 Key。
3. 在设置页生成 Bearer API Key。
4. 调用 `/v1/image-tasks`。

认证：

```http
Authorization: Bearer lyra_sk_xxx
```

## 创建任务

```bash
curl -X POST "https://ai-image.ailinyu.de/v1/image-tasks" \
  -H "Authorization: Bearer $LYAI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "provider": "image-2",
    "model": "gpt-image-2",
    "mode": "text-to-image",
    "prompt": "a cinematic portrait of a girl in neon rain",
    "ratio": "1:1",
    "resolution": "standard",
    "quality": "auto",
    "outputFormat": "png",
    "count": 1,
    "concurrency": 1
  }'
```

响应：

```json
{
  "ok": true,
  "task": {
    "id": "img_xxx",
    "status": "queued",
    "stage": "queued",
    "progress": 0
  }
}
```

## 查询任务

```bash
curl "https://ai-image.ailinyu.de/v1/image-tasks/img_xxx" \
  -H "Authorization: Bearer $LYAI_API_KEY"
```

继续轮询状态：

```text
queued
running
```

终态：

```text
succeeded
partial_failed
failed
cancelled
interrupted
```

## 取消任务

```bash
curl -X POST "https://ai-image.ailinyu.de/v1/image-tasks/img_xxx/cancel" \
  -H "Authorization: Bearer $LYAI_API_KEY"
```

响应格式同查询任务。`cancelled` 是终态。

## 下载图片

```bash
curl "https://ai-image.ailinyu.de/v1/image-tasks/img_xxx/images/0" \
  -H "Authorization: Bearer $LYAI_API_KEY" \
  -o result.png
```

## Python

```python
import os
import time
import requests

BASE_URL = os.getenv("LYAI_BASE_URL", "https://ai-image.ailinyu.de")
API_KEY = os.environ["LYAI_API_KEY"]
HEADERS = {"Authorization": f"Bearer {API_KEY}"}

payload = {
    "provider": "image-2",
    "model": "gpt-image-2",
    "mode": "text-to-image",
    "prompt": "a cinematic portrait of a girl in neon rain",
    "ratio": "1:1",
    "resolution": "standard",
    "quality": "auto",
    "outputFormat": "png",
    "count": 1,
    "concurrency": 1,
}

response = requests.post(f"{BASE_URL}/v1/image-tasks", json=payload, headers=HEADERS, timeout=30)
response.raise_for_status()
task = response.json()["task"]

final = {"succeeded", "partial_failed", "failed", "cancelled", "interrupted"}
while task["status"] not in final:
    time.sleep(2)
    response = requests.get(f"{BASE_URL}/v1/image-tasks/{task['id']}", headers=HEADERS, timeout=30)
    response.raise_for_status()
    task = response.json()["task"]

if task["status"] not in {"succeeded", "partial_failed"}:
    raise RuntimeError(task.get("error") or task["status"])

for result in task.get("results", []):
    if not result.get("ok"):
        continue
    image = requests.get(f"{BASE_URL}/v1/image-tasks/{task['id']}/images/{result['index']}", headers=HEADERS, timeout=60)
    image.raise_for_status()
    with open(f"result-{result['index']}.png", "wb") as f:
        f.write(image.content)
```

## TypeScript SDK

```ts
type TaskStatus = 'queued' | 'running' | 'succeeded' | 'partial_failed' | 'failed' | 'cancelled' | 'interrupted'

type CreateImageTaskRequest = {
  provider?: 'image-2' | 'banana'
  model?: string
  mode?: 'text-to-image'
  prompt: string
  ratio?: 'auto' | '1:1' | '2:3' | '3:2' | '3:4' | '4:3' | '9:16' | '16:9'
  resolution?: 'auto' | 'standard' | '2k' | '4k'
  quality?: 'auto' | 'low' | 'medium' | 'high'
  outputFormat?: 'png' | 'jpeg' | 'webp' | 'auto'
  count?: number
  concurrency?: number
}

export class LyAiImageClient {
  constructor(private apiKey: string, private baseUrl = 'https://ai-image.ailinyu.de') {}

  private headers(json = false) {
    return { Authorization: `Bearer ${this.apiKey}`, ...(json ? { 'Content-Type': 'application/json' } : {}) }
  }

  async createTask(input: CreateImageTaskRequest) {
    const res = await fetch(`${this.baseUrl}/v1/image-tasks`, {
      method: 'POST',
      headers: this.headers(true),
      body: JSON.stringify({
        provider: 'image-2', model: 'gpt-image-2', mode: 'text-to-image',
        ratio: '1:1', resolution: 'standard', quality: 'auto', outputFormat: 'png', count: 1, concurrency: 1,
        ...input,
      }),
    })
    if (!res.ok) throw new Error(await res.text())
    return (await res.json()).task
  }

  async getTask(id: string) {
    const res = await fetch(`${this.baseUrl}/v1/image-tasks/${encodeURIComponent(id)}`, { headers: this.headers() })
    if (!res.ok) throw new Error(await res.text())
    return (await res.json()).task
  }

  async waitForTask(id: string, intervalMs = 2000, timeoutMs = 15 * 60_000) {
    const final = new Set<TaskStatus>(['succeeded', 'partial_failed', 'failed', 'cancelled', 'interrupted'])
    const deadline = Date.now() + timeoutMs
    while (Date.now() < deadline) {
      const task = await this.getTask(id)
      if (final.has(task.status)) return task
      await new Promise((resolve) => setTimeout(resolve, intervalMs))
    }
    throw new Error(`Timed out waiting for ${id}`)
  }

  async cancelTask(id: string) {
    const res = await fetch(`${this.baseUrl}/v1/image-tasks/${encodeURIComponent(id)}/cancel`, { method: 'POST', headers: this.headers() })
    if (!res.ok) throw new Error(await res.text())
    return (await res.json()).task
  }

  async downloadImage(taskId: string, index = 0) {
    const res = await fetch(`${this.baseUrl}/v1/image-tasks/${encodeURIComponent(taskId)}/images/${index}`, { headers: this.headers() })
    if (!res.ok) throw new Error(await res.text())
    return new Uint8Array(await res.arrayBuffer())
  }
}

// Node.js usage:
// const client = new LyAiImageClient(process.env.LYAI_API_KEY!)
```

## Go

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const baseURL = "https://ai-image.ailinyu.de"

type Task struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Results []struct {
		Index int  `json:"index"`
		OK    bool `json:"ok"`
	} `json:"results"`
	Error string `json:"error"`
}

type taskResponse struct {
	Task Task `json:"task"`
}

func main() {
	apiKey := os.Getenv("LYAI_API_KEY")
	if apiKey == "" {
		panic("set LYAI_API_KEY")
	}
	client := &http.Client{Timeout: 60 * time.Second}

	payload := map[string]any{
		"provider": "image-2", "model": "gpt-image-2", "mode": "text-to-image",
		"prompt": "a cinematic portrait of a girl in neon rain", "ratio": "1:1",
		"resolution": "standard", "quality": "auto", "outputFormat": "png",
		"count": 1, "concurrency": 1,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	req, err := http.NewRequest("POST", baseURL+"/v1/image-tasks", bytes.NewReader(body))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	var response taskResponse
	decodeJSON(client, req, &response)

	final := map[string]bool{"succeeded": true, "partial_failed": true, "failed": true, "cancelled": true, "interrupted": true}
	task := response.Task
	for !final[task.Status] {
		time.Sleep(2 * time.Second)
		req, err = http.NewRequest("GET", baseURL+"/v1/image-tasks/"+task.ID, nil)
		if err != nil {
			panic(err)
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		decodeJSON(client, req, &response)
		task = response.Task
	}
	if task.Status != "succeeded" && task.Status != "partial_failed" {
		panic(task.Error)
	}

	for _, r := range task.Results {
		if !r.OK {
			continue
		}
		req, err = http.NewRequest("GET", fmt.Sprintf("%s/v1/image-tasks/%s/images/%d", baseURL, task.ID, r.Index), nil)
		if err != nil {
			panic(err)
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		data := readBytes(client, req)
		if err := os.WriteFile(fmt.Sprintf("result-%d.png", r.Index), data, 0644); err != nil {
			panic(err)
		}
	}
}

func decodeJSON(client *http.Client, req *http.Request, target any) {
	res, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		data, _ := io.ReadAll(res.Body)
		panic(fmt.Sprintf("HTTP %d: %s", res.StatusCode, data))
	}
	if err := json.NewDecoder(res.Body).Decode(target); err != nil {
		panic(err)
	}
}

func readBytes(client *http.Client, req *http.Request) []byte {
	res, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		data, _ := io.ReadAll(res.Body)
		panic(fmt.Sprintf("HTTP %d: %s", res.StatusCode, data))
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}
	return data
}
```

## Java

Requires Java 11+ and Jackson.

```java
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Duration;
import java.util.Set;

public class LyAiImageExample {
  static final String BASE_URL = "https://ai-image.ailinyu.de";
  static final ObjectMapper JSON = new ObjectMapper();

  public static void main(String[] args) throws Exception {
    String apiKey = System.getenv("LYAI_API_KEY");
    if (apiKey == null || apiKey.isBlank()) throw new IllegalStateException("set LYAI_API_KEY");
    HttpClient client = HttpClient.newHttpClient();

    String payload = "{"
      + "\"provider\":\"image-2\","
      + "\"model\":\"gpt-image-2\","
      + "\"mode\":\"text-to-image\","
      + "\"prompt\":\"a cinematic portrait of a girl in neon rain\","
      + "\"ratio\":\"1:1\","
      + "\"resolution\":\"standard\","
      + "\"quality\":\"auto\","
      + "\"outputFormat\":\"png\","
      + "\"count\":1,"
      + "\"concurrency\":1"
      + "}";

    JsonNode task = sendJson(client, apiKey, "POST", "/v1/image-tasks", payload).get("task");
    String taskId = task.get("id").asText();
    Set<String> finalStates = Set.of("succeeded", "partial_failed", "failed", "cancelled", "interrupted");
    while (!finalStates.contains(task.get("status").asText())) {
      Thread.sleep(2000);
      task = sendJson(client, apiKey, "GET", "/v1/image-tasks/" + taskId, null).get("task");
    }
    if (!Set.of("succeeded", "partial_failed").contains(task.get("status").asText())) {
      throw new RuntimeException(task.path("error").asText(task.get("status").asText()));
    }
    for (JsonNode result : task.path("results")) {
      if (!result.path("ok").asBoolean()) continue;
      int index = result.get("index").asInt();
      byte[] image = sendBytes(client, apiKey, "/v1/image-tasks/" + taskId + "/images/" + index);
      Files.write(Path.of("result-" + index + ".png"), image);
    }
  }

  static JsonNode sendJson(HttpClient client, String apiKey, String method, String path, String body) throws Exception {
    HttpRequest.Builder builder = HttpRequest.newBuilder(URI.create(BASE_URL + path))
      .timeout(Duration.ofSeconds(60))
      .header("Authorization", "Bearer " + apiKey);
    if (body == null) builder.GET();
    else builder.method(method, HttpRequest.BodyPublishers.ofString(body)).header("Content-Type", "application/json");
    HttpResponse<String> response = client.send(builder.build(), HttpResponse.BodyHandlers.ofString());
    if (response.statusCode() < 200 || response.statusCode() >= 300) throw new RuntimeException(response.body());
    return JSON.readTree(response.body());
  }

  static byte[] sendBytes(HttpClient client, String apiKey, String path) throws Exception {
    HttpRequest request = HttpRequest.newBuilder(URI.create(BASE_URL + path))
      .timeout(Duration.ofSeconds(60))
      .header("Authorization", "Bearer " + apiKey)
      .GET()
      .build();
    HttpResponse<byte[]> response = client.send(request, HttpResponse.BodyHandlers.ofByteArray());
    if (response.statusCode() < 200 || response.statusCode() >= 300) throw new RuntimeException(new String(response.body()));
    return response.body();
  }
}
```

## 错误码

```text
UNAUTHORIZED              Bearer Key 缺失或无效
UPSTREAM_KEY_REQUIRED     账号未保存对应上游云端 Key
TASK_CREATE_FAILED        创建任务失败
TASK_NOT_FOUND            任务不存在
TASK_IMAGE_NOT_FOUND      图片不存在或未成功
BAD_JSON                  请求体不是有效 JSON
INTERNAL_ERROR           服务端内部错误；报告 API message，不要盲目重试
```

## AI 入口

- `llms.txt`
- `openapi.yaml`
- `AGENTS.md`
- `skill/lyai-image-generation-api/SKILL.md`