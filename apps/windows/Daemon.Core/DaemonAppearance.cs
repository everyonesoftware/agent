namespace Daemon.Core;

public sealed class DaemonAppearance(string path)
{
    public const string DefaultId = "fox";
    public static IReadOnlyList<string> Ids { get; } = Array.AsReadOnly(new[] { DefaultId, "marten", "hare", "snow-leopard", "mottled-cat", "barn-owl" });

    public string Read()
    {
        try
        {
            string id = File.ReadAllText(path);
            return Ids.Contains(id) ? id : DefaultId;
        }
        catch (Exception error) when (error is IOException or UnauthorizedAccessException) { return DefaultId; }
    }

    public void Save(string id)
    {
        if (!Ids.Contains(id)) throw new ArgumentException("Unknown Daemon theme.", nameof(id));
        Directory.CreateDirectory(Path.GetDirectoryName(path)!);
        string pending = path + "." + Guid.NewGuid().ToString("N") + ".tmp";
        try
        {
            File.WriteAllText(pending, id);
            File.Move(pending, path, overwrite: true);
        }
        finally { File.Delete(pending); }
    }
}
