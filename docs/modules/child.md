# Child module

Child profiles within a family. A family can have multiple children.

- Code: `internal/{domain,dto,services,repositories}/child`, `internal/handlers/http/child`,
  `internal/router/child` (`wire.go`, `register.go`).

## Routes

Use the caller's own Bearer access token from `POST /api/user/login`. The `:family_id` and `:child_id` path parameters are UUIDs.

| Method | Path | Auth | Notes |
|---|---|---|---|
| GET | `/api/families/:family_id/children` | token, `Auth()` then `LoadPermissions()` | `200` with an array of profiles for this family, sorted by name and then ID. Invalid scope returns `400`. |
| POST | `/api/families/:family_id/children` | token, family member | `201` with the new profile. Invalid input returns `400`. |
| PUT | `/api/children/:child_id` | token, family member | `200` with the updated profile. Invalid input or a birth date after any existing record date returns `400`. |
| DELETE | `/api/children/:child_id` | token, family owner | `204` with an empty body. Permanently deletes the child and cascades to measurements, milestones, immunization records, and immunization series choices. |

A missing or inaccessible family or child, or a malformed ID, returns `404` with `data tidak ditemukan`. Missing or invalid access tokens return `401`, impersonated accounts return `403`, and
unexpected authentication, permission loading or storage failures return `500`.

### Permissions

| Permission | Seeded to | Grants |
|---|---|---|
| `child:list_any` | `admin`, `superadmin` | list profiles in the requested family with `?scope=all`, regardless of membership |

Omit `scope` or leave it empty to require membership. The server ignores `scope=all` without the permission.
Other nonempty values return `400`. Only GET reads `scope`. The list is always an unpaginated array.
Adding or editing a profile requires family membership. Only the family owner can delete it.
The `child:list_any` permission gives read access only.

### Request and response shapes

Send JSON such as `{"name":"Rara","birth_date":"2024-08-01","sex":"F"}`. All three fields are required.
The name input allows at most 80 characters. The trimmed name must be nonempty and contain no NUL characters. Send `birth_date` as
`YYYY-MM-DD` with a year of at least 1 and a date no later than today in the app time zone. `sex` is `F` or `M`.

PUT accepts the same JSON and validation as POST. The new birth date can be the same as the earliest
measurement (`measured_on`), immunization (`given_on`), or milestone observation date (`updated_at` as a
calendar date in the app time zone). A later date returns `400` with
`tanggal lahir tidak boleh setelah tanggal catatan anak yang paling awal`

A profile has `id` and `family_id` (UUIDs), `name`, `birth_date` (RFC 3339 timestamp) and `sex`.
Successful JSON responses have `log_id`, `code`, `status`, `message` and `data`. GET puts an array of
profiles in `data`, with `[]` for an empty family. POST and PUT put one profile in `data`. Error responses use
an `error` array with `code` and `message` entries in place of `data`.
