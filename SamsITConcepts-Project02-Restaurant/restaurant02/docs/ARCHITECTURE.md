# Architecture
```mermaid
flowchart LR
 W[Waiter React UI] --> N[Nginx localhost 8080]
 K[Kitchen React UI] --> N
 N --> A[ASP.NET Core API]
 A --> S[(SQL Server Restaurant DB)]
 P[Prometheus] -->|scrape| A
 G[Grafana] --> P
 I[One-shot schema init] --> S
```
```mermaid
sequenceDiagram
 participant W as Waiter
 participant A as API
 participant D as SQL Server
 participant K as Kitchen
 W->>A: POST order UUID + items
 A->>D: CreateOrder transaction
 D-->>A: Commit or replay
 A-->>W: Order ID
 K->>A: Poll orders
 K->>A: PATCH New to Preparing
 K->>A: PATCH Preparing to Ready
 W->>A: PATCH Ready to Served
```
Orders and OrderItems have one-to-many relationship; Menu prices copied into items at creation. UUID is idempotency key, same payload required; status update compares expected state atomically. Lab keys enforce waiter/kitchen mutation separation, not individual identity. SQL init uses sa; runtime uses restricted login. No Kubernetes or Terraform in local baseline. Extensions: OIDC, TLS, OpenTelemetry OTLP collector and Jaeger, SignalR, SQL HA, Kubernetes and Helm in later labs. Current trace IDs are request correlation only.
