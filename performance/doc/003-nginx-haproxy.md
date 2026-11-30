# 003 — Nginx Gateway High Availability with HAProxy

> **Status: Historical / Rolled Back.** This document records an HAProxy + active/standby Nginx experiment. The performance environment was later rolled back to a single Nginx gateway (`gateway`) as the active runtime; see `performance/docker-compose.yml` and `performance/gateway/nginx.conf` for the current configuration.

## 1. Introduction

The previous performance experiments focused on improving the URL resolve path and scaling `url-service` horizontally.

- `001-resolve-performance-test.md` established the resolve-path baseline and investigated PostgreSQL connection-pool tuning and Redis caching.
- `002-resolve-performance-test.md` introduced three `url-service` replicas behind Nginx and evaluated horizontal application scaling.

This experiment has a different primary goal: **simulate the failure of the active Nginx gateway and verify that traffic is switched to a standby Nginx gateway.**

The reason for introducing a second gateway layer is to avoid making a single Nginx instance a single point of failure. HAProxy sits in front of two Nginx instances, monitors their health, sends normal traffic to the primary Nginx, and selects the standby Nginx when the primary is marked unavailable.

The two layers therefore have separate responsibilities:

- **HAProxy — gateway high availability:** detects an unavailable Nginx gateway and performs primary-to-standby failover.
- **Nginx — application load balancing:** distributes requests across the three `url-service` replicas.

The intention is not to balance normal traffic equally across both Nginx gateways. The intention is to keep one Nginx gateway ready to take over if the active gateway fails.

## 2. Objective and Expected Failure Scenario

The target scenario is:

1. The client sends requests to HAProxy.
2. HAProxy forwards requests to `gateway-active` (the primary Nginx).
3. The primary Nginx distributes requests across the three `url-service` replicas.
4. The primary Nginx becomes unavailable (for example, its container is stopped to simulate a failure).
5. HAProxy detects failed health checks against the primary Nginx.
6. After the configured failure threshold is reached, HAProxy marks the primary gateway as DOWN and routes new requests to `gateway-standby`.
7. The standby Nginx continues forwarding requests to the same application replica pool.

Expected high-level behavior:

### Normal operation

```text
Client
  |
  v
HAProxy
  |
  +----> gateway-active (Nginx, PRIMARY)
  |
  +----> gateway-standby (Nginx, BACKUP)
                    |
                    v
          url-service replicas (1, 2, 3)
```

### After primary Nginx failure

```text
Client
  |
  v
HAProxy
  |
  +----X gateway-active (Nginx, DOWN)
  |
  +----> gateway-standby (Nginx, BACKUP / ACTIVE FOR FAILOVER)
                    |
                    v
          url-service replicas (1, 2, 3)
```

The standby gateway is configured as a backup server in HAProxy. It should receive traffic only when the regular/primary gateway is unavailable.

## 3. Current Architecture

The request path defined in `performance/docker-compose.yml`, `performance/haproxy/haproxy.cfg`, and `performance/gateway/nginx.conf` is:

```text
                         Client / k6
                              |
                              v
                       HAProxy :80
                      (host port 8081)
                              |
                  +-----------+-----------+
                  |                       |
                  v                       v
          gateway-active          gateway-standby
             (Nginx)                  (Nginx)
             PRIMARY                  BACKUP
                  |                       |
                  +-----------+-----------+
                              |
                      Nginx upstream
                        least_conn
                              |
                 +------------+------------+
                 |            |            |
                 v            v            v
            url-service-1 url-service-2 url-service-3
                 |            |            |
                 +------------+------------+
                              |
                       PostgreSQL / Redis
```

Both Nginx gateways use the same Nginx configuration and connect to the same application replica pool. HAProxy is the only published entry point for this performance stack (`8081:80`).

Start the stack with three application replicas:

```bash
cd performance
docker compose up -d --build --scale url-service=3
```

## 4. Nginx: Application-Level Load Balancing

Nginx distributes requests across the three `url-service` containers.

Configuration file: `performance/gateway/nginx.conf`

### 4.1 Worker and Connection Settings

```nginx
worker_processes auto;
worker_rlimit_nofile 30000;

events {
    worker_connections 20000;
}
```

- `worker_processes auto` lets Nginx choose the worker-process count based on the available CPU cores.
- `worker_connections 20000` sets the maximum number of simultaneous connections that each worker can open.
- `worker_rlimit_nofile 30000` requests a higher per-worker file-descriptor limit.

These are configured limits, not a guarantee that the host/container can sustain that number of connections. Operating-system limits, container limits, CPU, memory, and upstream connection usage also matter.

### 4.2 Upstream Pool and Balancing Algorithm

```nginx
upstream url_servers {
    least_conn;
    server url-shortener-perf-url-service-1:8080 max_fails=3 fail_timeout=30s;
    server url-shortener-perf-url-service-2:8080 max_fails=3 fail_timeout=30s;
    server url-shortener-perf-url-service-3:8080 max_fails=3 fail_timeout=30s;
    keepalive 64;
}
```

