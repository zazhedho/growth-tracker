# Settings module

Public application time zone for the dashboard and date validation.

- Code: `internal/handlers/http/settings`, `internal/router/settings` (`wire.go`, `register.go`).

## Routes

| Method | Path | Auth | Notes |
|---|---|---|---|
| GET | `/api/growth/settings` | public | `200` with the configured time zone. |

This route takes no input, ignores query parameters including `scope`, and has no `list_any` permission
or route-specific error responses.

### Response shape

The JSON response has `log_id`, `code` (200), `status` (true), `message` (`OK`) and a `data` object
such as `{"timezone":"Asia/Jakarta","sessions":true}`. `sessions` is true only when Redis is configured,
because authkit mounts the session routes (`/user/sessions`, `/user/session/:id`, `/user/sessions/revoke-others`)
only with Redis. The dashboard hides the active-devices list when it is false.

## Environment variables

| Variable | Default | Meaning |
|---|---|---|
| `APP_TIMEZONE` | `Asia/Jakarta` | IANA time zone used by the Go process for local dates, including birth and measurement date validation. |
