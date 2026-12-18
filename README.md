# Social Sandbox Backend Test

This React app calls a Go service when the page loads. It displays the request
URL, HTTP status, service name and message, or the error returned by the browser.

## Requirements

- Go 1.22 or newer
- Node.js and npm for the frontend

The backend uses only the Go standard library.

## Run

Start the backend from the repository root.

```bash
go run ./backend
```

The `npm run start:backend` command runs the same service on port 8081.
To build a standalone binary, run `go build -o bin/server ./backend`.

In a second terminal, install the frontend dependencies and start Vite.

```bash
npm ci
npm run start:frontend
```

Open [http://localhost:5173](http://localhost:5173). The frontend reads
`VITE_API_URL` at development server startup or build time. Both environment
files default to `http://localhost:8081`.

## API

```bash
curl -fsS http://localhost:8081/api/health
curl -fsS http://localhost:8081/api/message
```

The health endpoint returns the service name and `"status":"ok"`. The message
endpoint returns the service name and the greeting shown in the browser.

Browse the API in [Swagger UI](http://localhost:8081/docs) or
[ReDoc](http://localhost:8081/redoc). Both pages use the
[OpenAPI schema](http://localhost:8081/openapi.json) embedded in the Go binary.
Update `backend/docs/openapi.json` when the API changes.

## Checks

Run the backend tests from the repository root.

```bash
go test ./...
```

Run the frontend tests and production build.

```bash
npm test
npm run build
```
