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

## Development

```bash
make test   # go vet + go test -race
make lint   # golangci-lint
```

Layout: `cmd/devops-mcp` (entry point), `internal/tools` (tool handlers, tested with a fake runner),
`internal/config` (allowlist), `internal/redact` (secret filter), `internal/runner` (exec with limits).

## Roadmap

- **Evals.** A suite of typical ops tasks ("why is the service down", "is the backup fresh",
  "which disk is filling up") run against an agent on a fixture host, scored automatically:
  correct answer, tools used, steps taken.
- **Cost accounting.** Tokens and cost per task and per tool call, so tool design can be compared
  by price, not only by quality.
- **Metrics.** Prometheus metrics for tool calls, errors and latency.
- **More read-only tools.** Kubernetes (`kubectl get`/`describe` on allowlisted namespaces), certificates expiry.

## License

MIT

---

**Кратко по-русски.** MCP-сервер на Go, через который ИИ-агент безопасно смотрит на сервер:
службы, логи, диск, Docker, свежесть бэкапов и доступность сайтов. Изменить он ничего не может.
Смотреть можно только то, что разрешено в списке, а секреты в логах скрываются автоматически.
