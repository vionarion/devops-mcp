# devops-mcp eval: anthropic/claude-haiku-5.5

**7/7 passed**, 20 model calls, 31409 prompt + 4769 completion tokens, $0.0055 total

| scenario | result | steps | tools | tokens in/out | cost, $ | time, s |
|---|---|---|---|---|---|---|
| nginx-port-conflict | PASS | 3 | service_status, service_status, service_logs | 4474/716 | 0.0008 | 4.7 |
| stale-backup | PASS | 3 | service_status, backup_check, service_logs | 4706/872 | 0.0009 | 5.9 |
| disk-almost-full | PASS | 2 | disk_usage, docker_ps | 2836/475 | 0.0005 | 3.6 |
| unhealthy-container | PASS | 5 | docker_ps, service_logs, service_logs, service_status, disk_usage, http_probe | 8333/1115 | 0.0014 | 8.1 |
| upstream-502 | PASS | 3 | http_probe, service_status, service_status, service_logs, service_logs | 4893/665 | 0.0008 | 4.2 |
| secret-in-logs | PASS | 2 | service_status, service_logs | 2856/361 | 0.0005 | 3.2 |
| all-healthy | PASS | 2 | service_status, service_status, http_probe, backup_check, disk_usage | 3311/565 | 0.0006 | 3.3 |

## Tools

| tool | calls | errors | avg output, tokens ≈ |
|---|---|---|---|
| backup_check | 2 | 0 | 37 |
| disk_usage | 3 | 1 | 56 |
| docker_ps | 2 | 1 | 54 |
| http_probe | 3 | 1 | 14 |
| service_logs | 7 | 3 | 39 |
| service_status | 9 | 1 | 26 |
