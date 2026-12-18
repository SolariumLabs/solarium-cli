# Codex

Install the CLI (see the main README), then add the MCP server to `~/.codex/config.toml`:

```toml
[mcp_servers.solarium]
command = "solarium"
args = ["mcp"]
# Optional: expose a secret to the server for secretEnv (e.g. a registry token).
# env = { SOLARIUM_API_KEY = "..." }  # prefer `solarium login` or your shell environment
```

Then copy [`AGENTS.snippet.md`](AGENTS.snippet.md) into your project's `AGENTS.md` so the agent follows the
quote-before-deploy rules.
