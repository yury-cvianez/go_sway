# go_sway
load balancer between different servers running in Docker.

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


## Architecture

```
cli ──► Proxy ──► Destination Server ──► Response Feedback
            │                              
            └──► Routing Engine
                 │ 
                 └──► Backend List ──► Health Check
```
