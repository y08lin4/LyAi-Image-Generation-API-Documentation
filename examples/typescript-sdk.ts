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
