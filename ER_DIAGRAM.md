# Task Manager — ER Diagram

This diagram shows the main data stored by the application and how the entities are connected.

```mermaid
erDiagram
    USER ||--o{ PROJECT : "creates"
    USER }o--o{ PROJECT : "is a member of"
    PROJECT ||--o{ PROJECT_MEMBER : "has"
    USER ||--o{ PROJECT_MEMBER : "has membership"

    PROJECT ||--o{ TASK : "contains"
    USER o|--o{ TASK : "is assigned to"
    USER ||--o{ TASK : "creates"

    TASK ||--o{ TASK_COMMENT : "has"
    USER ||--o{ TASK_COMMENT : "writes"

    USER ||--o{ NOTIFICATION : "receives"
    TASK ||--o{ NOTIFICATION : "generates"

    USER ||--o{ AUDIT_LOG : "performs"

    USER {
        bigint id PK "Unique user ID"
        varchar name "User name"
        varchar email UK "Unique login email"
        varchar role "admin / manager / employee"
        boolean active "Account status"
    }

    PROJECT {
        bigint id PK "Unique project ID"
        varchar name "Project name"
        text description "Project details"
        varchar status "active / completed / archived"
        bigint created_by_id FK "Project creator"
    }

    PROJECT_MEMBER {
        bigint project_id PK,FK
        bigint user_id PK,FK
        varchar role "manager / employee"
    }

    TASK {
        bigint id PK "Unique task ID"
        varchar title "Task name"
        text description "Task details"
        varchar priority "low / medium / high"
        varchar status "todo / in_progress / review / completed"
        timestamptz due_date "Deadline"
        bigint project_id FK
        bigint assigned_to_id FK "Optional assignee"
        bigint created_by_id FK "Task creator"
    }

    TASK_COMMENT {
        bigint id PK
        text body "Comment text"
        bigint task_id FK
        bigint user_id FK
    }

    NOTIFICATION {
        bigint id PK
        varchar type "Notification type"
        text message "Notification text"
        boolean read "Read status"
        bigint user_id FK
        bigint task_id FK
    }

    AUDIT_LOG {
        bigint id PK
        varchar action "Action performed"
        varchar entity_type "Affected entity"
        bigint entity_id "Affected record ID"
        bigint actor_id FK "User who acted"
    }
```

## How to Read the Diagram

| Symbol | Meaning |
|---|---|
| `PK` | Primary key — uniquely identifies the record |
| `FK` | Foreign key — references a record in another table |
| `UK` | Unique key — the value must be unique |
| `||--o{` | One record relates to zero or many records |
| `}o--o{` | Many-to-many relationship |
| `o|--o{` | Zero or one record relates to many records |

## Main Relationships

1. **User → Project**: A user can create or join many projects.
2. **Project → Project Member**: The project member table connects users to projects and stores their project role.
3. **Project → Task**: Each task belongs to one project, and a project can contain many tasks.
4. **User → Task**: A task has a creator and may optionally have one assignee.
5. **Task → Comment**: A task can have many comments written by users.
6. **Task/User → Notification**: A task can generate notifications for users.
7. **User → Audit Log**: Every recorded action can be linked to the user who performed it.
