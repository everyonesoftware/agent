using Daemon.Core;
using Xunit;

namespace Daemon.Core.Tests;

public sealed class DaemonAppearanceTests
{
    [Fact]
    public void MissingOrUnknownPreferenceResolvesToFox()
    {
        var path = Path.Combine(Path.GetTempPath(), "daemon-test-" + Guid.NewGuid(), "appearance.txt");
        var preferences = new DaemonAppearance(path);
        Assert.Equal("fox", preferences.Read());
        Assert.Throws<ArgumentException>(() => preferences.Save("../marten"));
        Assert.False(File.Exists(path));
    }

    [Theory]
    [InlineData("fox")]
    [InlineData("marten")]
    [InlineData("hare")]
    [InlineData("snow-leopard")]
    [InlineData("mottled-cat")]
    [InlineData("barn-owl")]
    public void PreferenceRoundTripsWithoutTouchingExistingEndpoint(string id)
    {
        string directory = Path.Combine(Path.GetTempPath(), "daemon-test-" + Guid.NewGuid());
        Directory.CreateDirectory(directory);
        try
        {
            string endpoint = Path.Combine(directory, "endpoint.txt");
            string path = Path.Combine(directory, "appearance.txt");
            File.WriteAllText(endpoint, "https://example.test/");
            var preferences = new DaemonAppearance(path);
            File.WriteAllText(path, "not-a-theme");
            Assert.Equal("fox", preferences.Read());
            preferences.Save(id);
            Assert.Equal(id, new DaemonAppearance(path).Read());
            Assert.Equal("https://example.test/", File.ReadAllText(endpoint));
            Assert.Equal(2, Directory.GetFiles(directory).Length);
        }
        finally { Directory.Delete(directory, recursive: true); }
    }
}
