# Child module

Child profiles within a family. A family can have multiple children.

- Code: `internal/{domain,dto,services,repositories}/child`, `internal/handlers/http/child`,
  `internal/router/child` (`wire.go`, `register.go`).

## Routes

Use the caller's own Bearer access token from `POST /api/user/login`. The `:family_id` path parameter is a UUID.

| Method | Path | Auth | Notes |
|---|---|---|---|
| GET | `/api/families/:family_id/children` | token, `Auth()` then `LoadPermissions()` | `200` with an array of profiles for this family, sorted by name and then ID. Invalid scope returns `400`. |
| POST | `/api/families/:family_id/children` | token, family member | `201` with the new profile. Invalid input returns `400`. |

Both routes return `404` for an invalid family UUID, a missing family or a family outside the caller's
access. Missing or invalid access tokens return `401`, impersonated accounts return `403`, and
unexpected authentication, permission loading or storage failures return `500`.

### Permissions

| Permission | Seeded to | Grants |
|---|---|---|
| `child:list_any` | `admin`, `superadmin` | list profiles in the requested family with `?scope=all`, regardless of membership |

Omit `scope` or leave it empty to require membership. The server ignores `scope=all` without the permission.
Other nonempty values return `400`. Only GET reads `scope`. The list is always an unpaginated array.
Adding a profile requires family membership.

### Request and response shapes

Send JSON such as `{"name":"Rara","birth_date":"2024-08-01","sex":"F"}`. All three fields are required.
The name input allows at most 80 characters. The trimmed name must be nonempty and contain no NUL characters. Send `birth_date` as
`YYYY-MM-DD` with a year of at least 1 and a date no later than today in the app time zone. `sex` is `F` or `M`.

A profile has `id` and `family_id` (UUIDs), `name`, `birth_date` (RFC 3339 timestamp) and `sex`.
Successful JSON responses have `log_id`, `code`, `status`, `message` and `data`. GET puts an array of
profiles in `data`, with `[]` for an empty family. POST puts one profile in `data`. Error responses use
an `error` array with `code` and `message` entries in place of `data`.
