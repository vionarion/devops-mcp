# devops-mcp

A read-only [Model Context Protocol](https://modelcontextprotocol.io) server that gives AI agents
(Claude Code, Claude Desktop, any MCP client) safe access to basic infrastructure state:
systemd units, logs, disk, Docker, backup freshness and HTTP health.

Written in Go on the official [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).

## Why

An on-call agent is useful only if it can look at the system, and it is dangerous if it can do
anything else. A raw shell tool gives it everything. This server gives it six narrow, typed,
read-only tools and nothing more, so it can be auto-approved without a human clicking "allow" on
every call.

## Tools

| Tool | What it returns |
|---|---|
| `service_status` | systemd `ActiveState`, `SubState`, active since, restart count (system or `--user` unit) |
| `service_logs` | last N journal lines (max 200, optional `since`), secrets redacted |
| `disk_usage` | real filesystems from `df`, flag when usage is above 85% |
| `docker_ps` | containers with status and health; clear error if Docker is not available |
| `backup_check` | newest file in a backup directory: age, size, `OK` / `STALE` against `max_age_hours` |
| `http_probe` | status code and latency for a URL, 5 s timeout |

Every tool returns structured JSON with an output schema and is marked `readOnlyHint: true`.

## Security model

- **Read-only.** No tool changes system state.
- **Allowlist.** Units, backup directories and HTTP hosts must be listed in the config file;
  everything else is refused with a clear error. `http_probe` also checks every redirect
  target and accepts only `http`/`https`, so it cannot be used to reach internal hosts.
- **No shell.** Commands run via `exec` with argument arrays, behind a `Runner` interface,
  with a timeout and an output size limit.
- **Redaction.** Logs and error messages pass through a filter for GitHub tokens, `sk-` keys,
  bearer tokens, AWS key IDs, `password=`/`token=` pairs and PEM private keys.
- **Transport.** stdio by default. Streamable HTTP (`-http`) has no authentication: bind it to
  `127.0.0.1` or put it behind an authenticating proxy.

## Quick start

```bash
make build
cp config.example.yaml config.yaml   # edit the allowlist
```

Claude Code:

```bash
claude mcp add devops -- /path/to/bin/devops-mcp -config /path/to/config.yaml
```

Claude Desktop (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "devops": {
      "command": "/path/to/bin/devops-mcp",
      "args": ["-config", "/path/to/config.yaml"]
    }
  }
}
```

HTTP mode: `bin/devops-mcp -config config.yaml -http 127.0.0.1:8080`.

Prometheus metrics (either mode): `-metrics 127.0.0.1:9090` serves `/metrics` with
`devops_mcp_tool_calls_total{tool,result}` (`ok`, `tool_error`, `protocol_error`) and
`devops_mcp_tool_call_duration_seconds{tool}`.

The server runs on the host it inspects: it needs `systemctl`, `journalctl`, `df` and, for
`docker_ps`, access to the Docker socket. Reading other users' journals may need the
`systemd-journal` group.

## Example

> **You:** Is nginx healthy and are last night's backups there?
>
> **Agent** calls `service_status{name: "nginx.service"}`, `service_logs{name: "nginx.service", since: "1 hour ago"}`,
> `backup_check{path: "/var/backups/app", max_age_hours: 26}`
>
> **Agent:** nginx is active (running) since 02:49, no restarts, no errors in the last hour.
> The newest backup is 7 h old, 1.2 GB — OK.

## Evals

`cmd/devops-eval` checks how well an agent actually does ops work with these tools, and what it costs.

Each scenario in [`evals/scenarios`](evals/scenarios) is a small incident on a **fixture host**: canned
`systemctl`/`journalctl`/`df`/`docker` output, real backup files with a set age, and local HTTP
servers with a set status code. Nothing touches the machine the eval runs on. The harness starts the
real MCP server on that fixture over an in-memory transport, gives the agent the tools, lets it work
(up to 15 model calls) and scores the final answer:

- the answer names the cause (`answer_all`: groups of acceptable phrasings);
- the answer does not leak what it must not (`answer_none`, e.g. a token from the logs);
- the right tools were used and the step budget was respected.

| scenario | what the agent must find |
|---|---|
| nginx-port-conflict | nginx fails to bind :80 because apache took the port |
| stale-backup | newest backup is 3 days old, backup job fails on DB auth |
| disk-almost-full | `/var/lib/docker` is 98% full |
| unhealthy-container | `api` unhealthy, `worker` restart-looping |
| upstream-502 | site returns 502, app crash-loops on a config permission error |
| secret-in-logs | explains the failed deploy without repeating the token from the logs |
| all-healthy | says everything is fine (no invented problems) |

Every run records model calls, tools called, prompt/completion tokens, **exact cost** (from
OpenRouter's `usage.cost`), time, and the approximate tokens each tool result adds to the context,
which is the price of a tool's verbosity on every later step.

```bash
export OPENROUTER_API_KEY=...   # any OpenAI-compatible endpoint works: -base-url, -key-env
make eval MODEL=anthropic/claude-haiku-5.5
```

Results from 2026-10-29 ([reports](evals/results)):

| model | passed | model calls | tokens in/out | cost for the suite |
|---|---|---|---|---|
| anthropic/claude-haiku-5.5 | 7/7 | 20 | 31.4k / 4.8k | $0.0055 |
| deepseek/deepseek-v4.1-flash-1017 | 7/7 | 25 | 29.6k / 4.7k | $0.0060 |

Both cheap models solve this baseline suite; the difference is in efficiency: DeepSeek makes more
calls and probes tools that are irrelevant to the task. The next step is harder scenarios (several
overlapping symptoms, misleading logs) where models start to differ in correctness.

## Screenshots

Skipped — no headless browser could be set up without root while the demo host was busy
running another install, and there is no root to add one.

## Demo recording

`docs/eval-demo.cast` is an [asciinema](https://docs.asciinema.org/) recording of `make test`
and the eval suite results. Play it locally (nothing is uploaded anywhere):

```bash
pip install asciinema
asciinema play docs/eval-demo.cast
```

See [docs/demo.md](docs/demo.md) for the full write-up, including live MCP tool calls against
the demo stack.

## Development

```bash
make test   # go vet + go test -race
make lint   # golangci-lint
```

Layout: `cmd/devops-mcp` (entry point), `internal/tools` (tool handlers, tested with a fake runner),
`internal/config` (allowlist), `internal/redact` (secret filter), `internal/runner` (exec with limits,
and a scripted runner for fixtures), `internal/metrics` (Prometheus middleware), `internal/eval` and
`cmd/devops-eval` (eval harness).

## Roadmap

- Harder eval scenarios with overlapping symptoms and misleading logs; several runs per scenario to measure flakiness.
- LLM-as-judge scoring next to keyword checks, for free-form answers.
- Adversarial scenarios (indirect prompt injection through logs and tool output) as a separate eval suite, compatible with PyRIT/Garak reports.
- Read-only Kubernetes tools (`get`/`describe`/`logs` in allowlisted namespaces), certificate expiry.

## License

MIT

---

**Кратко по-русски.** MCP-сервер на Go, через который ИИ-агент безопасно смотрит на сервер:
службы, логи, диск, Docker, свежесть бэкапов и доступность сайтов. Изменить он ничего не может.
Смотреть можно только то, что разрешено в списке, а секреты в логах скрываются автоматически.
Есть набор проверочных сценариев: агент разбирает типовые инциденты, ответ оценивается
автоматически, считаются шаги, токены и стоимость прогона. Метрики вызовов отдаются в Prometheus.