The upstream group contains the three Compose-created `url-service` replicas.

The selected algorithm is `least_conn`. Nginx sends a new request to the server with the fewest active connections. This can be useful when request durations vary.

`max_fails=3` and `fail_timeout=30s` configure passive failure handling for upstream servers. They do not provide an independent active health-check probe.

`keepalive 64` configures the maximum number of idle keepalive connections cached by each worker for upstream servers. It is not a global limit of 64 connections for the entire Nginx instance.

### 4.3 Proxy and Connection Reuse

```nginx
location / {
    proxy_http_version 1.1;
    proxy_set_header Connection "";
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_pass http://url_servers;
}
```

The proxy uses HTTP/1.1 and clears the `Connection` header so upstream keepalive connections can be reused. It also forwards the host and client/proxy information.

### 4.4 Health Endpoint Used by HAProxy

```nginx
location = /haproxy-health {
    access_log off;
    add_header Content-Type text/plain;
    return 200 "OK\n";
}
```

HAProxy calls this endpoint to determine whether an Nginx gateway is responding.

**Health-check limitation:** this endpoint is served directly by Nginx and returns `200` without contacting the `url-service` upstream. It checks the Nginx gateway process/configuration path, not the health of the application replicas, Redis, or PostgreSQL. Therefore, this setup is specifically a test of **Nginx gateway failover**, not full end-to-end dependency health.

## 5. HAProxy: Detecting Nginx Failure and Switching to Standby

HAProxy is the external entry point for the performance environment.

Configuration file: `performance/haproxy/haproxy.cfg`

### 5.1 Global and Default Settings

```haproxy
global
    log stdout format raw local0
    maxconn 4096

defaults
    log     global
    mode    http
    option  httplog
    option  dontlognull
    option  http-server-close
    option  forwardfor except 127.0.0.0/8
    timeout connect 5s
    timeout client  60s
    timeout server  60s
    retries 3
```

The configuration enables HTTP mode and HTTP request logging, forwards client address information through `X-Forwarded-For`, and defines connection/request timeouts.

`maxconn 4096` is HAProxy's configured maximum concurrent connection count, subject to process and system limits.

`option http-server-close` closes the server-side connection after the response. This behavior should be considered when measuring connection reuse between HAProxy and Nginx.

### 5.2 Frontend

```haproxy
frontend http_front
    bind *:80
    default_backend nginx_backend
```

HAProxy listens on port 80 inside its container. Docker Compose publishes it on host port `8081`.

### 5.3 Primary and Backup Nginx Gateways

```haproxy
backend nginx_backend
    option httpchk GET /haproxy-health
    http-check expect status 200
    balance roundrobin
    server gateway-active gateway-active:80 check inter 2s fall 3 rise 2
    server gateway-standby gateway-standby:80 check inter 2s fall 3 rise 2 backup
```

The backend defines two Nginx servers:

- `gateway-active` is the primary Nginx gateway. It receives normal traffic while healthy.
- `gateway-standby` is marked with `backup`. HAProxy uses it when the primary server is unavailable.

Health-check settings:

| Setting | Meaning |
|---|---|
| `option httpchk GET /haproxy-health` | Send an HTTP GET health check to each Nginx gateway |
| `http-check expect status 200` | Treat HTTP 200 as a successful check |
| `inter 2s` | Check at two-second intervals |
| `fall 3` | Mark a gateway DOWN after three consecutive failed checks |
| `rise 2` | Mark a DOWN gateway UP after two consecutive successful checks |
| `backup` | Use the standby server only when no regular server is available |

With `inter 2s` and `fall 3`, failover is not instantaneous. Detection generally takes around three failed check intervals (approximately six seconds), depending on when the failure occurs relative to the health-check schedule and on connection/timeout behavior. Requests in flight at the moment of failure may fail; this configuration does not promise zero-downtime or zero-error failover.

`balance roundrobin` is declared, but there is only one regular server and one backup server. It does **not** mean that normal traffic is shared between both Nginx gateways. The `backup` designation implements the intended primary/standby behavior.

## 6. Simulating the Failure of the Active Nginx

The key experiment is to stop the active Nginx container while sending requests through HAProxy.

### 6.1 Start the Stack

```bash
cd performance
docker compose up -d --build --scale url-service=3
```

Check that the relevant containers are running:

```bash
docker compose ps
```

### 6.2 Verify Normal Operation

Send a request through HAProxy:

```bash
curl -i http://localhost:8081/1J9Mt4
```

The load-test script expects a `302` response because it disables redirect following:

```javascript
const res = http.get('http://haproxy/1J9Mt4');
check(res, {
  'status is 302': (r) => r.status === 302,
});
```

Run the existing k6 test if desired:

```bash
docker compose run --rm k6
```

