# Architecture
```mermaid
flowchart LR
 Browser --> Nginx --> GoAPI --> PostgreSQL[(PostgreSQL persistent volume)]
 Prometheus -. scrape .-> GoAPI
 Grafana --> Prometheus
```
```mermaid
sequenceDiagram
 participant UI
 participant API
 participant DB
 UI->>API: POST movement with key and ID
 API->>DB: BEGIN; insert movement if absent
 alt new movement
 API->>DB: conditional atomic stock update
 else replay
 API->>DB: compare existing payload
 end
 API->>DB: COMMIT or ROLLBACK
 API-->>UI: result
```
```mermaid
erDiagram
 PRODUCTS ||--o{ MOVEMENTS : records
 PRODUCTS { 
 string sku PK
 string name
 int stock
 int reorder
 }
 MOVEMENTS {
 string id PK
 string sku FK
 int delta
 string reason
 timestamp created_at
 }
```
The single service uses transactional SQL, not a distributed microservice topology. PostgreSQL row locking during UPDATE prevents lost updates and negative stock. The app role cannot delete ledger entries. A compromised app role can still directly update stock; stronger enforcement via stored procedures is an extension.
