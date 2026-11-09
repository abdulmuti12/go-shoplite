# Route coverage summary

Route definitions are in `internal/adapters/transport/httpapi/router.go`; original source is in `reference/laravel/api.php`.

| Prefix | Representative implemented routes | Status |
|---|---|---|
| `/api/admins` | `login`, `me`, `logout`, `change-password`, `forgot_password`, `reset_password` | Baseline; email/token integration unverified |
| `/api/admins` | `admin`, `role` CRUD, `get-role`, `get-menu`, `get-edit-role/{id}` | Baseline CRUD and relationship sync |
| `/api/admins` | `product`, `category`, `brand`, `made`, `banner`, `project`, `promotion`, `press-release`, `catalog`, `logo` | Generic CRUD + DTO adapter; verify per feature |
| `/api/admins` | `customer`, `order`, `transaction`, `contact-us`, `list-contact` | Read-only/selected methods; not full business flows |
| `/api/admins` | `logo/{id}/set-active`, `active-logo`, `dashboard`, edit aliases, lookup aliases | Baseline special adapters |
| `/api` | `product`, `project`, `press`, `part-*`, `home-banner`, `customer-promotion`, `press-release` | Baseline public reads; filters/DTO gaps remain |
| `/api` | `contact-us` (POST), `email-subscriber` (POST) | Baseline writes |
| `/api/customers` | `register`, `login-customer`, `social-register-auth`, `social-login`, `me`, `logout`, `change-password` | Baseline; Google/existing JWT integration unverified |
| `/api/customers` | `get-province`, `get-city`, `get-districts`, `get-subdistrict`, `get-postal-code`, `create-address`, `get-addresses`, `delete-address` | Baseline locations/addresses |
| `/api/customers` | `product`, `project`, `project/list`, `customer-data/{id}`, `contact-us` (POST) | Partial legacy compatibility |

Every row above is a list of *implemented route groups*, **not a passed compatibility certificate**. Current endpoint behavior is not guaranteed identical to Laravel in every status/body edge case.
