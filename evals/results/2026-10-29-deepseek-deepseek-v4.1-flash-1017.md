# devops-mcp eval: deepseek/deepseek-v4.1-flash-1017

**7/7 passed**, 25 model calls, 29595 prompt + 4719 completion tokens, $0.0060 total

| scenario | result | steps | tools | tokens in/out | cost, $ | time, s |
|---|---|---|---|---|---|---|
| nginx-port-conflict | PASS | 4 | service_status, service_status, disk_usage, docker_ps, service_logs, http_probe, service_logs, backup_check | 4912/889 | 0.0010 | 6.7 |
| stale-backup | PASS | 3 | service_status, backup_check, service_logs | 3326/575 | 0.0010 | 2.9 |
| disk-almost-full | PASS | 4 | disk_usage, docker_ps, backup_check, service_status, backup_check, service_status | 4604/792 | 0.0006 | 13.2 |
| unhealthy-container | PASS | 4 | docker_ps, disk_usage, http_probe, service_logs, service_status, backup_check | 4623/734 | 0.0004 | 16.0 |
| upstream-502 | PASS | 4 | http_probe, service_status, service_status, service_logs, service_logs, disk_usage | 4894/575 | 0.0013 | 2.8 |
| secret-in-logs | PASS | 3 | service_status, service_logs, service_logs | 3337/558 | 0.0007 | 4.2 |
| all-healthy | PASS | 3 | service_status, service_status, disk_usage, backup_check, http_probe, service_logs, service_logs | 3899/596 | 0.0010 | 7.3 |

## Tools

| tool | calls | errors | avg output, tokens ≈ |
|---|---|---|---|
| backup_check | 6 | 4 | 20 |
| disk_usage | 5 | 3 | 38 |
| docker_ps | 3 | 2 | 40 |
| http_probe | 4 | 2 | 13 |
| service_logs | 10 | 4 | 39 |
| service_status | 11 | 3 | 23 |
