# Go REST API

A small REST API written in Go using only the standard library (`net/http` and `encoding/json`). I built it to learn how HTTP servers work in Go: routing, checking the HTTP method, decoding JSON requests and writing JSON responses.

## Tech stack

- Go 1.25
- Standard library only, with no frameworks

## Endpoints

### `GET /hello`

Returns a JSON greeting.

```bash
curl http://localhost:8080/hello
```

```json
{
  "message": "Hello from go rest api",
  "status": "success"
}
```

Any method other than `GET` returns `405 Method Not Allowed`.

## Project structure

```
.
├── main.go            # Starts the server on :8080 and registers routes
├── handlers/
│   └── hello.go       # HTTP handlers
└── models/
    └── response.go    # Request and response types (JSON shapes)
```

- **handlers**: one function per endpoint. Each checks the HTTP method, does the work and writes the response.
- **models**: plain structs with `json` tags, so Go knows how to convert them to and from JSON.

## Running locally

You'll need Go 1.25 or newer.

```bash
git clone https://github.com/aL3xyy/go-rest-api.git
cd go-rest-api
go run .
```

The server starts at `http://localhost:8080`.

## Work in progress

- `POST /hello`: accepts `{"name": "..."}` and returns a personalised greeting. The handler is started but not yet registered or finished.
