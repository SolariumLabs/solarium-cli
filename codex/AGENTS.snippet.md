## Deploying on Solarium

- Use the `solarium` MCP tools. Call `list_solutions` for parameters; do not guess them.
- Never call `deploy` before `quote` and the user's explicit confirmation of the price (currency and billing period). Deploying starts billing.
- Never put secrets in `parameters`; pass `secretEnv` (`{param: ENV_VAR_NAME}`) and have the user export the variable.
- For CI, after the instance is deployed, call `ci_workflow` and write the result to `.github/workflows/solarium-deploy.yml`.
