# Museum Curation Hub

Museum Curation Hub is a Go HTTP service for curators to register digitized artifacts, attach descriptive notes, route items through peer review, and schedule preservation checks.

## Run

```bash
go run ./cmd/curationhub
```

The server listens on `:18082` by default. Set `CURATION_ADDR` to use another address.

## Main APIs

- `GET /healthz` reports service health.
- `POST /api/artifacts` registers an artifact.
- `POST /api/artifacts/{id}/notes` adds a curator note.
- `POST /api/artifacts/{id}/submit-review` submits a ready artifact to review.
- `POST /api/reviews/{id}/decision` records an approve or revise decision.
- `POST /api/artifacts/{id}/preservation-checks` schedules a preservation check.
- `GET /api/artifacts/{id}` reads the assembled curation view.

## Test

```bash
go test ./...
```

## Layout

- `cmd/curationhub`: service entrypoint.
- `internal/archive`: domain types, validation, in-memory state, review and preservation workflows.
- `internal/api`: HTTP routing and JSON handlers.
