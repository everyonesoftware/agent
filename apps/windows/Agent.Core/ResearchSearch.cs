using System.Text.Json.Nodes;

namespace Agent.Core;

public enum SearchDuration { Once, Session, Always }
public sealed record PendingSearch(string Id, string Query);

/// <summary>The query-specific protocol for a single opted-in chat turn.</summary>
public sealed class ResearchSearch(AgentClient client, ChatRequest request)
{
    private string taskId = "";
    private PendingSearch? pending;
    private bool stopped;
    private readonly object decisions = new();
    private readonly HashSet<string> attempted = new(StringComparer.Ordinal);
    private readonly HashSet<string> acknowledged = new(StringComparer.Ordinal);
    private string TaskPath => taskId.Length > 0
        ? "/api/research/tasks/" + Wire.Segment(taskId)
        : throw new AgentException("Search could not be prepared.");

    public async Task PrepareAsync(CancellationToken token)
    {
        JsonNode result;
        try { result = await client.PostAsync("/api/research/tasks?mode=search", request, token); }
        catch (AgentException error) when (error.Status == 409)
        {
            throw new AgentException("Connect Brave Search in Settings → Web Research before searching.", error.Status);
        }
        var task = result["task"];
        string id = task.Text("id");
        if (string.IsNullOrWhiteSpace(id) || task.Text("scope") != "public_web_search" || task.Text("status") != "approved" || !task.Flag("search_available"))
            throw new AgentException("This server did not offer query-specific search permission.");
        taskId = id;
    }

    public async Task<JsonNode> ChatAsync(CancellationToken token)
    {
        _ = TaskPath;
        return await client.PostAsync("/api/chat", request.WithResearch(taskId), token);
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
