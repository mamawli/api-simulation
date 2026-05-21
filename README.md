# Mock Simulation

A configurable mock API server for simulating REST and SOAP services.

Mock Simulation lets you define services, API definitions, response templates,
matching rules, conditions, response delays, and request logs in Postgres. Incoming
requests are routed through the mock engine, matched against your configured rules,
and answered with the response template you choose.

## Features

- REST and SOAP request simulation from a single HTTP server
- Admin API for services, API definitions, responses, rules, conditions, delays,
  and request logs
- OpenAPI import for REST API definitions and schemas
- WSDL import for SOAP operation discovery and generated default SOAP responses
- Rule-based response selection with priority ordering
- Conditions for headers, query params, path, JSONPath, XPath, cookies, and client IP
- Operators for equality, inequality, contains, regex, numeric comparison, and exists
- Optional response delay policies for latency simulation
- Request/response logging for matched API calls
- Dockerfile and Docker Compose setup for local Postgres

## Tech Stack

- Go 1.25
- Echo HTTP server
- Uber Fx dependency injection
- PostgreSQL 16
- go-pg database client
- Viper and dotenv configuration

## Project Layout

```text
cmd/app/                         Application entry point
internal/adapter/inbound/rest/    HTTP admin and mock routes
internal/adapter/outbound/postgres/
                                  PostgreSQL persistence adapters
internal/application/service/     Mock engine, management, and request logs
internal/domain/                  Core domain models
internal/infra/                   Config, database, and server setup
deploy/migrations/                PostgreSQL schema migrations
deploy/docker-compose.yml         Local PostgreSQL service
Dockerfile                        Multi-stage production image
```

## Requirements

- Go 1.25 or newer
- Docker and Docker Compose, for local Postgres
- `psql`, or another PostgreSQL client, to apply migrations manually

## Configuration

The app reads `config.yml` and expands values from environment variables. If a
`.env` file exists in the working directory, it is loaded automatically.

Create a local `.env` file:

```env
DB_ADDR=localhost:5432
DB_USERNAME=postgres
DB_PASSWORD=postgres
DB_NAME=mock
SERVER_PORT=8086
```

`SERVER_PORT` defaults to `8080` when it is not set.

## Getting Started

Start Postgres:

```bash
docker compose -f deploy/docker-compose.yml up -d
```

Apply the database migrations:

```bash
psql "postgres://postgres:postgres@localhost:5432/mock?sslmode=disable" \
  -f deploy/migrations/001_init.sql

psql "postgres://postgres:postgres@localhost:5432/mock?sslmode=disable" \
  -f deploy/migrations/002_request_logs.sql
```

Run the service:

```bash
go run ./cmd/app
```

The server will listen on `http://localhost:8086` when using the `.env` example
above.

## Quick Example

Create a REST service:

```bash
curl -X POST http://localhost:8086/admin/services \
  -H "Content-Type: application/json" \
  -d '{
    "id": "svc-users",
    "protocol": "Rest",
    "name": "Users API",
    "basePath": "/api"
  }'
```

Create an API definition:

```bash
curl -X POST http://localhost:8086/admin/apis \
  -H "Content-Type: application/json" \
  -d '{
    "id": "api-get-user",
    "serviceId": "svc-users",
    "name": "Get user",
    "method": "GET",
    "path": "/api/users/42",
    "importSource": "MANUAL"
  }'
```

Create a response:

```bash
curl -X POST http://localhost:8086/admin/responses \
  -H "Content-Type: application/json" \
  -d '{
    "id": "res-user-ok",
    "apiDefinitionId": "api-get-user",
    "name": "User found",
    "statusCode": 200,
    "headers": {
      "x-mock": "true"
    },
    "body": "{\"id\":42,\"name\":\"Ada Lovelace\"}",
    "contentType": "application/json"
  }'
```

Create a matching rule:

```bash
curl -X POST http://localhost:8086/admin/rules \
  -H "Content-Type: application/json" \
  -d '{
    "id": "rule-user-ok",
    "apiDefinitionId": "api-get-user",
    "name": "Default user response",
    "priority": 100,
    "enabled": true,
    "matchType": "ALL",
    "responseId": "res-user-ok"
  }'
```

Call the mocked endpoint:

```bash
curl http://localhost:8086/api/users/42
```

Expected response:

```json
{"id":42,"name":"Ada Lovelace"}
```

## Admin API

