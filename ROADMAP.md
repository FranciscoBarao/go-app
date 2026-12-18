# Roadmap

Development roadmap and task list for go-app. This is the single source of truth for what to work on next and progress made.

## How to use

- Task states: `[ ]` todo, `[~]` in progress / partial, `[x]` done, `— Deferred` for postponed.
- Record progress as a nested, dated bullet under a task (e.g. `- 2026-07-06: ...`).
- Before writing code, read this file and mark the relevant task in progress.
- After partial work, update the task with a dated progress note. After completing, mark it `[x]`.
- Off-roadmap work still gets logged (add it under the right phase or `## Ad-hoc / unplanned`).
- See the `task-manager` skill (`.cursor/skills/task-manager/SKILL.md`) for full conventions.

## Phases at a glance

1. Rich model & CRUD ✅
2. Browse & query
3. Catalog images
4. Frontend
5. BGG seed import
6. Accounts & Lists

Phases are listed in intended work order. Phase 3 (images) can run in parallel with the Phase 4 skeleton, and Phase 5 (import) can overlap later frontend sub-phases:

`2  ->  4.1 skeleton (+ 3 images in parallel)  ->  4.2  ->  5 import  ->  4.3-4.5  ->  6`

High-priority engineering backlog items (caching) are slotted in opportunistically alongside the phases above.

## Phase 1 — Rich model & CRUD ✅

Goal: A solid domain model and slug-based API.

- [x] Slugs on boardgames, contributors, categories, mechanisms
- [x] Rich boardgame fields (players, play time, age, description, bgg_id)
- [x] Contributors + role-based credits
- [x] Categories/mechanisms: id + slug + name
- [x] Soft/hard delete (`?hard=true`, `deleted_at`)
- [x] Tags removed
- [x] No images — Deferred by design (now scheduled: see Phase 3)
- [x] Single migration (0001)
- [x] Create flow: Request → service → DTO → storage → Boardgame
- [x] Reference-only associations (taxonomy must exist first)
- [x] Slug derived from name (immutable on update)
- [x] boardgame_names / alternate names — Removed (search via ILIKE later)

### Still open polish

- [x] README / Swagger out of date
  - 2026-07-06: rewrote catalog README (slug-based API, contributors, domain model + ER diagram); regenerated Swagger (`docs.go`/`swagger.json`/`swagger.yaml`) with swag v1.8.2.
- [x] Slug collision handling
  - 2026-07-06: implemented as `409 Conflict` on duplicate slug + `400` on empty slug across boardgame/category/mechanism/contributor. No auto-suffix (rejected `catan-2` style; disambiguate via name).
- [x] Non-nullable scalar fields
  - 2026-07-06: `description`, `year_published`, `min_play_time`, `max_play_time` are now NOT NULL with zero/empty "unset" sentinel + CHECK constraints. `min_age`/`bgg_id`/`boardgame_id` stay nullable.
- [x] PATCH clearing nullable fields with JSON `null` — Resolved by design
  - 2026-07-06: made the collapsible scalars non-nullable, so explicit null-clear is unnecessary. Send `""`/`0` to unset; omit to leave unchanged.
- [ ] Soft-deleted slug reuse (partial unique index `WHERE deleted_at IS NULL`)

## Phase 2 — Browse & query (next)

Goal: Make the catalog usable for discovery without a frontend.

- [x] Pagination (page / pageSize + total count envelope)
  - 2026-07-16: implemented via HTTP `QUERY` endpoints for all four list resources (boardgame, category, mechanism, contributor). JSON body carries `pagination`/`sort`/`filters`/`include_deleted`; response is a `{data, page, pageSize, totalItems, totalPages}` envelope. Pagination normalized in `listopt` (defaults page 1 / size 10, max 100). GET list endpoints now return a plain first-page array.
- [x] `GET` list endpoints: query-param pagination/sort/filter + envelope
  - 2026-07-28: GET lists were silently truncating (first 10, bare array, no total, no way to reach page 2). They now accept `?page/pageSize/sort=field.order/filter=field.op.value` (repeatable) and return the same envelope as `QUERY`, which becomes the escape hatch for filters too complex for a URL. Both methods share one validation path (`newQueryRequestFromURL` → `toQuery`) and each controller's `list` helper. Swagger documents the GET params and envelope via per-resource `*Page` mirrors, since the pinned swag (v1.8.x) renders generics as untyped objects.