### 6.3 Stop the Primary Nginx Gateway

In another terminal:

```bash
docker compose stop gateway-active
```

This simulates the primary Nginx gateway becoming unavailable. It does not stop HAProxy or the standby Nginx.

### 6.4 Observe Health-Check Detection

Follow HAProxy logs:

```bash
docker compose logs -f haproxy
```

HAProxy should detect that `gateway-active` no longer responds to its health checks. After three consecutive failed checks, it should mark the primary gateway DOWN and select `gateway-standby` for new requests.

Because the current configuration does not expose an HAProxy stats page or runtime stats socket, the existing setup does not provide a dedicated status dashboard. For stronger evidence of which Nginx handled each request, enable temporary per-gateway access logging or configure HAProxy's stats/runtime socket in a separate observability change.

### 6.5 Verify Requests Through the Standby Gateway

After allowing time for the health-check threshold to be reached, send requests again:

```bash
curl -i http://localhost:8081/1J9Mt4
```

The expected result is that new requests continue to receive the URL shortener response (normally `302`) through `gateway-standby`.

Repeat the k6 test during the failure window to measure:

- whether requests continue to succeed after failover;
- how many requests fail during failure detection;
- the duration of the transition;
- latency changes before, during, and after failover.

### 6.6 Restore the Primary Gateway

```bash
docker compose start gateway-active
```

HAProxy should mark it healthy again after two consecutive successful checks (`rise 2`). Since it is the regular server and the other server is configured as `backup`, normal traffic should return to `gateway-active`.

### 6.7 Important Test Notes

- `docker compose stop gateway-active` is intentional: it stops the container without removing it, so it can be started again for the recovery phase.
- The Compose `restart: unless-stopped` policy does not automatically undo an explicit manual stop. Start the service explicitly after the test.
- Do not claim that failover is seamless solely because a request succeeds after the standby is active. Record failed requests and the time required to detect the failure.
- To prove that the standby served the request, collect per-gateway access logs, add a temporary response-identifying header to each gateway, or inspect HAProxy server state using an explicitly configured stats/runtime interface.

## 7. Docker Compose Integration

The performance Compose file defines the following gateway services:

| Service | Role | Configured CPU | Memory limit | Exposure |
|---|---|---:|---:|---|
| `gateway-active` | Primary Nginx | 2.0 | 512 MB | Internal |
| `gateway-standby` | Standby Nginx | 2.0 | 512 MB | Internal |
| `haproxy` | Failover/load-balancing entry point | 1.0 | 256 MB | Host `8081` to container `80` |

Both Nginx containers mount the same `performance/gateway/nginx.conf`. HAProxy mounts `performance/haproxy/haproxy.cfg`.

The k6 service targets HAProxy, not either Nginx container directly. This is important: the test exercises the public entry point and allows HAProxy to perform the gateway selection.

## 8. What This Two-Layer Design Provides

| Layer | Responsibility | Failure/scaling behavior |
|---|---|---|
| HAProxy | Keep an Nginx gateway available | Primary-to-standby Nginx failover using HTTP health checks |
| Nginx | Distribute application requests | `least_conn` across three `url-service` replicas |
| `url-service` | Resolve short URLs | Application logic, Redis cache, and PostgreSQL persistence |

The reason for using two gateway layers is **availability at the Nginx gateway tier**. If the active Nginx gateway fails, HAProxy should route new requests to the standby Nginx gateway. Each Nginx instance independently provides the same application-level load balancing behavior.

This design reduces the single-point-of-failure risk associated with running only one Nginx gateway. It does not eliminate every possible single point of failure: HAProxy itself is currently a single instance, and shared infrastructure such as the application replicas, Redis, and PostgreSQL can still affect availability.

## 9. Limitations and Follow-up Work

1. **HAProxy is still a single point of failure.** A further HA design would be needed to protect the HAProxy entry point itself.
2. **The Nginx health endpoint is shallow.** It verifies that Nginx can answer the health URL, not that the application upstream or its dependencies are healthy.
3. **Failover has a detection window.** With `inter 2s` and `fall 3`, some requests may fail before HAProxy marks the primary DOWN.
4. **The current configuration lacks explicit failover telemetry.** Add HAProxy stats/runtime visibility and per-gateway request evidence before treating the experiment as fully measured.
5. **No performance conclusion is included here.** The actual failure test and k6 results should be recorded after running the experiment.

## 10. Conclusion

The main purpose of adding HAProxy in front of two Nginx gateways is to test gateway high availability: when the active Nginx fails, HAProxy detects the failure through HTTP health checks and switches new traffic to the standby Nginx.

Nginx remains responsible for distributing traffic across the three `url-service` replicas. HAProxy is responsible for choosing which Nginx gateway receives the traffic.

The next validation step is to run the failure simulation, record the failover detection time and request error rate, and verify with gateway-level evidence that traffic moved from `gateway-active` to `gateway-standby`.