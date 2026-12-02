# Family module

Families, memberships, and invitations for parents who share a child's records.

- Code: `internal/{domain,dto,services,repositories}/family`, `internal/handlers/http/family`,
  `internal/router/family` (`wire.go`, `register.go`).

## Routes

All routes use the caller's own account. Get a Bearer access token from `POST /api/user/login`.

| Method | Path | Auth | Notes |
|---|---|---|---|
| GET | `/api/families` | token, `Auth()` then `LoadPermissions()` | `200` with an array of the caller's families by default. Authorized `scope=all` returns a paginated list. Invalid scope or pagination input returns `400`. |
| GET | `/api/families/:family_id/members` | token, `Auth()` then `LoadPermissions()` | `200` with the family's active members. A non-member without widened access, a missing family or a malformed UUID gets `404`. Invalid scope returns `400`. |
| POST | `/api/families` | token | `201` with the family and the caller's `owner` role. Invalid input returns `400`. |
| POST | `/api/families/:family_id/invitations` | token, family owner | `201` with an invitation. An invalid UUID, missing family or caller who is outside the family or lacks its owner role gets `404`. |
| POST | `/api/family-invitations/accept` | token | `200` with the joined family ID. Invalid input or an unknown, expired or used token returns `400`. An existing member presenting a valid unused token gets `409`. |
| DELETE | `/api/families/:family_id` | token, family owner | `204`. Permanently deletes the family and cascades to its children and their records, memberships, and invitations. |
| DELETE | `/api/families/:family_id/members/:user_id` | token, family owner | `204`. Removes the target member. The owner attempting to remove themself gets `400`. |
| DELETE | `/api/families/:family_id/members/me` | token, family member | `204`. Removes the caller's membership. The owner gets `400` with instructions to delete the family instead. |

All DELETE successes have an empty body. Missing and forbidden rows, malformed UUIDs, and a removal target
who is outside the family return `404` with `data tidak ditemukan`. Gin routes the literal `/members/me`
to the leave handler before the parameterized UUID route. Both routes are covered by integration tests.

Missing or invalid access tokens return `401`. Impersonated accounts are rejected with `403`.
Unexpected failures in authentication, permission loading or storage return `500`.

### Permissions

| Permission | Seeded to | Grants |
|---|---|---|
| `family:list_any` | `admin`, `superadmin` | list all families or read any family's members when the request includes `scope=all` |

Omit `scope` or leave it empty to restrict both GET routes to families the caller belongs to. The server
applies the same restriction when a caller requests `scope=all` without the permission. Other nonempty
values return `400`. Only GET reads `scope`.
Creating an invitation, deleting a family, and removing another member require the family owner role.
The `family:list_any` permission gives read access only.

### List query parameters

Only `GET /api/families` reads pagination parameters, and only when `scope=all` is authorized.

| Parameter | Default | Meaning |
|---|---|---|
| `page` | `1` | Page number. Values below 1 become 1. Invalid integers return `400`. |
| `limit` | `20` | Page size. Empty, zero and negative values other than `-1` use the default. Values above 100 use 100. `-1` uses 100 and resets the page to 1. Invalid integers return `400`. |

Both scopes of `GET /api/families` sort by creation time and then ID, ascending. Search, filters and custom ordering do not affect the
results. The paginated query still validates `filters[...]` values and returns `400` for JSON objects,
arrays containing objects or arrays, or arrays with more than 100 items.

### Request and response shapes

- Create a family with `{"name":"Keluarga Contoh"}`. The input allows at most 80 characters. The trimmed name must be nonempty and contain no NUL characters.
- A family object contains `id` (UUID), `name` and `role` (`owner` or `member`). In the all-families list, `role` is the empty string for a family the caller has not joined.
- A member object contains `user_id` (UUID), `name`, `email` and `role` (`owner` or `member`). The members route returns an unpaginated array, with the owner first and other members sorted by name. Soft-deleted accounts are excluded.
- Create an invitation with no request body. The response data contains `token` and `expires_at` (RFC 3339 timestamp).
- Accept an invitation with `{"token":"..."}`. The input allows at most 64 characters and the trimmed token must be 26–64 bytes. The response data contains `family_id` (UUID), and the caller joins as a `member`.

Successful JSON responses have `log_id`, `code`, `status`, `message` and `data`. Lists put the array in
`data`, including `[]` when empty. The paginated response also has `total_data`, `total_pages`,
`current_page`, `next_page` and `prev_page` (booleans), and `limit` (the applied page size).
Errors put details in `error`, an array of entries with `code` and `message`, in place of `data`.

## Operational notes

Invitation tokens expire after 72 hours. The database stores only a hash, and accepting an invitation
consumes the token in the same transaction that adds the new member.
