# Claude Code

You need the `solarium` binary on your `PATH` ([install](../README.md#install)) and an API key
(portal > API keys).

## Option 1: the plugin (MCP server and skill)

```text
/plugin marketplace add SolariumLabs/solarium-cli
/plugin install solarium@solarium
```

Or from a shell: `claude plugin marketplace add SolariumLabs/solarium-cli`, then
`claude plugin install solarium@solarium`.

This adds the `solarium` MCP server (`solarium mcp`) and the `solarium-deploy` skill, which tells Claude to quote and
get your confirmation before every deploy and to keep secrets out of the chat.

## Option 2: just the MCP server

```sh
claude mcp add --scope user solarium -- solarium mcp
```

`--scope user` makes it available in every project; `--scope project` shares it with your team through `.mcp.json`.

## Credentials

The server needs an API key when Claude starts it. Either:

- run `solarium login --key '<id>$<secret>'` once (saved to your user config directory, mode 0600), or
- start Claude from a shell where `SOLARIUM_API_KEY` is exported.

For a secret the app needs, such as a private registry token, export it in the same shell
(`export GHCR_PULL_TOKEN=...`) and tell Claude the **name** of the variable. The tools take `secretEnv`
(`{"registry_password": "GHCR_PULL_TOKEN"}`), so the value never enters the conversation.

## Check it works

`/mcp` should list `solarium` as connected. Then ask "which Solarium organization am I logged in to?" (`whoami`) or
"what can I deploy on Solarium?" (`list_solutions`).

## Using it

> Deploy this repo's Dockerfile on Solarium as `web`, port 8080.

Claude reads the solution guide, shows you the **price**, waits for your yes, deploys, then offers to set up GitHub
Actions for redeploys. Deploying is marked as a destructive tool, so Claude Code also asks permission each time unless
you have allowed it.

Problems: see [troubleshooting](troubleshooting.md).
