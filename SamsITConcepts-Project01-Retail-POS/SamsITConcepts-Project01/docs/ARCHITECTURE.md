# Architecture
```mermaid
flowchart LR
 B[Browser React TypeScript] --> N[Nginx localhost 8080]
 N --> A[Go REST API]
 A --> C[(CouchDB receipts)]
 A --> R[(Redis catalog cache)]
 P[Prometheus] --> A
 G[Grafana] --> P
```
```mermaid
sequenceDiagram
 participant B as Browser
 participant A as Go API
 participant C as CouchDB
 B->>A: Checkout + idempotency key
 A->>A: Validate and calculate integer totals
 A->>C: PUT receipt-key
 alt New receipt
 C-->>A: 201 created
 else Existing key
 C-->>A: 409 conflict
 A->>C: GET receipt-key and compare request
 end
 A-->>B: Confirmed receipt or error
```
One Go service rather than a fleet of microservices. Cache uses immutable seeded products and a short TTL. Persistent idempotency uses CouchDB document IDs, not Redis locks. This is a simplified edge workload; cloud sync, fleet management, real device integration and multi-store conflict resolution are later projects.
