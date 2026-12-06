using System.Net;
using System.Text.Json.Nodes;

namespace Daemon.Core;

public enum SearchDuration { Once, Session, Always }
public sealed record PendingSearch(string Id, string Query);

/// <summary>Prepares an ordinary send for model-initiated, query-specific search.</summary>
public sealed class ResearchSearch(AgentClient client, ChatRequest request)
{
    private string? taskId;
    private bool prepared;
    private PendingSearch? pending;
    private bool stopped;
    private readonly object decisions = new();
    private readonly HashSet<string> attempted = new(StringComparer.Ordinal);
    private readonly HashSet<string> acknowledged = new(StringComparer.Ordinal);
    public bool HasTask => taskId is not null;
    private string TaskPath => taskId is not null
        ? "/api/research/tasks/" + Wire.Segment(taskId)
        : throw new AgentException("Search could not be prepared.");

    public async Task PrepareAsync(CancellationToken token)
    {
        var (status, body) = await client.PostWithStatusAsync("/api/research/tasks?mode=auto", request, token,
            acceptedBadRequest: "Invalid research mode.");
        // Only the old server's explicit mode rejection is safe to treat as ordinary chat.
        if (status == HttpStatusCode.BadRequest)
        {
            prepared = true;
            return;
        }
        if (body is not JsonObject result || !result.TryGetPropertyValue("task", out var task))
            throw new AgentException("This server did not offer query-specific search permission.");
        if (status == HttpStatusCode.OK && task is null)
        {
            prepared = true;
            return;
        }
        if (status != HttpStatusCode.Created || task is not JsonObject || task["id"] is not JsonValue idValue
            || !idValue.TryGetValue<string>(out var id) || string.IsNullOrWhiteSpace(id)
            || task["scope"] is not JsonValue scopeValue || !scopeValue.TryGetValue<string>(out var scope) || scope != "public_web_search"
            || task["status"] is not JsonValue stateValue || !stateValue.TryGetValue<string>(out var state) || state != "approved"
            || task["search_available"] is not JsonValue availableValue || !availableValue.TryGetValue<bool>(out bool available) || !available)
            throw new AgentException("This server did not offer query-specific search permission.");
        taskId = id;
        prepared = true;
    }

    public async Task<JsonNode> ChatAsync(CancellationToken token)
    {
        if (!prepared) throw new AgentException("Chat could not be prepared.");
        return await client.PostAsync("/api/chat", taskId is null ? request : request.WithResearch(taskId), token);
    }

    public async Task<PendingSearch?> ReadPendingAsync(CancellationToken token)
    {
        var task = BoundTask(await client.GetAsync(TaskPath, token));
        var search = task["pending_search"];
        string id = search.Text("id"), query = search.Text("query");
        lock (decisions)
        {
            pending = !stopped && task.Text("status") == "running" && !string.IsNullOrWhiteSpace(id)
                && !string.IsNullOrWhiteSpace(query) && !acknowledged.Contains(id) ? new PendingSearch(id, query) : null;
            return pending;
        }
    }

    public async Task AllowAsync(PendingSearch prompt, SearchDuration duration, CancellationToken token)
    {
        string scope = duration switch
        {
            SearchDuration.Once => "once", SearchDuration.Session => "session", SearchDuration.Always => "always",
            _ => throw new ArgumentOutOfRangeException(nameof(duration))
        };
        lock (decisions)
        {
            if (stopped || prompt != pending || !attempted.Add(prompt.Id))
                throw new AgentException("This search request changed or was already submitted.");
        }
        BoundTask(await client.PostAsync(TaskPath + "/search", new { id = prompt.Id, scope }, token));
        lock (decisions) acknowledged.Add(prompt.Id);
    }

    public async Task<bool> StopAsync(CancellationToken token)
    {
        var task = BoundTask(await client.PostAsync(TaskPath + "/stop", new { }, token));
        if (task.Text("status") != "cancelled") return false;
        lock (decisions) { stopped = true; pending = null; }
        return true;
    }

    private JsonNode BoundTask(JsonNode result)
    {
        var task = result["task"];
        if (task is null || task.Text("id") != taskId) throw new AgentException("The server returned a different search task.");
        return task;
    }
}
