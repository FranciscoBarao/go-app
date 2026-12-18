# Media Storage

## Overview

The media storage layer manages named image slots (such as `thumbnail` and `cover`) for parent resources using a hybrid model:

- **Metadata store**: Relational table (`media`) storing logical keys, slot types, parent resource references, public URLs, and content types.
- **Object store**: S3-compatible bucket storing raw image bytes.

Clients upload bytes directly to the object store via presigned URLs rather than proxying binary payloads through the application server. API payloads use **images** terminology, while storage adapters, configuration, and the database table use **media**.

## Architectural Choices

- **Hybrid storage**: The `media` table holds `key`, `type`, `url`, `content_type`, and the parent reference (`resource_type`, `resource_id`). Raw bytes live in the bucket.
- **S3-compatible API**: A single S3 client supports local (e.g. MinIO) and cloud backends (e.g. Cloudflare R2, AWS S3), differing only by `MEDIA_*` configuration.
- **Presigned PUT + complete**: Resource create/update endpoints stay JSON. Bytes flow directly from client to bucket without buffering in the application server.
- **Single media table**: Rather than repeating image columns on every resource table, a single `media` table supports named slots (`thumbnail`, `cover`) and future multi-image galleries via extra rows.
- **List vs detail projection**: List endpoints return `thumbnail` only; detail (`GET`) endpoints return all populated slots. Browsers fetch bytes directly from the media host.
- **Service-level allow-lists**: Slot `type` and `content_type` allow-lists are enforced in the service layer rather than SQL `CHECK` constraints; the database enforces uniqueness and column lengths.

## Data Model

| Relational `media` table | Object store bucket |
| --- | --- |
| Primary key `(key, type)` | Object stored at `key` |
| Partial unique index `(resource_type, resource_id, type)` for named slots | Overwrite on the same key |
| `url`, `content_type` | Raw bytes |
| `resource_type` + `resource_id` link to parent | No application metadata |

- **Logical key**: Derived deterministically from the resource type, resource slug/identifier, and slot type (e.g. `<resources>/<slug>/<slot>`). Client filenames are ignored.
- **Client payload**: Exposes only `url` and `content_type`. Internal storage keys are not returned to clients.

## Configuration

The object store adapter is configured via backend-agnostic `MEDIA_*` environment variables:

- `MEDIA_ENDPOINT` — S3 SDK endpoint
- `MEDIA_BUCKET` — Target bucket name
- `MEDIA_ACCESS_KEY` / `MEDIA_SECRET_KEY` — Credentials
- `MEDIA_PUBLIC_BASE_URL` — Public base URL returned to clients
- `MEDIA_USE_PATH_STYLE` — Path-style addressing toggle (e.g. `true` for local S3-compatible servers)
- `MEDIA_PRESIGN_TTL` — Presigned URL lifetime (default `5m`)

## Upload Flow

Uploads use a two-step presign-and-complete protocol. Authorization and presigning authorize a write; they do not sanitize file contents.

### 1. Presign (`POST .../{slot}/uploads`)

1. Verify the caller is authorized and the parent resource exists.
2. Validate the slot type (`thumbnail` or `cover`) and requested `content_type` against the allow-list (`image/jpeg`, `image/png`, `image/webp`). SVG and HTML are rejected.
3. Generate a time-bounded presigned `PUT` URL bound to the deterministic object key, `MEDIA_PRESIGN_TTL`, and signed `Content-Type` header.
4. Return the HTTP method, signed URL, required headers, and expiration (`expires_in`).

The client uploads bytes directly to the presigned URL using the query-string signature (without application Bearer tokens).

### 2. Complete (`POST .../{slot}`)

1. Verify the parent resource exists and validate the slot type and `content_type`.
2. Issue a `Head` request to the object store for the deterministic key:
   - Missing object → `404 Not Found`; no row is written.
   - Size `<= 0` or `> 5 MiB` → `400 Bad Request`; existing row is unchanged.
   - Declared `Content-Type` (falling back to the request value if absent) must remain on the allow-list.
3. Upsert the media record in the metadata store with the public URL and normalized content type.
4. Return the resulting slot (`url` and `content_type`).

After completion, read endpoints do not `Head` the bucket. Repairing a missing or corrupt object is done by deleting the slot and re-uploading.

## External HTTPS URL Attachment

Resources may attach externally hosted images during create or update operations without uploading bytes to the object store.

- **Create**: Non-empty `thumbnail_url` / `cover_url` fields are validated as `https://` URLs with a non-empty host, then upserted into the metadata store under the deterministic logical key.
- **Update (PATCH)**: URL fields distinguish three states:
  - **Omitted**: No change to the slot.
  - **`null` or empty string**: Clears the slot (removes the metadata row and deletes stored bytes if hosted in the managed bucket).
  - **Non-empty URL**: Validates HTTPS and upserts the external URL into the metadata store.

## Slot Deletion (`DELETE .../{slot}`)

1. Verify the parent resource exists and the slot type is valid.
2. Delete the matching row from the metadata store and return the deleted record. If no row exists, treat the operation as a no-op and succeed.
3. Best-effort delete the object from the object store if its URL belongs to `MEDIA_PUBLIC_BASE_URL`. External URLs are skipped. Object deletion failures are logged and do not fail the request.

## Failure Semantics & Resource Deletion

The relational database and object store do not share a transaction. The database is the source of truth; orphan objects in the bucket are preferred over dangling URLs that return `404`.

- **Expired presign, failed PUT, or skipped complete**: `Head` misses (`404`), no row is written; retrying overwrites the same key.
- **PUT without complete**: Leaves an orphan object; the resource exposes no image.
- **Complete `Head` succeeds, database write fails**: Client retries complete.
- **Object store unreachable on `Head`**: Treated as a storage failure (`500`), not a missing object.
- **Soft delete**: Preserves media rows and bucket objects so the resource can be restored without losing images.
- **Hard delete**:
  1. Collect media records for the resource (and any owned child resources).
  2. Delete the media rows and parent resource atomically in one database transaction.
  3. After commit, best-effort delete managed objects from the bucket, skipping external URLs and logging any storage errors without failing the delete.

## Future Evolution

- **CDN**: Place a CDN in front of the public bucket without changing the API URL shape.
- **Cloud cutover**: Point `MEDIA_*` at a managed S3-compatible provider (e.g. R2, S3).
- **Untrusted user uploads / galleries**: Store extra rows with `type=gallery`, upload into a private quarantine bucket, decode and re-encode with an image library (plus optional malware scanning), and promote validated copies to the public bucket.
- **Orphan sweeper**: Periodically reconcile bucket keys against `media.key` to remove orphans or flag broken references.
