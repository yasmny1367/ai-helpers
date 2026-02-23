
# ai-helpers — Minimal MCP server examples

This workspace contains two minimal Go examples demonstrating a tiny Model Context Protocol (MCP)-style HTTP server.

- `main.go` — root example: small MCP-like server exposing discovery, `GET /v1/models`, and `POST /v1/models/echo` that returns the input with a timestamp.
- `mcp-server/` — a small module with the same minimal server and a `README.md` with build instructions.

Quick run (no build):

```bash
cd /c/Users/Administrator/Desktop/ai-helpers
go run main.go
```

Build and run the packaged server:

```bash
cd mcp-server
go build -o mcp-server
./mcp-server
```

Example curl call:

```bash
curl -X POST http://localhost:8080/v1/models/echo \
	-H 'Content-Type: application/json' \
	-d '{"input":"hello"}'
```

This will return a JSON response that echoes the input and includes a timestamp. The code is intentionally minimal for local testing and demonstration; add TLS, auth, and production readiness as needed.

