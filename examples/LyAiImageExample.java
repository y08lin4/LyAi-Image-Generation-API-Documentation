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