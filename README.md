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
- 003: Configured Servers; can be configured in the file json. 
  - **Example:** 
``` 
{
  "servers": [
    {
      "name": "backend1",
      "host": "localhost",
      "port": 5216
    },
    {
      "name": "backend2",
      "host": "localhost",
      "port": 5210
    }
  ]
}
```
- 004:  

## Architecture

- Overview
```
cli ──► Proxy (P1) ──► Destination Server ──► Response Feedback
            │                              
            └──► Routing Engine
                 │ 
                 └──► Selection Algorithm (P2)
                 │ 
                 └──► Backend List (P3) ──► Health Check (P4)
```

- Selection Algorithm
```
Proxy ──► OpenInternalRequest ──► Chosen
            │                              
            └──► Referral
                  │                              
                  └──► MapAvailableServers
                  │                              
                  └──► RoundRobin


---------------------------------------------------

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
