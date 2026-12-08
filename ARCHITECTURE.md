# Task Manager — Architecture

```mermaid
flowchart LR
    U[Users<br/>Browser or API client]
    N[Nginx<br/>HTTPS and TLS]
    B[Go Backend<br/>Gin HTTP server]

    subgraph API[Backend Layers]
        R[Routes<br/>URL and role routing]
        M[Middleware<br/>JWT, security, audit]
        H[Handlers<br/>HTTP requests and responses]
        S[Services<br/>Business rules]
        P[Repositories<br/>Database operations]
        W[Overdue Worker<br/>Runs every minute]
    end

    D[(PostgreSQL<br/>Users, projects, tasks,<br/>comments and notifications)]

    U -->|HTTP or HTTPS| N
    N -->|Port 8080| B
    B --> R
    R --> M
    M --> H
    H --> S
    S --> P
    P --> D
    W --> P

    subgraph Roles[User Roles]
        A[Admin]
        MAN[Manager]
        E[Employee]
    end

    A -.-> U
    MAN -.-> U
    E -.-> U
```

## Request Flow

1. A user sends a request through Nginx.
2. Nginx forwards the request to the Go backend on port `8080`.
3. Gin routes the request to the correct role handler.
4. Middleware checks authentication, authorization, security, and audit information.
5. The handler validates input and calls the service layer.
6. The service applies business rules and asks repositories for data.
7. Repositories read or update PostgreSQL and return a result.
8. The backend sends a JSON response to the user.

## Main Components

| Component | Responsibility |
|---|---|
| Nginx | Handles external HTTPS traffic and TLS certificates |
| Gin routes | Maps API URLs to handlers and checks roles |
| Middleware | Handles JWT authentication, security headers, rate limiting, and audit logs |
| Handlers | Reads HTTP input and sends HTTP/JSON responses |
| Services | Contains application and permission rules |
| Repositories | Performs database operations using GORM |
| PostgreSQL | Stores application data permanently |
| Overdue worker | Checks for overdue assigned tasks and creates notifications |

## Background Process

```mermaid
flowchart LR
    T[Every minute] --> Q[Find overdue tasks]
    Q --> C{Task has an assignee?}
    C -->|Yes| N[Create overdue notification]
    C -->|No| Skip[Skip task]
    N --> DB[(PostgreSQL)]
    Skip --> DB
```

## Docker Deployment

```mermaid
flowchart TD
    Internet[Internet] --> NG[Nginx Container<br/>Ports 80 and 443]
    NG --> BE[Backend Container<br/>Go API on 8080]
    BE --> PG[(Postgres Container<br/>PostgreSQL 17)]
    PG --- PV[(Docker Volume<br/>Permanent data)]
```
