using System.Net;
using System.Text.Json.Nodes;
using Daemon.Core;
using Xunit;
using static Daemon.Core.Tests.SessionTests;

namespace Daemon.Core.Tests;

public sealed class SearchPermissionsTests
{
    private const string Global = "b0f87f65-4f62-4eb8-bdc4-47ddd2eefca6";
    private const string Session = "032f9a17-87f5-41ec-a248-9320f85b8d2a";
    private const string GlobalEntry = "{\"id\":\"" + Global + "\",\"scope\":\"always\"}";

    [Fact]
    public async Task RevokingAConversationGrantUsesItsIdAndReadsBackOtherGrants()
    {
        string initial = $$"""{"grants":[{{GlobalEntry}}, {"id":"{{Session}}","scope":"session","conversation_id":"conversation","title":"Recycling"}]}""";
        int calls = 0;
        using var http = new HttpClient(new Handler(async call =>
        {
            Assert.Equal("everyoneagent_session=opaque", call.Headers.GetValues("Cookie").Single());
            switch (++calls)
            {
                case 1: Assert.Equal("/api/auth/me", call.RequestUri!.AbsolutePath); return Json("{}");
                case 2:
                    Assert.Equal(HttpMethod.Get, call.Method);
                    Assert.Equal("/api/research/permissions", call.RequestUri!.AbsolutePath);
                    return Json(initial);
                case 3:
                    Assert.Equal(HttpMethod.Post, call.Method);
                    Assert.Equal("/api/research/permissions/revoke", call.RequestUri!.AbsolutePath);
                    Assert.True(JsonNode.DeepEquals(JsonNode.Parse(await call.Content!.ReadAsStringAsync()), JsonNode.Parse($$"""{"id":"{{Session}}"}""")));
                    return Json($$"""{"grants":[{{GlobalEntry}}]}""");
                default: throw new InvalidOperationException("Unexpected repeat request.");
            }
        }));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault { Token = "opaque" }, http);
        await client.RestoreAsync();
        var permissions = new SearchPermissions(client);
        var before = await permissions.ReadAsync(default);
        Assert.Collection(before, item => Assert.Equal(new SearchGrant(Global, SearchDuration.Always, "", ""), item),
            item => Assert.Equal(new SearchGrant(Session, SearchDuration.Session, "conversation", "Recycling"), item));
        Assert.Equal(before[0], Assert.Single(await permissions.RevokeAsync(before[1], default)));
        Assert.Equal(3, calls);
    }

    [Theory]
    [InlineData("{}")]
    [InlineData("{\"grants\":null}")]
    [InlineData("{\"grants\":[{\"id\":\"x\",\"scope\":\"once\"}]}")]
    public async Task MissingOrUnsupportedGrantDataIsNotAnAuthoritativeEmptyList(string body)
    {
        using var http = new HttpClient(new Handler(_ => Task.FromResult(Json(body))));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        await Assert.ThrowsAsync<AgentException>(() => new SearchPermissions(client).ReadAsync(default));
    }

    [Theory]
    [InlineData(false)]
    [InlineData(true)]
    public async Task AFailedOrUnconfirmedRevocationDoesNotRetry(bool stillPresent)
    {
        int calls = 0;
        using var http = new HttpClient(new Handler(_ =>
        {
            calls++;
            return Task.FromResult(stillPresent ? Json($$"""{"grants":[{{GlobalEntry}}]}""") : new HttpResponseMessage(HttpStatusCode.ServiceUnavailable));
        }));
        using var client = new AgentClient(ServerEndpoint.Parse("https://agent.example"), new TestVault(), http);
        var global = new SearchGrant(Global, SearchDuration.Always, "", "");
        await Assert.ThrowsAsync<AgentException>(() => new SearchPermissions(client).RevokeAsync(global, default));
        Assert.Equal(1, calls);
    }
}
