# Task Manager Deployment Guide

## 1. Architecture

The stack consists of:

- **Nginx**: public HTTPS reverse proxy and HTTP-to-HTTPS redirect
- **Backend**: Go/Gin API on port 8080
- **PostgreSQL 17**: application database
- **Overdue worker**: runs inside the backend process and updates overdue tasks every minute

Docker Compose exposes only ports 80 and 443 externally. The backend is not published directly, and PostgreSQL is not exposed to the host network.

## 2. Prerequisites

- Docker Engine
- Docker Compose v2
- Valid domain DNS when deploying publicly
- TLS certificate and private key
- Sufficient disk capacity for PostgreSQL and backups

The host running the stack should allow inbound TCP ports 80 and 443. Do not expose PostgreSQL port 5432 publicly.

## 3. Environment Configuration

Copy the example environment file:

```bash
cp .env.example .env
```

Set strong production values:

```dotenv
POSTGRES_USER=taskmanager
POSTGRES_PASSWORD=<long-random-password>
POSTGRES_DB=taskmanager
JWT_SECRET=<at-least-32-random-bytes-base64-or-hex>
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=168h
TLS_CERT_PATH=/absolute/path/to/fullchain.pem
TLS_KEY_PATH=/absolute/path/to/privkey.pem
```

Generate secret values with:

```bash
openssl rand -base64 48
```

Keep `.env` private and never commit it. `/home/saranv/Downloads/task manager/.gitignore` excludes `.env` and `.env.*` except `.env.example`.

## 4. TLS Certificates

For a production domain, obtain a certificate from a trusted CA and set both absolute paths.

The certificate files must:

- Match the deployed domain name
- Be readable by the Nginx container
- Use a secure private-key permission mode
- Be renewed before expiration

The Nginx image includes a fallback script that generates a self-signed certificate only when the mounted certificate files do not exist. This fallback is suitable for local development, not production identity or trust.

Before deployment, verify:

```bash
openssl x509 -in "$TLS_CERT_PATH" -noout -subject -dates
openssl pkey -in "$TLS_KEY_PATH" -noout -check
```

## 5. Build and Start

From the project directory:

```bash
docker compose build --pull
docker compose up -d
```

Check service status:

```bash
docker compose ps
docker compose logs --tail=100
```

The backend automatically runs GORM migrations at startup. It is safe to keep startup migration enabled only if deployment credentials have appropriate migration privileges.

## 6. Health Check and Smoke Test

Health endpoint:

```bash
curl https://<domain>/health
```

Expected response:

```json
{"data":{"status":"ok"}}
```

Use HTTP over port 80 to confirm redirection:

```bash
curl -I http://<domain>/health
```

Test registration, login, and protected endpoints over HTTPS. Do not pass credentials on an unencrypted connection.

## 7. Database Operations

### Connect

```bash
docker compose exec db psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"
```

The shell may not expand Compose variables inside the container command. If needed, use the literal database credentials or export them locally.

### Backup

Create a compressed SQL backup:

```bash
mkdir -p backups
BACKUP="backups/taskmanager-$(date -u +%Y%m%dT%H%M%SZ).sql.gz"
docker compose exec -T db pg_dump -U taskmanager -d taskmanager --format=plain --no-owner --no-acl | gzip > "$BACKUP"
sha256sum "$BACKUP" > "$BACKUP.sha256"
```

Change `taskmanager` in the commands if using different environment values.

Store backups encrypted outside the application host and restrict access. Test restores periodically.

### Restore

Stop the backend before restoring:

```bash
docker compose stop backend nginx

gunzip -c <backup.sql.gz> | docker compose exec -T db psql -U taskmanager -d taskmanager

docker compose start backend nginx
```

Verify application health and data integrity after restore.

## 8. Updates and Rollback

Pull or build a new application image:

```bash
docker compose build --pull
docker compose up -d --force-recreate backend nginx
```

If the deployment is unhealthy:

```bash
docker compose logs --tail=200 backend nginx db
docker compose ps
```

Rollback to the previously tested image or source revision, then recreate services:

```bash
docker compose up -d --force-recreate backend nginx
```

If a schema change is incompatible, restore the database backup from the pre-deployment snapshot before restarting the old backend.

## 9. Monitoring

Monitor:

- Container health and restart counts
- Nginx HTTP 4xx/5xx rates
- Authentication failures and rate-limit responses
- Database disk usage and connection count
- Certificate expiration
- PostgreSQL backup success and restore tests
- Application and worker log events

Useful commands:

```bash
docker compose ps
docker compose logs -f --tail=100 nginx backend db
docker compose exec db pg_isready -U taskmanager -d taskmanager
```

## 10. Security Deployment Requirements

Before production use:

1. Replace every placeholder secret with a strong unique value.
2. Use a CA-issued certificate with automatic renewal.
3. Configure PostgreSQL TLS. The compose file currently uses `sslmode=disable` for backend connectivity.
4. Configure firewall rules for ports 80 and 443 only.
5. Set restrictive `.env`, certificate, and backup-file permissions.
6. Pin and regularly update base images and Go dependencies.
7. Run dependency and container vulnerability scans in CI.
8. Add centralized, encrypted log collection with alerting.
9. Add database and volume backup automation.
10. Address stale JWT authorization, project membership filtering, and pagination limits identified in the security report.

## 11. Docker Cleanup

Stop while preserving database data:

```bash
docker compose down
```

Remove containers and the database volume only when permanent data loss is accepted:

```bash
docker compose down -v
```

## 12. Troubleshooting

### Nginx reports certificate or key errors

- Confirm `TLS_CERT_PATH` and `TLS_KEY_PATH` are absolute paths.
- Confirm the host files exist and are readable.
- Confirm the key matches the certificate.

### Backend cannot connect to PostgreSQL

- Confirm Compose environment variables are set.
- Inspect database logs: `docker compose logs db`.
- Confirm the database health check passes: `docker compose ps`.

### Container starts but HTTPS fails

- Confirm port 443 is exposed and allowed through host and cloud firewalls.
- Inspect Nginx logs and certificate validity.
- Confirm DNS resolves to the deployment host.

### Database migrations fail

- Inspect backend startup logs.
- Confirm the database user can create and alter tables.
- Restore a known database backup if an interrupted migration caused inconsistent schema state.
