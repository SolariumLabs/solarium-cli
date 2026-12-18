# Codex

You need the `solarium` binary on your `PATH` ([install](../README.md#install)) and an API key
(portal > API keys).

## Add the MCP server

In `~/.codex/config.toml` (or a trusted project's `.codex/config.toml`):

```toml
[mcp_servers.solarium]
command = "solarium"
args = ["mcp"]
# Names of variables to pass from the shell that starts Codex. Only the names go in this file.
env_vars = ["SOLARIUM_API_KEY", "GHCR_PULL_TOKEN"]
```

Or with the CLI, `codex mcp add solarium -- solarium mcp`, then add `env_vars` to the file it wrote. Use TOML syntax;
the table name is `mcp_servers` (underscore).

If you ran `solarium login` you do not need `SOLARIUM_API_KEY`: the server reads the saved login.

## Give the agent the rules

Copy [`codex/AGENTS.snippet.md`](../codex/AGENTS.snippet.md) into your project's `AGENTS.md`. It tells the agent to
call `quote`, get your confirmation of the price before `deploy`, and never put secrets in `parameters`.

## Secrets

Export the variable before starting Codex (`export GHCR_PULL_TOKEN=...`), list its name in `env_vars`, and tell the
agent the name. The tools take `secretEnv` (`{"registry_password": "GHCR_PULL_TOKEN"}`), so the value is not in the
conversation.

Problems: see [troubleshooting](troubleshooting.md).
