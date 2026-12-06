using System.Text.Json.Nodes;

namespace Daemon.Core;

public sealed record SearchGrant(string Id, SearchDuration Duration, string ConversationId, string Title);

public sealed class SearchPermissions(AgentClient client)
{
    public async Task<IReadOnlyList<SearchGrant>> ReadAsync(CancellationToken token) =>
        Parse(await client.GetAsync("/api/research/permissions", token));

    public async Task<IReadOnlyList<SearchGrant>> RevokeAsync(SearchGrant grant, CancellationToken token)
    {
        var remaining = Parse(await client.PostAsync("/api/research/permissions/revoke", new { id = grant.Id }, token));
        if (remaining.Any(item => item.Id == grant.Id)) throw new AgentException("The server did not confirm that permission was revoked.");
        return remaining;
    }

    private static IReadOnlyList<SearchGrant> Parse(JsonNode result)
    {
        if (result is not JsonObject response || response["grants"] is not JsonArray grants)
            throw new AgentException("The server did not return search permissions.");
        var ids = new HashSet<string>(StringComparer.Ordinal);
        var decoded = new List<SearchGrant>(grants.Count);
        foreach (var item in grants)
        {
            if (item is not JsonObject grant) throw new AgentException("The server returned an invalid search permission.");
            string id = grant.Text("id");
            if (string.IsNullOrWhiteSpace(id) || !ids.Add(id)) throw new AgentException("The server returned an invalid search permission.");
            SearchDuration duration = grant.Text("scope") switch
            {
                "session" => SearchDuration.Session,
                "always" => SearchDuration.Always,
                _ => throw new AgentException("The server returned an unsupported search permission.")
            };
            decoded.Add(new SearchGrant(id, duration, grant.Text("conversation_id"), grant.Text("title")));
        }
        return decoded.AsReadOnly();
    }
}
