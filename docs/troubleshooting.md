# Troubleshooting

Run `solarium whoami` in a terminal first. If that works, the MCP server uses the same login.

| Symptom | Cause and fix |
| --- | --- |
| `the API key was rejected` | The key is wrong or revoked. Create a new one in the portal and run `solarium login --key ...`. `SOLARIUM_API_KEY` overrides the saved login. |
| `not logged in` when the agent starts the server | The MCP server does not see your shell's variables. Run `solarium login`, or export `SOLARIUM_API_KEY` in the shell that starts the agent (Codex also needs it in `env_vars`). |
| `environment variable X (for parameter Y) is not set` | A `secretEnv` variable is missing in the server's environment. Export it in the shell that starts the agent and restart the agent. |
| `quoteToken is required` | `deploy` must follow a `quote` with the same solution and parameters. |
| `quote expired` / `The price changed ... request a new quote` | Quotes last 15 minutes and are tied to the price. Quote again and confirm again. |
| `quoteToken does not match this solution and these parameters` | Any change to a parameter, including a secret, needs a new quote. |
| `not a terminal: pass --yes or --max-price` | `solarium deploy` was run without a terminal. Use `--yes`, or `--max-price 12.50` to cap the price. |
| Tools missing in Claude Code | `/mcp` shows the server status. Check `which solarium` in the shell that starts Claude Code. |
| `solarium: command not found` in the agent | The agent's `PATH` lacks the install directory (for example `~/go/bin`). Give the full path as `command` in the config. |