- [~] Multi-filter (category, mechanism, contributor, player count, etc.)
  - 2026-07-16: scalar multi-filter shipped via `QUERY` `filters[]` (like/eq/lt/le/gt/ge, AND-combined) on model `db` columns. Association-based filters (by category/mechanism/contributor slug) still pending.
  - 2026-09-12: scalar filters/sorts use per-resource `listopt.Allowlist` values (JSON names). Association-based filters still pending.
  - 2026-09-13: list handlers build once with `NewQuery` and pass `listopt.Query` into `GetAll` (no second merge in the service).
  - 2026-09-13: `eq` on int columns requires a parseable number; string `eq` of `"123"` stays text.
  - 2026-09-13: per-resource `QueryAllowlist` definitions locked in `query_test.go`; operator tests stay in `listopt/allowlist_test.go`.
  - 2026-09-13: clarified list-query nomenclature (`Allowlist`/`Query`, `Parse*`, `toQuery`).
- [ ] Text search: `q=` with ILIKE on name + slug
- [ ] Taxonomy browse endpoints, e.g.:
  - [ ] `GET /api/category/{slug}/boardgames`
  - [ ] `GET /api/mechanism/{slug}/boardgames`
  - [ ] `GET /api/contributors/{slug}/boardgames`
- [~] `include_deleted` for admin use (partially exists on list)
  - 2026-07-16: supported on boardgame `GET` (`?include_deleted=true`) and `QUERY` (`include_deleted` body field).

## Phase 3 — Catalog images

Goal: image support for catalog resources. Independent of Phase 2; can run in parallel with the Phase 4 skeleton.

- [x] Decide storage strategy (external URL vs object storage e.g. MinIO/S3) — decide first, it shapes the rest
  - 2026-12-04: hybrid. Postgres `media` table holds references; S3-compatible store holds bytes. MinIO in compose. Presigned PUT + complete. Vendor-neutral `MEDIA_*` config.
- [x] Add image fields + migration (cover + thumbnail on boardgame; optional on contributor/category)
  - 2026-12-04: one `media` table (key, type, resource_type, resource_id, url, content_type). No columns on the four resource tables. Cover allowed on all four; product default is boardgame cover + taxonomy thumbnail.
- [x] API accepts/returns image references; validation
  - 2026-12-04: OAuth `/images/{thumbnail|cover}` uploads/complete/delete on all four resources. List returns thumbnail only. Cover complete is allowed on taxonomy. Soft-delete keeps `media` rows; hard-delete removes rows then best-effort object Delete.
  - 2026-12-14: image handlers live on each resource controller; transport no longer shares one image helper across domains.
- [ ] Multiple images / gallery — see Phase 6.5
- [ ] Frontend rendering — handled in Phase 4 (4.2)
- [ ] CDN in front of the public bucket — Catalog still returns URLs
- [ ] Cloud cutover: point `MEDIA_*` at R2 or S3; drop MinIO in that environment
- [ ] E2E tests against media storage (MinIO in CI or equivalent)

## Phase 4 — Frontend

Goal: public browse UI on top of Phase 2 APIs. Built in `frontend/` (Phase 4.1 skeleton in place, screens empty). No user accounts in scope here — that moves to Phase 6.

### Phase 4.1 — Skeleton (HIGH — before Phase 5)

- [x] Framework choice + project scaffold
  - 2026-11-20: Vite 8 + React 19 + TypeScript, Biome for lint, Vitest for tests. Source lives under `frontend/internal/`, layout in `core/docs/standards/react-project-organisation.md`. Needs Node 22.12+.
  - 2026-11-20: Node pin moved to 26 LTS. Vite stays 8.3.8 and React stays 19.3.1, the current releases.
- [x] Routing + base layout / navigation
  - 2026-11-20: React Router, route table in `internal/app/routes.tsx`, empty screens per feature. Layout is only the four list links.