All management endpoints live under `/admin`.

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/admin/services` | List services |
| `POST` | `/admin/services` | Create or upsert a service |
| `PUT` | `/admin/services/:id` | Update or upsert a service |
| `GET` | `/admin/apis` | List API definitions, optionally by `serviceId` |
| `POST` | `/admin/apis` | Create or upsert an API definition |
| `PUT` | `/admin/apis/:id` | Update or upsert an API definition |
| `GET` | `/admin/responses` | List responses, optionally by `apiDefinitionId` |
| `POST` | `/admin/responses` | Create or upsert a response template |
| `PUT` | `/admin/responses/:id` | Update or upsert a response template |
| `GET` | `/admin/rules` | List rules, optionally by `apiDefinitionId` |
| `POST` | `/admin/rules` | Create or upsert a rule |
| `PUT` | `/admin/rules/:id` | Update or upsert a rule |
| `GET` | `/admin/conditions` | List conditions, optionally by `ruleId` |
| `POST` | `/admin/conditions` | Create or upsert a condition |
| `PUT` | `/admin/conditions/:id` | Update or upsert a condition |
| `GET` | `/admin/delays` | List delay policies, optionally by `responseId` |
| `POST` | `/admin/delays` | Create or upsert a delay policy |
| `PUT` | `/admin/delays/:id` | Update or upsert a delay policy |
| `GET` | `/admin/request-logs` | List request logs, optionally by `apiDefinitionId` |
| `POST` | `/admin/imports/openapi` | Import REST definitions from OpenAPI JSON |
| `POST` | `/admin/imports/wsdl` | Import SOAP definitions from WSDL XML |

Every non-admin route is handled by the mock engine through `/*`.

## Rule Conditions

Rules are evaluated by ascending `priority`. Disabled rules are skipped. A rule
with no conditions matches by default.

Supported `matchType` values:

- `ALL`: every condition must match
- `ANY`: at least one condition must match

Supported condition sources:

- `HEADER`
- `QUERY`
- `PATH`
- `BODY_JSONPATH`
- `BODY_XPATH`
- `COOKIE`
- `CLIENT_IP`

Supported operators:

- `EQ`
- `NEQ`
- `CONTAINS`
- `REGEX`
- `GT`
- `LT`
- `EXISTS`

Example condition that matches a query parameter:

```bash
curl -X POST http://localhost:8086/admin/conditions \
  -H "Content-Type: application/json" \
  -d '{
    "ruleId": "rule-user-ok",
    "source": "QUERY",
    "operator": "EQ",
    "key": "version",
    "value": "v1"
  }'
```

## Importing OpenAPI

OpenAPI imports accept either JSON or multipart form data.

JSON request:

```bash
curl -X POST http://localhost:8086/admin/imports/openapi \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Petstore",
    "basePath": "/petstore",
    "document": {
      "info": { "title": "Petstore" },
      "paths": {}
    }
  }'
```

Multipart upload:

```bash
curl -X POST http://localhost:8086/admin/imports/openapi \
  -F "name=Petstore" \
  -F "basePath=/petstore" \
  -F "file=@openapi.json"
```

## Importing WSDL

WSDL imports also accept JSON or multipart form data. Imported SOAP operations
receive generated default SOAP responses and default matching rules.

```bash
curl -X POST http://localhost:8086/admin/imports/wsdl \
  -F "name=Billing SOAP" \
  -F "basePath=/billing" \
  -F "file=@service.wsdl"
```

SOAP requests are matched by `SOAPAction` first, then by operation name extracted
from the SOAP body.

## Request Logs

Matched requests are stored in `request_logs` with request headers, query params,
body, response status, response headers, response body, and creation time.

```bash
curl "http://localhost:8086/admin/request-logs?apiDefinitionId=api-get-user"
```

## Docker

Build the application image:

```bash
docker build -t mock-simulation .
```

Run it against the local Compose database:

```bash
docker run --rm \
  --network host \
  -e DB_ADDR=localhost:5432 \
  -e DB_USERNAME=postgres \
  -e DB_PASSWORD=postgres \
  -e DB_NAME=mock \
  -e SERVER_PORT=8086 \
  mock-simulation
```

## Development

Run formatting:

```bash
go fmt ./...
```

Run tests:

```bash
go test ./...
```

At the moment this repository does not include automated tests, so `go test ./...`
mainly verifies package compilation.

## Notes

- IDs are optional for create requests. When omitted, stable IDs are generated
  from request content.
- Create and update endpoints both perform upserts.
- Database migrations are SQL files and are not currently run automatically by
  the application.
