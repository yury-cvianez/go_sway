# go_sway
A small HTTP load balancer written in Go, with no dependencies outside the standard library. It spreads requests across backend servers running in Docker, takes unhealthy servers out of rotation on its own, and retries safe requests on another server when one fails.

## Quick start

Requirements: Docker with the Compose plugin.

```bash
git clone https://github.com/yury-cvianez/go_sway.git
cd go_sway

# 1
cp .env.example .env

# 2
mkdir -p config
cp catalog.example.json config/catalog.json

# 3
docker compose up --build
```

### Example configuration

`.env`, with one `PORTn`/`NAMEIDn` pair per backend (`n` = `BACKEND_ID`):
```env
PORT1=5215
NAMEID1=Backend1
PORT2=5316
NAMEID2=Backend2
PORT3=5417
NAMEID3=Backend3
```

`config/catalog.json`. Inside the Compose network, backends are reached by **service name**, not `localhost`:
```json
{
  "servers": [
    { "name": "backend1", "host": "backend1", "port": 5215 },
    { "name": "backend2", "host": "backend2", "port": 5316 },
    { "name": "backend3", "host": "backend3", "port": 5417 }
  ]
}
```

## Parts
- **Backend Listeners**
```
Available servers/services
```

- **Choice Algorithm**
```
Round-robin system one server at a time and least-connection or 
same cliente always on the same server
```

- **Health Check**
```
Periodically checks which servers are alive
```

- **Proxy**
```
The party that receives the request of the client, redirects it to a backend,
receives the response and returns the output.
```

## Addr's
- 001: Threshold unhealty; block an available server after two consecutive health check failure.
- 002: Threshold healty; returns server after two consecutive health check successes.
- 003: Configured Servers; can be configured in the file json. 
- 004: Retry once on another server, **idempotent methods only**.
- 005: Server state is published with `atomic.Pointer` + copy-on-write.
- 006: Round-robin with `atomic.Int64` (`counter % healthyServers`). 
- 007: Only the proxy publishes a port. Backends are internal.

## Architecture

- Overview
```
cli ──► Proxy (P1) ──► Destination Server
            │                              
            └──► Routing Engine
                 │ 
                 └──► Selection Algorithm (P2)
                 │ 
                 └──► Backend List (P3) ──► Health Check (P4)
```

- Algorithm
```
                ┌──────────────────────── go_sway proxy (:3000) ─────────────────────────┐
                │                                                                        │
client ───────► │  ReverseProxy ──► Rewrite ──► Referral ──► Round-robin (atomic counter)│
                │       │                          ▲                                     │
                │       │                          │ reads healthy servers               │
                │       ▼                          │                                     │
                │  Transport chain           Backend list (atomic.Pointer, copy-on-write)│
                │   ├─ errorCheck (503 if none)    ▲                                     │
                │   └─ retry (idempotent only)     │ updates state                       │
                │       │                    Health checker (every 10s, GET /health)      │
                └───────┼────────────────────────────────────────────────────────────────┘
                        ▼
              backend1 / backend2 / backend3   (internal network only)
              
When opening an internal request to ask for 
a server path to be provided the following occurs:

- First, the referral evaluates the available server 
that have been checked and are healthy

- After, Dynamically and depending on the number 
available servers, the ticket machine uses an atomic 
counter that ensures value consistency across 
simultaneos requests, allowing it to track the 
request count, So the password is generated 
based on the remainder of a division, 
where the dividend is the counter and the divisor 
is the number of servers we have and we have our chosen one.
```

| Package         | Responsibility                                                  |
|-----------------|-----------------------------------------------------------------|
| `src/backends`  | Loads the catalog and holds the server list (`atomic.Pointer`). |
| `src/checker`   | Periodic health checks and threshold counters.                  |
| `src/machine`   | Round-robin "ticket dispenser" (atomic counter % N).            |
| `src/referral`  | Filters healthy servers and asks the machine for the next one.  |
| `src/proxy`     | `httputil.ReverseProxy`, retry transport, error mapping.        |
| `min_servers`   | Minimal backend: `/identity` and `/health`.                     |