- [~] API client + environment/config wiring
  - 2026-11-20: `internal/services/catalog` stubs and `internal/config` (`VITE_CATALOG_BASE_URL`). HTTP calls are still `// TODO`. Nothing imports the client yet, so the build arg has no runtime effect.
- [x] Dockerized dev setup (compose integration)
  - 2026-11-20: production nginx image (`frontend/Dockerfile`, `nginx.conf`) and compose service on port 5173. `make dev` runs the Vite server on the host. Image not built yet: the Docker daemon was not running.
  - 2026-11-20: image built (`go-app-frontend`, 93.7MB). nginx config test passed. Container serves `/boardgames/catan` as the app and returns 404 for a missing hashed asset.

### Phase 4.2 — Browse & detail

- [ ] Boardgame list page
- [ ] Game detail page (by slug)
- [ ] Image rendering (cover/thumbnail from Phase 3)

### Phase 4.3 — Search & filter UI

- [ ] Text search (`q=`)
- [ ] Multi-filter controls (category, mechanism, contributor, player count)
- [ ] Pagination controls

### Phase 4.4 — Taxonomy pages

- [ ] Category browse page
- [ ] Mechanism browse page
- [ ] Contributor browse page

### Phase 4.5 — Polish

- [ ] Loading / error / empty states
- [ ] Responsive layout
- [ ] Basic accessibility pass

## Phase 5 — BGG seed import

Goal: Bootstrap real data. Deprioritized below the Phase 4.1 skeleton — schedule after the frontend skeleton; may run in parallel with later frontend sub-phases.

- [ ] `catalog/cmd/bggimport` CLI
- [ ] Curated seed list + `make seed-bgg`
- [ ] Map BGG XML → catalog model (bgg_id, contributors, taxonomy)
- [ ] Alternate names can wait until search needs them (or denormalized `search_text`)

## Phase 6 — Accounts & Lists

Goal: introduce user accounts and personal/group game lists. Build on the existing `user-management/` and `list-service/` scaffolding.

### Phase 6.1 — Auth foundation

- [ ] Finish user-management: register / login / JWT issuance
- [ ] Shared auth middleware across services
- [x] Protect catalog write endpoints (currently unprotected)
  - 2026-12-04: oauth.Authorize on POST/PATCH/DELETE/Rate; GET/QUERY stay public. Any valid user-management token; roles later.
- [ ] User model + roles (admin vs user)

### Phase 6.2 — Lists core

- [ ] Owned games + wishlist
- [ ] `list-service` CRUD referencing catalog by slug
- [ ] "Discontinued" handling per `list-service/README.md` decision (append-only, flag on catalog lookup)

### Phase 6.3 — Play sessions

- [ ] Log plays (game, date, players, scores)

### Phase 6.4 — Groups

- [ ] Group membership
- [ ] Aggregate "available games" across a group's owned collections

### Phase 6.5 — User gallery and untrusted media

Depends on 6.1 users. Same presign + complete HTTP shape as official slots. User photos are extra `media` rows (`type=gallery`), not new columns.

Treat uploaded bytes as hostile. Auth only authorizes the write.

- [ ] Presign lands in a **quarantine** bucket/prefix (private, no anonymous GET). Complete must not insert a public `media` row until validation passes
- [ ] Decode then re-encode with a real image library; reject failed decode; store Catalog-written jpeg/webp, not the original container. Optional malware scan is extra, not the main control
- [ ] Promote a copy into the public bucket and insert `type=gallery` with a unique `key`. Rejection deletes the quarantine object. Human moderation can sit after automated validation
- [ ] Serve sanitized bytes from the media host (later CDN) with a locked content-type and `nosniff`. Keep SVG/HTML off the allow-list
- [ ] Official staff slots may reuse this pipeline later and skip human moderation; Phase 3 stays Head-only

### Cross-cutting

- [ ] Service-to-service auth / API gateway considerations
## Work Backlog

