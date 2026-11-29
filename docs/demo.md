# Demo: devops-mcp against the demo-host demo stack

## 1. Build and deploy

Go isn't installed on demo-host, so the binary is cross-compiled on the bot server
(`GOROOT=~/.local/go`, Go 1.27.3) and copied over:

```bash
GOOS=linux GOARCH=amd64 go build -o devops-mcp ./cmd/devops-mcp
scp devops-mcp demo-host:~/
```

Config (`config.yaml` on demo-host) only allowlists the demo-stack services:

```yaml
units:
  - docker.service
backup_paths:
  - /home/demo/demo-stack/.secrets
http_hosts:
  - localhost:8080
  - localhost:9090
  - localhost:3000
```

## 2. Run it against the real demo stack

```bash
./devops-mcp -http 127.0.0.1:7900 -config config.yaml
```

Live tool calls against the running demo-stack (2026-11-25):

- `http_probe` on `http://localhost:8080/healthz` → `status_code: 200`, `latency_ms: 4`.
- `docker_ps` → all 6 demo-stack containers reported `running`/`healthy`, correctly listed
  alongside an unrelated pre-existing container on the same host without touching it.
- `disk_usage` → root filesystem at 9% used, no warnings.

All three ran as real MCP `tools/call` requests over the streamable-HTTP transport, not
mocked — confirming the read-only tools work against a live Docker host.

## 3. Eval scenarios (mocked fixtures + OpenRouter)

```bash
make eval MODEL=anthropic/claude-haiku-5.5
```

Run on 2026-11-25 with `anthropic/claude-haiku-5.5` via OpenRouter:

**7/7 scenarios passed**, 21 model calls, total cost **$0.0060** (well under the $0.05
budget). Full report: `evals/results/2026-11-25-anthropic-claude-haiku-5.5.md`.

| scenario | result | steps | cost, $ |
|---|---|---|---|
| nginx-port-conflict | PASS | 4 | 0.0011 |
| stale-backup | PASS | 2 | 0.0007 |
| disk-almost-full | PASS | 3 | 0.0009 |
| unhealthy-container | PASS | 5 | 0.0013 |
| upstream-502 | PASS | 3 | 0.0008 |
| secret-in-logs | PASS | 2 | 0.0005 |
| all-healthy | PASS | 2 | 0.0006 |

These scenarios use in-memory mock command/HTTP fixtures (see `internal/eval`), so they
don't touch any real host — only the LLM calls go out, to OpenRouter.
