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
