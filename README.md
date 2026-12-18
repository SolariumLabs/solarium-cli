# solarium-cli

Deploy applications on [Solarium](https://solarium.sh) from your terminal, CI, or an AI agent (Claude Code, Codex).
Prices are shown before anything is billed, and the server refuses to deploy without a matching quote.

## Install

```sh
go install github.com/SolariumLabs/solarium-cli/cmd/solarium@latest
```

## Log in

Create an API key in the portal (Settings > API keys), then:

```sh
solarium login --key '<id>$<secret>'     # saved to your user config dir (mode 0600)
# or, for CI: export SOLARIUM_API_KEY=...
solarium whoami
```

## Deploy

```sh
solarium solutions
solarium quote  --solution "single container" --param name=web --param docker_image=ghcr.io/me/web:1 --param port=8080
solarium deploy --solution "single container" --param name=web --param docker_image=ghcr.io/me/web:1 --param port=8080
```

`deploy` prints the price and asks to confirm. Without a terminal use `--yes`, or `--max-price 12.50` to deploy only
if the quoted price is at most that. Redeploying an existing `name` updates it. Parameter values that are valid JSON
keep their type (`port=8080` is a number; `n='"123"'` is a string).

Secrets (for example a registry password) never go on the command line: `--secret-env registry_password=GHCR_PULL_TOKEN`
reads the value from that environment variable.

## CI

Deploy once with `solarium deploy` (it shows the price and asks), then:

```sh
solarium ci init --name web --port 8080 [--private-registry]
```

writes `.github/workflows/solarium-deploy.yml`: build the Dockerfile, push to ghcr.io, and redeploy with
[`SolariumLabs/zru-deploy-action`](https://github.com/SolariumLabs/zru-deploy-action). The workflow uses
`solution_id: 0`, so it can only update an existing instance: CI can never create (and bill) a new one. Add the
repository secret `SOLARIUM_API_KEY` (and `GHCR_PULL_TOKEN` with `read:packages` for a private image).

## Agents

`solarium mcp` is an MCP server (stdio) with the tools `whoami`, `list_solutions`, `quote`, `deploy`, `ci_workflow`.
The `deploy` tool needs the `quoteToken` from `quote`, and its description tells the agent to get the user's
confirmation first.

- **Claude Code:** `/plugin marketplace add SolariumLabs/solarium-cli`, then `/plugin install solarium@solarium`
  (adds the MCP server and the `solarium-deploy` skill). The `solarium` binary must be on your PATH.
- **Codex:** see [codex/README.md](codex/README.md).

## API contract

[`api/customer-api.yaml`](api/customer-api.yaml) is a copy of the OpenAPI spec owned by the Solarium backend. To
update it, copy the new file from the backend repo and run `go test ./...`; the tests check that the client only
calls documented paths.

## Development

```sh
go test ./...
```

Apache-2.0, see [LICENSE](LICENSE).
