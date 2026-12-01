# Milestone module

Development checklist and observations shared by a child's family.

- Code: `internal/{domain,dto,services,repositories}/milestone`, `internal/handlers/http/milestone`,
  `internal/router/milestone` (`wire.go`, `register.go`).

## Routes

Use the caller's own Bearer access token from `POST /api/user/login`. The `:child_id` path parameter is a UUID.

| Method | Path | Auth | Notes |
|---|---|---|---|
| GET | `/api/children/:child_id/milestones` | token, `Auth()` then `LoadPermissions()` | `200` with the full checklist and the child's saved statuses. Invalid scope returns `400`. |
| PUT | `/api/children/:child_id/milestones/:milestone_id` | token, child's family member | `204` with an empty body. Invalid input returns `400`. An unknown checklist ID returns `404`. |

Both routes return `404` for an invalid child UUID, a missing child or a child outside the caller's access.
Missing or invalid access tokens return `401`, impersonated accounts return `403`, and unexpected
authentication, permission loading or storage failures return `500`.

### Permissions

| Permission | Seeded to | Grants |
|---|---|---|
| `milestone:list_any` | `admin`, `superadmin` | list the checklist and observations for the requested child with `?scope=all`, regardless of family membership |

Omit `scope` or leave it empty to require membership. The server ignores `scope=all` without the permission.
Other nonempty values return `400`. Only GET reads `scope`. The list is always an unpaginated array.
Saving an observation requires membership in the child's family.

### Request and response shapes

For PUT, use an `id` from the checklist, such as `social-smile`, as `:milestone_id`. Send
`{"status":"seen"}` with one of `seen`, `not_seen` or `unobserved`.

GET returns `log_id`, `code`, `status`, `message` and a `data` array. Each entry has `id` (string),
`age_from` and `age_until` (integers in months), `label` (string) and `status` (one of the three values).
Items without a saved observation have status `unobserved`. Error responses use an `error` array with
`code` and `message` entries in place of `data`.

## Dashboard references

The checklist uses examples from the developmental markers in Buku KIA. Families can use their dashboard
notes during consultations. [Buku KIA 2024](https://kesprimkom.kemkes.go.id/konten/146/143/0/buku-kesehatan-ibu-dan-anak-kia).
