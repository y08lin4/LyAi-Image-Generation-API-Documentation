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