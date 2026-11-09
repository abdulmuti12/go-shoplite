# Gap analysis / parity gate

This is a substantial migration baseline, **not** a complete audited 1:1 port of 254 Laravel project files.

## Blocking for production cutover

1. **Build unavailable during creation**. External Go dependencies could not be downloaded. Run `go mod tidy`, `go test ./...` and `go build ./cmd/...` with network access. Fix any compile or runtime issues before deploy.
2. **No live MySQL test**. The SQL is a latest-state approximation built from Laravel migrations/models, not a replay of Laravel data migrations. Perform `SHOW CREATE TABLE` diff, validate charset, nullable/default, unique indexes and special columns (notably `projects`, `product`, `addresses`, location tables). Migration runs only in new database; production database needs an independently reviewed transition plan.
3. **No automated snapshot equivalence**. Confirm every endpoint's status, JSON key presence, pagination nesting, sort and filters with Laravel fixtures and frontend test traffic. DTO presentation is initial approximation; some mappers/project/press views will differ.
4. **Multipart/file update flows**. File persistence and basic MIME rules work as a baseline. Storage directory mapping, image deletion, PDF catalog edge cases, `color_product`, `product_made`, and project 10-file flows require end-to-end regression testing.
5. **Authentication**. Existing Laravel JWT cannot be carried over without a guard-specific compatibility adapter. Password reset SMTP and Google OAuth are implemented as adapters, but not integration-tested. Laravel login throttling has not been ported; configure gateway rate limits before exposure.
6. **Feature handlers**. The original Laravel `apiResource` route list contains methods absent from their controllers, and duplicate/overriding route definitions; this Go router implements functional subsets. Customer order/transaction stubs, complex press/project filtering, admin order checkout, admin-only edge routes, and original customer nested DTOs are **not** equivalent yet.
7. **Authorization**. The intended RBAC for admin CRUD was ported for `admins` and `roles`; audit all menu-level permissions, `users/settings`, and per-resource access before use with real data. Public read of private customer information was deliberately not mirrored.
8. **Data seeding**. Only admin, roles and menus are seeded. Location master data and legacy Laravel migrations/data imports require separate controlled import.
9. **Infrastructure**. No load tests, outage recovery tests, secure headers gateway config, structured audit logging or automated rollback.

## Checklist before cutover

- [ ] `go mod tidy && go test ./... && go vet ./...` passes.
- [ ] Compare staging MySQL schema and database fixtures with old Laravel source.
- [ ] Every FE-used route verified request → Laravel JSON vs Go JSON; no extra/missing keys.
- [ ] Admin role/menu permission matrix tested.
- [ ] Login/logout/reset/Google social auth/customer registration tested.
- [ ] Products/categories/brands/press/projects/banners/catalogs/file upload tested.
- [ ] Pagination/query filters/null values and URL formats checked.
- [ ] Backup + rollback routing strategy in place, separate deployment from existing Laravel.

## Original-source observations

- `routes/api.php` declares `get-role` more than once and `get-brand` repeatedly under admins.
- `/api/customers/project` uses two `apiResource` registrations for the same URI.
- Certain Laravel `apiResource` declarations map to missing controller methods. They cannot be treated as working endpoints without runtime observation.
- `BannerResource.php` contains a `decription` typo. A strict API-compatibility review must choose whether to reproduce this intentional/accidental key.
- `product` has manual numeric IDs, and some schema migrations contain nested/incorrect table names (`products` vs `product`).

## Suggested next engineering step

Generate contract fixtures against the currently running Laravel API (including authenticated cases). Refactor remaining controllers feature-by-feature, moving all transactional application behavior behind ports; do not point production frontend to this repository until those tests pass.
