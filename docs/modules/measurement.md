# Measurement module

Record, list, and correct a child's growth measurements. Family members share the history.

- Code: `internal/{domain,dto,services,repositories}/measurement`, `internal/handlers/http/measurement`,
  `internal/router/measurement` (`wire.go`, `register.go`).

## Routes

Use the caller's own Bearer access token from `POST /api/user/login`. Child and measurement path IDs are UUIDs.

| Method | Path | Auth | Notes |
|---|---|---|---|
| GET | `/api/children/:child_id/measurements` | token, `Auth()` then `LoadPermissions()` | `200` with an array ordered by measurement date and then ID, oldest date first. Invalid scope returns `400`. |
| POST | `/api/children/:child_id/measurements` | token, child's family member | `201` with the recorded measurement. Invalid input returns `400`. |
| PUT | `/api/children/:child_id/measurements/:measurement_id` | token, child's family member | `200` with the corrected measurement. Invalid input returns `400`. An invalid measurement UUID, missing measurement or measurement for a different child returns `404`. |

All routes return `404` for an invalid child UUID, a missing child or a child outside the caller's access.
Missing or invalid access tokens return `401`, impersonated accounts return `403`, and unexpected
authentication, permission loading or storage failures return `500`.

### Permissions

| Permission | Seeded to | Grants |
|---|---|---|
| `measurement:list_any` | `admin`, `superadmin` | list measurements for the requested child with `?scope=all`, regardless of family membership |

Omit `scope` or leave it empty to require membership. The server ignores `scope=all` without the permission.
Other nonempty values return `400`. Only GET reads `scope`. The list is always an unpaginated array.
Recording and correcting measurements require membership in the child's family.

### Request and response shapes

POST and PUT accept the same JSON fields.

| Field | Type | Meaning |
|---|---|---|
| `measured_on` | string | Required `YYYY-MM-DD` date from birth through today in the app time zone, inclusive. |
| `weight_kg` | number or null | Weight in kg, 0.01–60 inclusive. |
| `length_cm` | number or null | Length in cm, 0.01–150 inclusive. |
| `head_cm` | number or null | Head circumference in cm, 0.01–100 inclusive. |

At least one metric must have a numeric value. On PUT, an omitted or null metric clears the previous value.

A measurement has `id` and `child_id` (UUIDs), `measured_on` (RFC 3339 timestamp), all three metric
fields (numbers or null), `created_by` and `updated_by` (account UUIDs). Corrections keep the original
creator and set `updated_by` to the account making the correction.

Successful JSON responses have `log_id`, `code`, `status`, `message` and `data`. GET puts an array in
`data`, with `[]` when there are no measurements. POST and PUT put one measurement in `data`. Error
responses use an `error` array with `code` and `message` entries in place of `data`.

## Dashboard references

The dashboard plots WHO monthly points from ages 0–24 months using the SD2neg, SD0 and SD2 columns for
girls and boys. Take length measurements with the child lying down for comparison with the length curves.
Measurements beyond the chart's age range remain in the history. [WHO weight-for-age](https://www.who.int/tools/child-growth-standards/standards/weight-for-age),
[length/height-for-age](https://www.who.int/tools/child-growth-standards/standards/length-height-for-age),
[head circumference-for-age](https://www.who.int/tools/child-growth-standards/standards/head-circumference-for-age).
