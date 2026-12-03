using System.Net;
using System.Text.Json;
using System.Text.Json.Nodes;
using Agent.Core;
using Xunit;
using static Agent.Core.Tests.SessionTests;

namespace Agent.Core.Tests;

public sealed class ResearchSearchTests
{
    private static readonly ChatRequest Request = new([new("user", "Find recycling")], "model", "conversation", 2, "run");
    private const string Created = """{"task":{"id":"task","status":"approved","scope":"public_web_search","search_available":true}}""";
    private const string Pending = """{"task":{"id":"task","status":"running","pending_search":{"id":"search","query":"Exact  query — punctuation?"}}}""";
    private const string Running = """{"task":{"id":"task","status":"running"}}""";

    [Theory]
    [InlineData(SearchDuration.Once, "once")]
    [InlineData(SearchDuration.Session, "session")]
    [InlineData(SearchDuration.Always, "always")]
    public async Task ChatCanWaitWhileClientReadsAndExplicitlyAllowsAnExactSearch(SearchDuration duration, string scope)
    {
        var chatting = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);
        var finish = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);
        int writes = 0;
        using var http = new HttpClient(new Handler(async call =>
        {
            switch (call.Method.Method + " " + call.RequestUri!.PathAndQuery)
            {
                case "POST /api/research/tasks?mode=search":
                    Assert.True(JsonNode.DeepEquals(JsonSerializer.SerializeToNode(Request), JsonNode.Parse(await call.Content!.ReadAsStringAsync())));
                    return Json(Created);
                case "POST /api/chat":
                    var payload = JsonNode.Parse(await call.Content!.ReadAsStringAsync())!;
                    Assert.Equal("task", payload["research_task_id"]!.GetValue<string>());
                    payload.AsObject().Remove("research_task_id");
                    Assert.True(JsonNode.DeepEquals(JsonSerializer.SerializeToNode(Request), payload));
                    chatting.SetResult();
                    await finish.Task.WaitAsync(TimeSpan.FromSeconds(2));
                    return Json("""{"reply":"done"}""");
                case "GET /api/research/tasks/task":
                    Assert.True(chatting.Task.IsCompleted);
                    return Json(Pending);
                case "POST /api/research/tasks/task/search":
                    writes++;
                    Assert.True(JsonNode.DeepEquals(JsonSerializer.SerializeToNode(new { id = "search", scope }), JsonNode.Parse(await call.Content!.ReadAsStringAsync())));
                    finish.SetResult();
                    return Json(Running);
                default: throw new InvalidOperationException(call.RequestUri.PathAndQuery);
            }
        }));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        var flow = new ResearchSearch(client, Request);
        await flow.PrepareAsync(default);
        var chat = flow.ChatAsync(default);
        await chatting.Task.WaitAsync(TimeSpan.FromSeconds(2));
        var prompt = Assert.IsType<PendingSearch>(await flow.ReadPendingAsync(default));
        Assert.Equal("Exact  query — punctuation?", prompt.Query);
        Assert.Equal(0, writes);
        await flow.AllowAsync(prompt, duration, default);
        Assert.Equal("done", (await chat).Text("reply"));
        Assert.Null(await flow.ReadPendingAsync(default)); // even an old poll cannot re-offer an accepted ID
        Assert.Equal(1, writes);
    }

    [Fact]
    public async Task AnOldQueryCannotBeApprovedAndAmbiguousWritesAreNotReplayed()
    {
        int polls = 0, writes = 0;
        using var http = new HttpClient(new Handler(call => Task.FromResult(call.RequestUri!.PathAndQuery switch
        {
            "/api/research/tasks?mode=search" => Json(Created),
            "/api/research/tasks/task" => Json(++polls == 1 ? Pending : Pending.Replace("\"search\"", "\"new\"")),
            "/api/research/tasks/task/search" when ++writes == 1 => new HttpResponseMessage(HttpStatusCode.ServiceUnavailable),
            _ => throw new InvalidOperationException(call.RequestUri.PathAndQuery)
        })));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        var flow = new ResearchSearch(client, Request);
        await flow.PrepareAsync(default);
        var old = (await flow.ReadPendingAsync(default))!;
        var current = (await flow.ReadPendingAsync(default))!;
        await Assert.ThrowsAsync<AgentException>(() => flow.AllowAsync(old, SearchDuration.Once, default));
        Assert.Equal(0, writes);
        await Assert.ThrowsAsync<AgentException>(() => flow.AllowAsync(current, SearchDuration.Once, default));
        await Assert.ThrowsAsync<AgentException>(() => flow.AllowAsync(current, SearchDuration.Always, default));
        Assert.Equal(1, writes);
    }

    [Theory]
    [InlineData("cancelled", true)]
    [InlineData("completed", false)]
    public async Task StopUsesTheBoundTaskAndDoesNotTreatCompletionAsCancellation(string status, bool cancelled)
    {
        using var http = new HttpClient(new Handler(async call =>
        {
            if (call.RequestUri!.PathAndQuery == "/api/research/tasks?mode=search") return Json(Created);
            Assert.Equal("/api/research/tasks/task/stop", call.RequestUri.PathAndQuery);
            Assert.Equal(HttpMethod.Post, call.Method);
            Assert.Equal("{}", await call.Content!.ReadAsStringAsync());
            return Json(JsonSerializer.Serialize(new { task = new { id = "task", status } }));
        }));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        var flow = new ResearchSearch(client, Request);
        await flow.PrepareAsync(default);
        Assert.Equal(cancelled, await flow.StopAsync(default));
    }

    [Fact]
    public async Task StopDoesNotLetAnOutstandingPollRestoreAnOldPrompt()
    {
        var polling = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);
        var release = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);
        int polls = 0;
        using var http = new HttpClient(new Handler(async call =>
        {
            switch (call.Method.Method + " " + call.RequestUri!.PathAndQuery)
            {
                case "POST /api/research/tasks?mode=search": return Json(Created);
                case "GET /api/research/tasks/task":
                    if (++polls == 2)
                    {
                        polling.SetResult();
                        await release.Task.WaitAsync(TimeSpan.FromSeconds(2));
                    }
                    return Json(Pending);
                case "POST /api/research/tasks/task/stop": return Json("""{"task":{"id":"task","status":"cancelled"}}""");
                default: throw new InvalidOperationException("Stopped search attempted another write.");
            }
        }));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        var flow = new ResearchSearch(client, Request);
        await flow.PrepareAsync(default);
        var prompt = Assert.IsType<PendingSearch>(await flow.ReadPendingAsync(default));
        var delayed = flow.ReadPendingAsync(default);
        await polling.Task.WaitAsync(TimeSpan.FromSeconds(2));
        try { Assert.True(await flow.StopAsync(default)); }
        finally { release.SetResult(); }
        Assert.Null(await delayed);
        await Assert.ThrowsAsync<AgentException>(() => flow.AllowAsync(prompt, SearchDuration.Always, default));
    }

    [Fact]
    public async Task LegacyTaskCannotStartResearchOrFallBackToBroadApproval()
    {
        using var http = new HttpClient(new Handler(call =>
        {
            Assert.Equal("/api/research/tasks?mode=search", call.RequestUri!.PathAndQuery);
            return Task.FromResult(Json("""{"task":{"id":"legacy","status":"pending","scope":"public_web"}}"""));
        }));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        var flow = new ResearchSearch(client, Request);
        await Assert.ThrowsAsync<AgentException>(() => flow.PrepareAsync(default));
        await Assert.ThrowsAsync<AgentException>(() => flow.ChatAsync(default));
    }
}
