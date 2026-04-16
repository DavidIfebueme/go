## Run locally

```bash
go run ./cmd/server
```

Server runs on `:8080` by default. Override with `PORT`.

## Endpoint

```bash
curl "http://localhost:8080/api/classify?name=john"
```

Success format:

```json
{
  "status": "success",
  "data": {
    "name": "john",
    "gender": "male",
    "probability": 0.99,
    "sample_size": 1234,
    "is_confident": true,
    "processed_at": "2026-04-01T12:00:00Z"
  }
}
```

Error format:

```json
{ "status": "error", "message": "<error message>" }
```


## Tests

```bash
go test ./...
```
