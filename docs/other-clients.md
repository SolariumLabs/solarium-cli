# Other MCP clients

`solarium mcp` is a standard MCP server over stdio. Configure any client with:

```json
{
  "mcpServers": {
    "solarium": {
      "command": "solarium",
      "args": ["mcp"]
    }
  }
}
```

It reads the API key from `solarium login` or from `SOLARIUM_API_KEY` in the environment the client starts it with.
Prefer your client's way of passing environment variables from your shell over writing the key into a file you might
commit.

Tools: `whoami`, `list_solutions`, `quote`, `deploy`, `list_instances`, `delete_instance`, `ci_workflow`. If the client has no skill system, give the agent
the rules in [`codex/AGENTS.snippet.md`](../codex/AGENTS.snippet.md) (quote, confirm the price, never inline secrets).
