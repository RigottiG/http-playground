# HTTP Playground

A web application to create and execute HTTP requests with a Go backend acting as a proxy to avoid CORS issues.

## Features

- **Request Editor**: Support for GET/POST/PUT/PATCH/DELETE methods with custom headers and body
- **Response Viewer**: Formatted display with status code, duration, headers (collapsible), and body (JSON pretty-print)
- **History**: Last 20 requests saved in localStorage
- **Binary Detection**: Automatic detection and base64 encoding of binary responses
- **Example API**: CRUD API for testing (people management with fake data)

## Tech Stack

- **Backend**: Go (net/http puro, sem frameworks)
- **Frontend**: SvelteKit + PicoCSS
- **Dev Environment**: Docker + docker-compose
- **Example API**: Go + SQLite + gofakeit

## Prerequisites

- Docker and docker-compose
- Go 1.21+ (for local development)
- Node.js 20+ (for local development)

## Quick Start (Docker)

```bash
# Start all services
docker-compose up --build

# Access the application
# Frontend:    http://localhost:5173
# Backend:     http://localhost:8080
# Example API: http://localhost:3000
```

## Using the Example API

The example API is a simple CRUD for managing people, pre-populated with 50 fake records.

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/people` | List all people |
| GET | `/api/people/{id}` | Get person by ID |
| POST | `/api/people` | Create new person |
| PUT | `/api/people/{id}` | Update person |
| DELETE | `/api/people/{id}` | Delete person |

### Example Requests

> **Note**: When running via Docker, use `http://example-api:3000` instead of `http://localhost:3000`.

**List all people:**
```
GET http://example-api:3000/api/people
```

**Get person by ID:**
```
GET http://example-api:3000/api/people/1
```

**Create new person:**
```
POST http://example-api:3000/api/people
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "+1-555-123-4567",
  "age": 30,
  "city": "New York"
}
```

**Update person:**
```
PUT http://example-api:3000/api/people/1
Content-Type: application/json

{
  "name": "John Updated",
  "email": "john.updated@example.com",
  "phone": "+1-555-999-9999",
  "age": 31,
  "city": "Los Angeles"
}
```

**Delete person:**
```
DELETE http://example-api:3000/api/people/1
```

### Testing in HTTP Playground

1. Open http://localhost:5173
2. Enter URL: `http://example-api:3000/api/people` (**use `example-api` not `localhost` when running via Docker**)
3. Select method (GET, POST, PUT, DELETE)
4. For POST/PUT, add JSON body in the Body section
5. Click "Send Request"

> **Important**: When using Docker, the backend proxy runs inside a container. Use `http://example-api:3000` instead of `http://localhost:3000` because containers communicate via Docker network names.

## Local Development

### Backend

```bash
cd backend

# Initialize module (if needed)
go mod init http-playground

# Run the server
go run ./cmd/server

# Server will be available at http://localhost:8080
```

### Frontend

```bash
cd frontend

# Install dependencies
npm install

# Run development server
npm run dev

# Frontend will be available at http://localhost:5173
```

### Example API (Local)

```bash
cd examples/api

# Download dependencies
go mod tidy

# Run the server
go run .

# API will be available at http://localhost:3000
```

## API Contract

### Health Check

```
GET /health
Response: {"ok": true}
```

### Execute Request

```
POST /api/request
Content-Type: application/json

Request Body:
{
  "method": "GET",
  "url": "https://api.example.com/endpoint",
  "headers": {
    "Content-Type": "application/json",
    "Authorization": "Bearer token"
  },
  "body": "{\"key\": \"value\"}"
}

Response:
{
  "ok": true,
  "status": 200,
  "statusText": "200 OK",
  "durationMs": 150,
  "responseHeaders": {
    "Content-Type": ["application/json"]
  },
  "contentType": "application/json",
  "bodyText": "{\"result\": \"success\"}",
  "isBinary": false,
  "isJson": true
}

Error Response:
{
  "ok": false,
  "error": "Invalid URL: parse error",
  "status": 0,
  "statusText": "",
  "durationMs": 0,
  "responseHeaders": {},
  "contentType": "",
  "isBinary": false,
  "isJson": false
}
```

## Project Structure

```
.
├── backend/
│   ├── go.mod
│   ├── cmd/server/main.go
│   └── internal/
│       ├── api/
│       │   ├── handler.go
│       │   └── models.go
│       └── proxy/
│           └── proxy.go
├── frontend/
│   ├── package.json
│   ├── svelte.config.js
│   ├── vite.config.ts
│   └── src/
│       ├── app.html
│       ├── routes/
│       │   └── +page.svelte
│       └── lib/
│           ├── components/
│           │   ├── RequestEditor.svelte
│           │   ├── ResponseViewer.svelte
│           │   └── HistoryPanel.svelte
│           └── state/
│               └── httpPlaygroundStore.ts
├── examples/
│   └── api/
│       ├── go.mod
│       └── main.go
├── docker/
│   ├── backend.Dockerfile
│   ├── frontend.Dockerfile
│   └── examples-api.Dockerfile
├── docker-compose.yml
└── README.md
```

## Configuration

### Backend Constraints

- **URL Validation**: Only http:// and https:// schemes allowed
- **Timeout**: 15 seconds
- **Max Response Size**: 1MB
- **Max Redirects**: 3 (returns last response after 3 redirects)

### Frontend Proxy

The Vite dev server proxies `/api/*` requests to the backend:

- In Docker: `http://backend:8080`
- Locally: `http://localhost:8080`

## Production Build (Optional)

### Backend

```bash
cd backend
go build -o server ./cmd/server
./server
```

### Frontend

```bash
cd frontend
npm run build
npm run preview  # or serve with any static file server
```

### Example API

```bash
cd examples/api
go build -o api .
./api
```

## License

MIT
