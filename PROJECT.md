# InternetStatus

> Ultra-fast Internet Reachability Service for Flutter and other clients.

---

# Vision

InternetStatus is a globally distributed service that allows applications to determine whether the public Internet is reachable.

The service is designed to be:

- Extremely fast
- Highly available
- Stateless
- Horizontally scalable
- Multi-region
- Zero authentication
- Zero database dependency for ping requests

The Flutter package should only communicate with one endpoint.

```
https://api.internetstatus.dev
```

Everything behind this endpoint is transparent to the client.

---

# Goals

- HTTP connectivity check
- WebSocket connectivity check
- Global load balancing
- Automatic failover
- Health monitoring
- Prometheus metrics
- Grafana dashboard
- Docker deployment
- Kubernetes ready
- Simple API

---

# Public API

## HTTP

GET /v1/ping

Response

HTTP 204 No Content

---

## WebSocket

Endpoint

/ws

Protocol

Client

PING

Server

PONG

If connection closes

Disconnected

---

# Architecture

                        api.internetstatus.dev
                                 │
                          Cloudflare DNS
                                 │
                    Global Load Balancer (Future)
                                 │
             ┌───────────────────┼────────────────────┐
             │                   │                    │
         India Region      Singapore Region      Europe Region
             │                   │                    │
      ┌──────┴──────┐     ┌──────┴──────┐      ┌──────┴──────┐
      │             │     │             │      │             │
   Go API       Go API  Go API      Go API  Go API      Go API

All servers are identical.

No sticky sessions.

Stateless.

---

# Internal Components

Server

- HTTP Server
- WebSocket Server
- Health Module
- Metrics Module
- Logger
- Configuration
- Graceful Shutdown

---

# Folder Structure

internetstatus/

    cmd/
        server/
            main.go

    internal/

        api/
            ping.go

        websocket/
            handler.go

        health/
            health.go

        metrics/
            metrics.go

        config/
            config.go

        logger/
            logger.go

        middleware/
            recovery.go
            logging.go
            ratelimit.go

    docs/

    Dockerfile

    docker-compose.yml

    go.mod

    README.md

---

# Endpoints

GET /

Returns

200 OK

InternetStatus API

---------------------------------

GET /v1/ping

Returns

204

---------------------------------

GET /health/live

Returns

200

---------------------------------

GET /health/ready

Returns

200

---------------------------------

GET /metrics

Prometheus Metrics

---------------------------------

GET /version

Returns

Current Version

---------------------------------

WS /ws

PING

↓

PONG

---

# Health Checks

Health should verify

- Server running
- Goroutines healthy
- Memory usage
- CPU usage
- WebSocket manager
- HTTP server
- Configuration

---

# Metrics

Requests/sec

Requests/min

Requests/hour

Requests/day

Average Latency

95th percentile

99th percentile

Open WebSockets

Total Connections

Memory Usage

CPU Usage

GC Time

Errors

Timeouts

Panic Count

---

# Logging

JSON Logs

Example

Timestamp

Method

Path

Latency

Status

Region

IP

User Agent

---

# Configuration

PORT

REGION

LOG_LEVEL

READ_TIMEOUT

WRITE_TIMEOUT

PING_INTERVAL

MAX_CONNECTIONS

ENABLE_METRICS

ENABLE_WS

---

# Security

Rate Limiting

Timeouts

Graceful Shutdown

Request Size Limit

Connection Limit

Recovery Middleware

Security Headers

---

# Deployment

Docker

↓

Docker Compose

↓

Kubernetes

↓

Multi Region

---

# Scaling Strategy

Stage 1

One Go Server

↓

Stage 2

Three Go Servers

↓

Stage 3

Regional Load Balancer

↓

Stage 4

Global Load Balancer

↓

Stage 5

Autoscaling

---

# Future Features

Latency API

Packet Loss

Regional Status

Developer Dashboard

Flutter SDK

Android SDK

React SDK

Node SDK

CLI

Enterprise SLA

Status Page

Analytics

Webhook Alerts

---

# Tech Stack

Language

Go

HTTP

net/http

WebSocket

gorilla/websocket
(or another maintained WebSocket library)

Metrics

Prometheus

Dashboard

Grafana

Reverse Proxy

Caddy or Nginx

Container

Docker

Orchestration

Kubernetes

DNS

Cloudflare

CI/CD

GitHub Actions

---

# Design Principles

Simple

Stateless

No database for ping

Low latency

Easy deployment

Easy scaling

Cloud native

Observable

Reliable

Production ready