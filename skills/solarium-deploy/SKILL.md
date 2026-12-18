---
name: solarium-deploy
description: Deploy an application on Solarium (a container image or a LAMP stack) and set up GitHub Actions CI for it. Use when the user wants to host, deploy, redeploy or price an app on Solarium.
---

# Deploy on Solarium

Use the `solarium` MCP tools (or the `solarium` CLI if the tools are unavailable).

## Rules

- **Never deploy before the user has seen and confirmed the price.** Call `quote`, show the price with its currency and billing period, ask, and only then call `deploy` with the same arguments plus the `quoteToken`. Deploying starts billing.
- If `deploy` fails with "price changed" or "quote expired", quote again and ask again.
- **Never put a secret in `parameters`.** Pass secrets as `secretEnv` (`{"registry_password": "GHCR_PULL_TOKEN"}`): the value is read from that environment variable. Ask the user to export it; do not ask them to paste it into the chat.
- **Never delete an instance unless the user explicitly asked.** Call `list_instances`, repeat the exact name back to the user, and only after they confirm it call `delete_instance` with `name` and `confirm` both set to that name. Deleting is permanent and removes the instance's data. Never delete to retry a failed deploy or to tidy up.
- Do not guess parameters: read them from `list_solutions`.

## Flow

1. `whoami` to confirm the organization (if it fails with an API key error, the user must create a key in the portal under Settings > API keys and run `solarium login --key ...` or set `SOLARIUM_API_KEY`).
2. `list_solutions`, pick one with the user: *Single Container Application* (a Docker image) or *LAMP Stack (AWS)*.
3. For a container app, the image must already be pushed (`docker_image`, `port`). For a private image set `use_registry_credentials=true`, `registry_server`, `registry_username` and the password via `secretEnv`.
4. `quote`, show the price, get confirmation.
5. `deploy`. Report the URLs from the returned instance.
6. Offer CI once the instance exists: call `ci_workflow` (name, port, privateRegistry) and write the result to `.github/workflows/solarium-deploy.yml`. The workflow redeploys that existing instance on each push and cannot create a new one. Tell the user to add the repository secret `SOLARIUM_API_KEY` (and `GHCR_PULL_TOKEN`, a token with `read:packages`, for a private image).

Redeploying uses the same `name`: quote and deploy with it and the instance is updated.
