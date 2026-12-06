using System.Net;
using System.Text.Json;
using System.Text.Json.Nodes;
using Daemon.Core;
using Xunit;
using static Daemon.Core.Tests.SessionTests;

namespace Daemon.Core.Tests;

public sealed class ResearchSearchTests
{
    private static readonly ChatRequest Request = new([new("user", "Find recycling")], "model", "conversation", 2, "run");
    private const string Created = """{"task":{"id":"task","status":"approved","scope":"public_web_search","search_available":true}}""";
    private const string Pending = """{"task":{"id":"task","status":"running","pending_search":{"id":"search","query":"Exact  query — punctuation?"}}}""";
    private const string Running = """{"task":{"id":"task","status":"running"}}""";

    private static HttpResponseMessage WithStatus(HttpStatusCode status, string body)
    {
        var response = Json(body);
        response.StatusCode = status;
        return response;
    }

    private static HttpResponseMessage PreparedTask() => WithStatus(HttpStatusCode.Created, Created);

    [Theory]
    [InlineData("Find recycling", HttpStatusCode.OK, """{"task":null}""")]
    [InlineData("/remember use metric units", HttpStatusCode.OK, """{"task":null}""")]
    [InlineData("Find recycling", HttpStatusCode.BadRequest, """{"error":"Invalid research mode."}""")]
    public async Task NullTaskOrExplicitLegacyRejectionSendsUnchangedOrdinaryChat(string content, HttpStatusCode status, string body)
    {
        var request = Request with { Messages = [new("user", content)] };
        var paths = new List<string>();
        using var http = new HttpClient(new Handler(async call =>
        {
            Assert.Equal(HttpMethod.Post, call.Method);
            string path = call.RequestUri!.PathAndQuery;
            paths.Add(path);
            Assert.True(JsonNode.DeepEquals(JsonSerializer.SerializeToNode(request), JsonNode.Parse(await call.Content!.ReadAsStringAsync())));
            return path switch
            {
                "/api/research/tasks?mode=auto" => WithStatus(status, body),
                "/api/chat" => Json("""{"reply":"ordinary reply"}"""),
                _ => throw new InvalidOperationException(path)
            };
        }));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        var flow = new ResearchSearch(client, request);
        await flow.PrepareAsync(default);
        Assert.False(flow.HasTask);
        Assert.Equal("ordinary reply", (await flow.ChatAsync(default)).Text("reply"));
        Assert.Equal(["/api/research/tasks?mode=auto", "/api/chat"], paths);
    }

    [Fact]
    public async Task LostPreparationReplyDoesNotRetryOrStartChat()
    {
        int requests = 0;
        using var http = new HttpClient(new Handler(call =>
        {
            Assert.Equal("/api/research/tasks?mode=auto", call.RequestUri!.PathAndQuery);
            requests++;
            throw new HttpRequestException("Preparation reply lost.");
        }));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        var flow = new ResearchSearch(client, Request);
        await Assert.ThrowsAsync<HttpRequestException>(() => flow.PrepareAsync(default));
        await Assert.ThrowsAsync<AgentException>(() => flow.ChatAsync(default));
        Assert.Equal(1, requests);
    }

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
                case "POST /api/research/tasks?mode=auto":
                    Assert.True(JsonNode.DeepEquals(JsonSerializer.SerializeToNode(Request), JsonNode.Parse(await call.Content!.ReadAsStringAsync())));
                    return PreparedTask();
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
        Assert.True(flow.HasTask);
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
            "/api/research/tasks?mode=auto" => PreparedTask(),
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
            if (call.RequestUri!.PathAndQuery == "/api/research/tasks?mode=auto") return PreparedTask();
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
                case "POST /api/research/tasks?mode=auto": return PreparedTask();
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

    [Theory]
    [InlineData(HttpStatusCode.Created, """{"task":{"id":"legacy","status":"pending","scope":"public_web"}}""")]
    [InlineData(HttpStatusCode.Created, """{"task":null}""")]
    [InlineData(HttpStatusCode.OK, "{}")]
    [InlineData(HttpStatusCode.OK, Created)]
    [InlineData(HttpStatusCode.ServiceUnavailable, """{"task":null}""")]
    [InlineData(HttpStatusCode.BadRequest, """{"error":"Invalid research request."}""")]
    [InlineData(HttpStatusCode.BadRequest, """{"error":"Invalid research mode"}""")]
    [InlineData(HttpStatusCode.ServiceUnavailable, """{"error":"Invalid research mode."}""")]
    public async Task InvalidPreparationCannotStartChatOrFallBackToBroadApproval(HttpStatusCode status, string body)
    {
        using var http = new HttpClient(new Handler(call =>
        {
            Assert.Equal("/api/research/tasks?mode=auto", call.RequestUri!.PathAndQuery);
            return Task.FromResult(WithStatus(status, body));
        }));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        var flow = new ResearchSearch(client, Request);
        await Assert.ThrowsAsync<AgentException>(() => flow.PrepareAsync(default));
        await Assert.ThrowsAsync<AgentException>(() => flow.ChatAsync(default));
    }
}
