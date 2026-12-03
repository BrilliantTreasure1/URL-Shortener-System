# Test Contract

## Version Under Test

- All tests are executed against version **v1.4.1**. All recorded results below correspond to this exact version.

## Test Environment (Containerized)

To standardize the tests, all service resources are containerized in Docker. The current performance stack runs **three `url-service` replicas behind a single Nginx gateway**.

| Service           | cpus | memory | Host Ports                  | Volume          |
|-------------------|------|--------|-----------------------------|-----------------|
| postgres          | 1.0  | 1G     | 15432:5432                  | postgres_perf   |
| redis             | 0.5  | 512M   | 16379:6379                  | redis_perf      |
| rabbitmq          | 0.5  | 512M   | 25672:5672 + 15673:15672    | rabbitmq_perf   |
| jaeger            | 0.5  | 512M   | 16686, 4317, 4318           | —               |
| url-service (×3)  | 1.5  | 1G     | — (behind gateway)          | —               |
| analytics-service | 0.5  | 512M   | —                           | —               |
| gateway (nginx)   | 2.0  | 512M   | 8081:80                     | —               |
| k6                | no limit | —   | —                           | —               |

## Further Reading

- [`README.md`](README.md) — current performance environment architecture and run commands
- [`doc/`](doc/) — resolve performance experiments and historical records