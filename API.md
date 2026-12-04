# Task Manager API Documentation

**Base URL:** `https://<domain>/api/v1`  
**Local health URL:** `http://localhost:8080/health`

## Authentication

Protected routes require:

```http
Authorization: Bearer <access_token>
```

Access tokens expire after 15 minutes by default. Refresh tokens expire after seven days by default.

## Response Format

Success:

```json
{"data": ...}
```

Paginated success:

```json
{
  "data": [],
  "pagination": {"page": 1, "page_size": 20, "total": 0}
}
```

Error:

```json
{"error":{"message":"error description"}}
```

## Status Codes

- `200` Success
- `201` Created
- `204` No content
- `400` Invalid request
- `401` Authentication required or invalid token
- `403` Insufficient role or permissions
- `404` Resource not found
- `409` Duplicate or conflicting resource
- `429` Too many requests
- `500` Internal server error

## System

### Health

`GET /health`

No authentication. Returns `{"data":{"status":"ok"}}`.

## Authentication

### Register

`POST /api/v1/auth/register`

Employee self-registration only.

```json
{
  "name": "Alice Employee",
  "email": "alice@example.com",
  "password": "a-secure-password",
  "role": "employee"
}
```

Response `201`: user object without password or refresh-token fields.

### Login

`POST /api/v1/auth/login`

```json
{
  "email": "alice@example.com",
  "password": "a-secure-password"
}
```

Response `200`:

```json
{
  "data": {
    "access_token": "<access-token>",
    "refresh_token": "<refresh-token>",
    "access_expires_at": "2026-12-04T12:00:00Z",
    "refresh_expires_at": "2026-12-11T12:00:00Z"
  }
}
```

### Refresh Token

`POST /api/v1/auth/refresh`

```json
{"refresh_token":"<refresh-token>"}
```

Returns a new token pair.

### Current Profile

`GET /api/v1/auth/me`

Requires authentication.

### List Roles

`GET /api/v1/roles`

Requires authentication. Returns admin, manager, and employee definitions.

## Shared Routes

### List Projects

`GET /api/v1/projects`

Roles: admin, manager, employee.

### Get Project

`GET /api/v1/projects/:id`

Roles: admin, manager, employee.

### List Tasks

`GET /api/v1/tasks`

Roles: admin, manager, employee.

Employees receive only assigned tasks.

Query parameters:

| Parameter | Description | Example |
|---|---|---|
| `status` | `todo`, `in_progress`, `review`, `completed` | `status=in_progress` |
| `priority` | `low`, `medium`, `high` | `priority=high` |
| `search` | Case-insensitive title search | `search=login` |
| `sort` | `due_date`, `-due_date`, `-created_at` | `sort=-due_date` |
| `page` | Positive page number, default `1` | `page=1` |
| `page_size` | Positive page size, default `20` | `page_size=20` |

### Get Task

`GET /api/v1/tasks/:id`

Roles: admin, manager, employee.

### Update Task

`PUT /api/v1/tasks/:id`

Manager role. Fields:

```json
{
  "title": "Fix login timeout",
  "description": "Updated description",
  "assigned_to_id": 4,
  "priority": "high",
  "status": "in_progress",
  "due_date": "2026-12-10T18:00:00Z"
}
```

Valid task priorities: `low`, `medium`, `high`.  
Valid task statuses: `todo`, `in_progress`, `review`, `completed`.

### List Task Comments

`GET /api/v1/tasks/:id/comments`

Roles: admin, manager, employee.

## Admin Routes

All routes require the `admin` role.

### Create User

`POST /api/v1/users`

```json
{
  "name": "Bob Manager",
  "email": "bob@example.com",
  "password": "a-secure-password",
  "role": "manager"
}
```

Valid roles: `admin`, `manager`, `employee`.

### List Users

`GET /api/v1/users`

### Get User

`GET /api/v1/users/:id`

### Update User

`PUT /api/v1/users/:id`

```json
{
  "name": "Bob Updated",
  "email": "bob.updated@example.com",
  "role": "admin",
  "active": false
}
```

All fields are optional.

### Disable User

`DELETE /api/v1/users/:id`

Returns `204`. Disables rather than deletes the account.

### List Users by Role

`GET /api/v1/roles/:role/users`

Valid role path values: `admin`, `manager`, `employee`.

### List Audit Logs

`GET /api/v1/audit-logs?limit=50`

Default limit is 50. Maximum limit is 500.

## Manager Routes

All routes require the `manager` role and project-manager membership where specified.

### Create Project

`POST /api/v1/projects`

```json
{
  "name": "Website Refresh",
  "description": "Modernize the public website",
  "start_date": "2026-12-04T00:00:00Z",
  "end_date": "2027-01-31T00:00:00Z",
  "status": "active"
}
```

The authenticated user becomes the project manager.

Valid statuses: `active`, `completed`, `archived`.

### Update Project

`PUT /api/v1/projects/:id`

```json
{
  "name": "Website Refresh Phase 2",
  "description": "Updated scope",
  "start_date": "2026-12-04T00:00:00Z",
  "end_date": "2027-02-15T00:00:00Z",
  "status": "active"
}
```

### Delete Project

`DELETE /api/v1/projects/:id`

Returns `204`.

### Create Task

`POST /api/v1/projects/:id/tasks`

```json
{
  "title": "Fix login timeout",
  "description": "Investigate the timeout",
  "assigned_to_id": 4,
  "priority": "high",
  "status": "todo",
  "due_date": "2026-12-10T18:00:00Z"
}
```

Returns `201`.

### Delete Task

`DELETE /api/v1/tasks/:id`

Returns `204`.

### Assign One Task

`POST /api/v1/tasks/:id/assign`

```json
{"assignee_id":4}
```

The assignee must be a member of the task's project.

### Assign Tasks in Bulk

`POST /api/v1/tasks/assign/bulk`

```json
{
  "task_ids": [10, 11, 12],
  "assignee_id": 4
}
```

Returns `207`, with success and error information for each task.

### Add Project Member

`POST /api/v1/projects/:id/members`

```json
{"user_id":4,"role":"employee"}
```

Valid member roles: `manager`, `employee`.

### Remove Project Member

`DELETE /api/v1/projects/:id/members/:user_id`

Returns `204`.

## Employee Routes

All routes require the `employee` role.

### Update Assigned Task Status

`PATCH /api/v1/tasks/:id`

```json
{"status":"completed"}
```

Allowed statuses: `todo`, `in_progress`, `review`, `completed`.

The task must be assigned to the employee and the employee must belong to the project.

### Add Comment

`POST /api/v1/tasks/:id/comments`

```json
{"body":"The implementation is complete and ready for review."}
```

Returns `201`.

## Rate Limiting

Registration, login, and refresh endpoints permit 10 requests per minute with a burst allowance of five through Nginx.

Returns `429`:

```json
{"error":{"message":"too many requests"}}
```
