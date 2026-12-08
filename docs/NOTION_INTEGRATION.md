# Notion page export

The backend provides an optional, explicit page export at `POST /api/v1/integrations/notion/pages`. It does not change PMS records or the frontend. Only an authenticated Super Admin can call it. The normal mutation audit middleware records the action.

## Setup

1. Create a Notion connection with page creation capability and share the intended parent page with it. Content access to that page is required.
2. Set `NOTION_API_KEY` in the backend environment or a secret manager. Use separate tokens for development, staging and production. Never put the token in frontend variables or source control. `.env` is ignored by Git.
3. The backend pins `Notion-Version: 2026-12-01` and sends JSON to `https://api.notion.com/v1/pages` over HTTPS.
4. Keep a private inventory of the token owner, purpose, environment, expiry, and rotation date. Limit production secret access. Prefer a finite token lifetime, replace PATs before expiry, and revoke unused tokens. Rotation is performed in Notion and the deployment secret store; the PMS does not rotate tokens itself.

## Request

Send an authenticated JSON request with a Notion parent page ID and Markdown whose first line begins with `# `:

```json
{
  "parent_page_id": "0123456789abcdef0123456789abcdef",
  "markdown": "# Example page\n\nExample content."
}
```

The endpoint sends a `parent` page object and `markdown` to Notion. On success it returns HTTP 201 with the Notion page `id` and `url`. It rejects empty or oversized Markdown and invalid parent IDs before calling Notion. If the token is absent it returns 503. Upstream errors return a sanitized response; tokens and Notion response bodies are never returned. HTTP 429 is retried up to twice using `Retry-After` when it is a number of seconds or HTTP date, otherwise exponential backoff. Requests have a 30-second deadline. A final 429 includes `retry_after` and forwards the `Retry-After` header.

## Security and operation

Grant only required capabilities and share only necessary pages. For a shared application that needs per-user Notion authorization, use a public connection with server-side OAuth rather than this single server token.

The repository includes a Notion credential check in `scripts/check_notion_secrets.py` and runs it on push and pull request in `.github/workflows/notion-secret-check.yml`. To reject likely credentials before local commits, run `git config core.hooksPath .githooks`. The check reports file paths only, never token values. It is a focused check, so also enable the Git hosting provider's secret scanning and alerts to token owners, and make the CI check required in branch protection. These hosting settings cannot be enabled from this repository alone.

If a token may be exposed, revoke or refresh it immediately, replace it in every environment, test the new token, and review recent page/database changes and connections. Contact Notion support if unauthorized access is suspected. The endpoint does not implement OAuth, pagination, file uploads, MCP, webhooks, Workers, Admin API, or automatic PMS synchronization; their rules from the supplied checklist do not apply to the current integration.

The supplied Notion reference describes the page `parent` resource but does not specify its exact request shape. A live call requires a valid token and a shared parent page; local tests use a mock server. Verify the request shape against the current official Notion documentation before production use.
