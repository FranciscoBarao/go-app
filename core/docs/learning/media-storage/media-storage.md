# Media Storage

An image in an application has two distinct parts: a **reference** the API can return, and **bytes** a client can render. Those two parts can live in the same place or in separate systems. Choosing a strategy depends on read volume, file size, deployment topology, and who is allowed to upload.

The original client filename (e.g. `box.png`) is not a reliable identity. Two different resources can upload files with the same name. The storage layer assigns a deterministic or unique key so duplicate client filenames never collide.

## Storage Strategies

| Strategy | How it works | When it fits | Tradeoffs & cost |
| --- | --- | --- | --- |
| **External URL** | The database stores an `https://...` URL. Bytes stay on a third-party host. | A third party already hosts the assets, or an early version with no storage infrastructure of its own. | Links can break or change without notice. No control over caching, content type, or file size. |
| **Database (`bytea` / BLOB)** | Raw bytes live in a column alongside the resource row. | Tiny icons, very low volume, single-process apps where database backups must include all files. | Tables bloat quickly. List queries pay I/O overhead for bytes they rarely return. Database backups and replicas grow with every file. |
| **Local disk** | The application writes files to a local directory and stores a file path in the database. | A single-node deployment that will not scale horizontally. | Additional replicas cannot see the files. Deploys, migrations, and disaster recovery must manage and replicate a shared volume. |
| **Object storage** | Bytes live in an S3-compatible bucket addressed by a key; the API talks to the bucket over HTTP. | Many files, multiple environments, horizontal scaling, or a future CDN. | Introduces a second backend. Database and bucket writes are not a single transaction and can drift. |
| **Hybrid (relational metadata + object store)** | A relational `media` table stores `url`, `type`, `content_type`, and `key`; the bucket stores raw bytes. | List endpoints that must include thumbnail URLs without extra round-trips, paired with files too large for a database. | Same two-backend drift as object storage; requires explicit failure semantics (prefer orphan objects over broken URLs). |

### Dedicated Media Table vs. Resource Columns

Storing image references in a single `media` table keyed by `(resource_type, resource_id, type)` avoids repeating `thumbnail_url` and `cover_url` columns on every resource table:

- A partial unique index on `(resource_type, resource_id, type)` enforces at most one active record per named slot (`thumbnail`, `cover`).
- Additional images (such as a multi-photo gallery) become extra rows rather than schema migrations.
- Large consumer platforms follow this pattern: named slots for primary/cover artwork and collections of rows for galleries, with the API returning URLs so browsers fetch bytes in parallel from a store built for static files.

## CDN (Content Delivery Network)

A CDN is a caching layer in front of the origin bucket, not a replacement for storage.

- Edge nodes cache successful `GET` responses so subsequent viewers in the same region are served without hitting the bucket.
- The API continues returning the same URL shape (pointing to the CDN hostname instead of the raw bucket).
- At public scale, list pages trigger dozens or hundreds of thumbnail requests at once; a CDN makes that traffic cheap and fast. In local development, the bucket runs on the same machine as the browser, so a CDN adds no benefit.

## Upload Patterns: Proxy vs. Presigned PUT

### Server Proxy

The client sends image bytes to the application server, which buffers the body and writes it to the bucket.

- **Tradeoff**: Simple client flow, but the application server must buffer large payloads, consume memory/bandwidth, and maintain separate multipart upload paths alongside JSON APIs.

### Presigned PUT + Complete

The application server returns a short-lived signed `PUT` URL. The client uploads bytes directly to the bucket (authorized by the URL signature, not an application Bearer token), then calls a completion endpoint on the application server.

- **Tradeoff**: Keeps resource APIs pure JSON and keeps binary traffic off the application server. Official named slots and future galleries can share the exact same two-step protocol. Requires CORS configuration on the bucket and a completion step to record metadata.

## Security & Validation Gates

Authentication and presigned URLs answer one question: *may this caller `PUT` to this key, for a short time, with these headers?* They do not inspect the uploaded bytes. An authorized caller can still upload a polyglot file, HTML labeled as `image/webp`, or corrupt data under the size limit.

| Gate | What it proves | What it does not prove |
| --- | --- | --- |
| **Application auth (e.g. OAuth)** | The caller is allowed to request an upload URL for an existing resource. | That the file is a valid image. |
| **Signed `PUT`** | Exact key, declared `Content-Type` header, and expiration TTL. | That the body matches the header, or the payload size (unless signed). |
| **Complete `Head`** | An object exists, its declared content type is on the allow-list, and its size is within bounds. | Valid pixels, magic bytes, or absence of malware. |

- **`Head`-only validation** is a **slot-integrity** gate: it confirms the slot is non-empty, within size limits, and labeled as an allowed image type. It is not content sanitization.
- **Decode and re-encode** with a real image library is the primary sanitizer for untrusted uploads: reject files that fail to decode, and store newly encoded JPEG/WebP output rather than the original container.
- **Malware scanning** catches known signatures and serves as defense-in-depth, not a replacement for re-encoding.
- **Quarantine bucket/prefix** isolates untrusted uploads in a private location. Nothing becomes public until automated validation (and optionally human moderation) promotes a sanitized copy to the public bucket.

## Failure Semantics Across Two Backends

Because a relational database and an object store do not share a transaction, partial failures must be designed for explicitly:

- **Database as source of truth**: A row in `media` defines whether a resource has an image.
- **Prefer orphans over 404s**: An unreferenced object in the bucket is harmless and can be swept later; a database row pointing to a missing object breaks the UI.
- **Idempotent retries**: Re-uploading or retrying completion overwrites the same deterministic key.
- **Soft vs. hard delete**: Soft-deleting a resource keeps both database rows and bucket objects so the resource can be restored. Hard-deleting removes the database rows first (atomically with the resource), then performs a best-effort object delete—logging any storage error without failing the delete.