Prioritization uses priority buckets (High / Medium / Low / Very Low) mapped to MoSCoW (H = Must/Should, M = Should/Could, L = Could, VL = Won't-for-now). SWOT is intentionally not used — it is a strategic-analysis tool, not a backlog prioritizer.

| Item                                           | Type    | Priority | MoSCoW | Notes                                                     |
| ---------------------------------------------- | ------- | -------- | ------ | --------------------------------------------------------- |
| Caching                                        | Eng     | High     | Must   | Response/query cache (e.g. Redis) + invalidation strategy |
| Kubernetes test env for CD                     | Eng     | Medium   | Should | Hosted test environment for continuous deployment         |
| Performance / load tests                       | Eng     | Medium   | Could  | Throughput and latency under load                         |
| UI testing                                     | Eng     | Medium   | Could  | Frontend component + e2e tests                            |
| Security tests                                 | Eng     | Low      | Could  | Security checks and vulnerabilities check                 |
| Separate soft and hard delete across layers    | Eng     | Low      | Could  | Split soft/hard delete methods in transport, service, and store to simplify branching logic |
| Map decodeJSONBody errors to HTTP in one place | Eng     | Low      | Could  | Handlers repeat the errBadRequest / errRequestTooLarge / 500 switch after decodeJSONBody |
| Uniform media package error messages           | Eng     | Low      | Could  | Use a consistent format such as `failed to complete image` instead of mixed `complete image %q: internal error` strings |
| Test media storage end-to-end                  | Eng     | Medium   | Should | Exercise presign, PUT, complete, and delete against MinIO; verify CORS, public URL, and orphan behavior |
| Game editions/versions as first-class entities | Product | Low      | Could  | Distinct from name aliases                                |
| Community (reviews, forums, ratings)           | Product | Very Low | Won't  | Deferred                                                  |
| Shopping / marketplace                         | Product | Very Low | Won't  | Deferred                                                  |



## Work Done

| Item                   | Date       | Notes                                                                                                                                                                                                                                                                                                                          |
| ---------------------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Improve Error Handling | 2026-10-06 | standard in core/docs/standards/error-handling.md.                                                                                                                                                                                                                                                                             |
| Move deserializer      | 2026-10-06 | catalog JSON decoding lives in transport as decodeJSONBody, with unit tests.                                                                                                                                                                                                                                                   |
| Persistence layer      | 2026-10-07 | catalog store under internal/store/postgres, golang-migrate, standard in core/docs/standards/persistence.md.                                                                                                                                                                                                                   |
| Catalog test coverage  | 2026-10-16 | catalog/docs/qa-test-coverage.md; filled unit and integration gaps; no coverage gate.                                                                                                                                                                                                                                          |
| Catalog store tests    | 2026-10-16 | Each resource has its own suite. The store client is `db`; the embedded process stops in test cleanup.                                                                                                                                                                                                                         |
| Logging improvement    | 2026-10-18 | standard in core/docs/standards/logging.md; catalog stays on zerolog console output, rejects an unknown level, and attaches request_id in middleware.                                                                                                                                                                          |
| Config loading         | 2026-10-18 | improved config-loading.md.                                                                                                                                                                                                                                                                                                    |
| CI, commits, releases  | 2026-11-24 | Workflows: validate-pr, check (`catalog/**`), check-frontend (`frontend/**` only), tag, release. Standards: conventional-commits, branch-nomenclature, release. PR template. Skills: git-branch, git-pr, index in `core/ai/skills/README.md`. `vX.Y.Z` on merge to main. Squash settings still need applying in the GitHub UI. |
| Bruno API client       | 2026-11-24 | Replaced `thunder-tests/` with `api-client/` (Catalog + User Management). Catalog requests match the slug API. OAuth token endpoints save `token`; Catalog writes send Bearer. Committed Thunder token was not migrated.                                                                                                       |
| Catalog write OAuth    | 2026-12-04 | Catalog POST/PATCH/DELETE/Rate require `oauth.Authorize`; GET/QUERY stay public. API tests mint a real access token.                                                                                                                                                                                                           |
| Catalog official images | 2026-12-04 | Hybrid `media` table + S3-compatible store. Presigned PUT + complete. Thumbnail on all four resources; cover default on boardgame. MinIO in compose. |
