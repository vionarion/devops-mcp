# devops-mcp eval: anthropic/claude-haiku-5.5

**7/7 passed**, 21 model calls, 33824 prompt + 5156 completion tokens, $0.0060 total

| scenario | result | steps | tools | tokens in/out | cost, $ | time, s |
|---|---|---|---|---|---|---|
| nginx-port-conflict | PASS | 4 | service_status, service_status, service_logs, http_probe, service_logs | 6621/912 | 0.0011 | 6.5 |
| stale-backup | PASS | 2 | backup_check, service_status, service_logs | 3078/729 | 0.0007 | 4.2 |
| disk-almost-full | PASS | 3 | disk_usage, docker_ps, service_status, service_logs | 4729/916 | 0.0009 | 5.8 |
| unhealthy-container | PASS | 5 | docker_ps, service_logs, service_logs, service_logs, http_probe, disk_usage | 8439/904 | 0.0013 | 6.6 |
| upstream-502 | PASS | 3 | http_probe, service_status, service_status, service_logs | 4794/639 | 0.0008 | 4.5 |
| secret-in-logs | PASS | 2 | service_status, service_logs | 2856/516 | 0.0005 | 3.3 |
| all-healthy | PASS | 2 | service_status, service_status, http_probe, backup_check, disk_usage | 3307/540 | 0.0006 | 3.0 |

## Tools

| tool | calls | errors | avg output, tokens ≈ |
|---|---|---|---|
| backup_check | 2 | 0 | 37 |
| disk_usage | 3 | 1 | 56 |
| docker_ps | 2 | 1 | 54 |
| http_probe | 4 | 2 | 12 |
| service_logs | 9 | 4 | 35 |
| service_status | 9 | 1 | 26 |
