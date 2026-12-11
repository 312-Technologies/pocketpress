# Agent API and MCP for blog publishing

Connect an AI editor through MCP or REST. Let it prepare drafts and previews, then choose which credentials can publish or schedule entries.

## Connect a client

An owner creates a credential in Settings → Agents. Store the token in the client’s secret store and connect through the Agent API or the MCP server. The capabilities request lists the scopes granted to that credential.

## Give a draft to a reviewer

An agent with draft access can prepare an entry and set its metadata. It can submit its work for review and, with preview access, share a temporary preview link. The editor can then request changes or approve the entry.

## Decide who can publish

Uploading media and publishing or scheduling content have separate permissions. Grant them to the clients that need them and revoke a credential from the same settings screen when an integration is retired.

[Set up an MCP client](https://pocketpress.312.sh/docs/guides/docs/agent-api.md#mcp-client-setup) · [Editorial workflow](https://pocketpress.312.sh/features/editorial-workflow/index.md)
