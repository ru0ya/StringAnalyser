# StringAnalyser API

A RESTful API that analyzes strings and stores their computed properties. Supports structured filtering and natural-language filtering via regex.

- Language: Go (1.22+)
- Storage: In-memory (thread-safe `sync.RWMutex` + `map`)
- Port: 8080

## Features
- Compute and persist string properties:
  - length (int)
  - is_palindrome (bool, case-insensitive)
  - unique_characters (int)
  - word_count (int)
  - sha256_hash (string)
  - character_frequency_map (map[string]int)
- CRUD-like endpoints (Create, Read, List/Filter, Delete)
- Natural-language filtering using regex
- Pretty-printed JSON responses

## Getting Started

### Prerequisites
- Go 1.22 or newer installed

### Install & Build
```bash
# From repo root
go build
```

### Run
```bash
./stringAnalyser
# Server starts on http://localhost:8080
```

### Environment Variables
- None required. Default port is hardcoded to `:8080` for simplicity.

## Data Model

```json
{
  "id": "<sha256 hash>",
  "value": "<original string>",
  "properties": {
    "length": 17,
    "is_palindrome": false,
    "unique_characters": 12,
    "word_count": 3,
    "sha256_hash": "<sha256>",
    "character_frequency_map": {
      "a": 2,
      "b": 1
    }
  },
  "created_at": "2025-08-27T10:00:00Z"
}
```

## API

Base URL: `http://localhost:8080`

### 1) Create/Analyze String
POST `/strings`

Request
```http
Content-Type: application/json
```
```json
{ "value": "string to analyze" }
```

Responses
- 201 Created: analyzed object (see Data Model)
- 409 Conflict: string already exists
- 400 Bad Request: invalid JSON or missing `value`
- 422 Unprocessable Entity: invalid data type for `value` (non-string)

cURL
```bash
curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"value":"A man a plan a canal Panama"}' | jq .
```

### 2) Get Specific String
GET `/strings/{string_value}`

Responses
- 200 OK: analyzed object
- 404 Not Found: does not exist

cURL
```bash
curl http://localhost:8080/strings/racecar | jq .
```

### 3) Get All Strings with Filtering
GET `/strings`

Query parameters
- `is_palindrome` (bool): `true` | `false`
- `min_length` (int)
- `max_length` (int)
- `word_count` (int)
- `contains_character` (string, single character)

Success (200 OK)
```json
{
  "data": [ { /* analyzed string */ } ],
  "count": 15,
  "filters_applied": {
    "is_palindrome": true,
    "min_length": 5,
    "max_length": 20,
    "word_count": 2,
    "contains_character": "a"
  }
}
```

Errors
- 400 Bad Request: invalid query parameter types/values

cURL
```bash
curl "http://localhost:8080/strings?is_palindrome=true&min_length=5&max_length=20&word_count=2&contains_character=a" | jq .
```

### 4) Natural Language Filtering
GET `/strings/filter-by-natural-language?query=<query>`

Examples supported (regex-based):
- "all single word palindromic strings" → `word_count=1`, `is_palindrome=true`
- "strings longer than 10 characters" → `min_length=11`
- "palindromic strings that contain the first vowel" → `is_palindrome=true`, `contains_character=a`
- "strings containing the letter z" → `contains_character=z`

Success (200 OK)
```json
{
  "data": [ /* array of matching strings */ ],
  "count": 3,
  "interpreted_query": {
    "original": "all single word palindromic strings",
    "parsed_filters": {
      "word_count": 1,
      "is_palindrome": true
    }
  }
}
```

Errors
- 400 Bad Request: missing `query` or unable to parse
- 422 Unprocessable Entity: query parsed but conflicting filters (reserved for future use)

cURL
```bash
curl "http://localhost:8080/strings/filter-by-natural-language?query=all%20single%20word%20palindromic%20strings" | jq .
```

### 5) Delete String
DELETE `/strings/{string_value}`

Responses
- 204 No Content
- 404 Not Found: does not exist

cURL
```bash
curl -X DELETE http://localhost:8080/strings/racecar -i
```

## Pretty JSON Responses
All responses are pretty-printed with 2-space indentation using `json.MarshalIndent` via the helper `writeJSON()`.

## Implementation Notes
- Entry point and HTTP routing are in `main.go` (`main()` function).
- Storage is in-memory only; data is lost on restart.
- Palindrome check is case-insensitive but whitespace/punctuation are considered ("A man a plan ..." => false). Adjust logic if you need alphanumeric-only comparisons.
- Natural-language parsing is purely regex-based and easily extensible in `parseNaturalLanguageQuery()`.

## Development

### Run locally
```bash
go run main.go
```

### Build binary
```bash
go build
./stringAnalyser
```

### Tests
No formal tests yet. You can validate endpoints using curl examples above or import into Postman.

## Deployment
Any platform that can run a Go binary is supported (Heroku, Railway, Fly.io, AWS, etc.). A Dockerfile is not provided; to containerize:

```dockerfile
# Example minimal Dockerfile
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o /stringanalyser

FROM alpine:3.19
COPY --from=build /stringanalyser /stringanalyser
EXPOSE 8080
CMD ["/stringanalyser"]
```

## Repository Contents
- `main.go` – API implementation
- `README.md` – this file
- `REVIEW.md` – initial code review & gap analysis
- `IMPROVEMENTS.md` – list of significant fixes
- `NLP_IMPLEMENTATION.md` – regex-based NLP details
- `QUICK_START.md` – quick testing guide

## Roadmap / Nice-to-haves
- Persistence layer (PostgreSQL / SQLite) with migrations
- OpenAPI/Swagger spec and generated docs
- Comprehensive unit/integration tests
- CORS/middleware and structured logging
- Graceful shutdown and configuration via env vars
