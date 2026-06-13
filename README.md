# Maison Adrar API

Production backend for the Maison Adrar perfume mobile app (iOS & Android). Go REST API with PostgreSQL, Redis, and S3-compatible storage.

## Features

- **Products**: Perfumes, coffrets, room/furniture sprays, body & hair mists, eau de parfum, eau de toilette, bakharat. Variants and ingredients (name, image_url, color_hex). Engraving support per product.
- **Cart & Checkout**: Cart with engraving metadata; checkout creates order and returns payment intent.
- **Shipping**: Free shipping ≥ 5000 MRU; Tevragh-Zeina/Dar Naim 100 MRU; Sebkha 150 MRU; Nouadhibou 100 MRU via 1er Classe (ticket upload required).
- **Discounts**: Codes with time and usage limits (e.g. 24h promos).
- **Payments**: Mock provider in MVP; adapters for Bankily, Sedad, Masrvi, Click, BimBank (to be integrated).
- **Auth**: JWT access + refresh tokens; email/phone; OTP placeholder for phone.
- **Admin**: Product management, discounts, orders (validate, upload ticket), banners.

## Environment variables

| Variable | Description | Default |
|----------|-------------|---------|
| `ENV` | Environment (development/production) | development |
| `HTTP_PORT` | Server port | 8080 |
| `DATABASE_URL` | PostgreSQL DSN | postgres://postgres:postgres@localhost:5432/maisonadrar?sslmode=disable |
| `REDIS_URL` | Redis DSN | redis://localhost:6379/0 |
| `JWT_SECRET` | Secret for JWT signing | change-me-in-production |
| `JWT_ACCESS_TTL` | Access token TTL (e.g. 15m) | 15m |
| `JWT_REFRESH_TTL` | Refresh token TTL (e.g. 168h) | 168h |
| `FREE_SHIPPING_THRESHOLD_CENTS` | Cart total for free shipping (cents) | 500000 |
| `S3_BUCKET` | S3-compatible bucket | - |
| `S3_REGION` | S3 region | us-east-1 |
| `S3_ENDPOINT` | S3 endpoint (for MinIO/Spaces) | - |
| `S3_ACCESS_KEY` | S3 access key | - |
| `S3_SECRET_KEY` | S3 secret key | - |
| `CDN_BASE_URL` | CDN base for images | - |
| `CLOUDINARY_CLOUD_NAME` | Cloudinary cloud name | - |
| `CLOUDINARY_API_KEY` | Cloudinary API key | - |
| `CLOUDINARY_API_SECRET` | Cloudinary API secret | - |
| `CLOUDINARY_FOLDER` | Default Cloudinary folder for uploads | maison-adrar |

**Never commit secrets.** Use Vault or CI/CD secrets in production.

## Local development

### Prerequisites

- Go 1.22+
- PostgreSQL 14+
- Redis (optional for MVP)
- [sqlc](https://sqlc.dev/) (optional; generated code is committed)

### Database

```bash
# Create DB
createdb maisonadrar

# Run migrations (from repo root; uses DATABASE_URL)
cd maison-adrar-server
set DATABASE_URL=postgres://USER:PASS@localhost:5432/DBNAME?sslmode=disable
go run ./cmd/maisonadrar-migrate
```

Migrations must run as the **same PostgreSQL role that owns the tables** (usually the user who created the DB or ran the first migrations). If you see `must be owner of table ...` (SQLSTATE `42501`), fix ownership once (connect as `postgres` or another superuser):

```sql
-- Replace maisonadrar with your app role from DATABASE_URL
ALTER DATABASE your_db_name OWNER TO maisonadrar;
ALTER SCHEMA public OWNER TO maisonadrar;
-- Reassign all tables/sequences in public to the migrate user:
REASSIGN OWNED BY postgres TO maisonadrar;  -- if old owner was postgres
-- Or per-table: ALTER TABLE our_story_sections OWNER TO maisonadrar;
```

Then run `go run ./cmd/maisonadrar-migrate` again.

### Run API

```bash
cd maison-adrar-server
go mod tidy
go run ./cmd/maisonadrar-api
```

Server listens on `:8080`. Health: `GET http://localhost:8080/health`.

### Cloudinary direct uploads

If `CLOUDINARY_*` env vars are set, the API exposes:

- `POST /v1/uploads` → returns a short-lived Cloudinary upload signature:

```json
{
  "cloud_name": "your_cloud",
  "api_key": "abc123",
  "timestamp": 1710000000,
  "folder": "maison-adrar",
  "signature": "sha1hex...",
  "upload_url": "https://api.cloudinary.com/v1_1/your_cloud/image/upload"
}
```

Mobile / admin apps then upload directly to Cloudinary:

```bash
curl -X POST \"https://api.cloudinary.com/v1_1/your_cloud/image/upload\" \\
  -F file=@image.jpg \\
  -F api_key=API_KEY \\
  -F timestamp=TIMESTAMP \\
  -F folder=maison-adrar \\
  -F signature=SIGNATURE
```

Store the returned `secure_url` in `image_url` columns (e.g. `product_images.url`, `ingredients.image_url`, `orders.delivery_metadata.ticket_url`).

### Generate sqlc (optional)

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate
```

### Tests

```bash
go test ./internal/biz/...
```

## Production deploy

### Docker

```bash
docker build -t maisonadrar-api .
docker run -p 8080:8080 -e DATABASE_URL=... -e JWT_SECRET=... maisonadrar-api
```

### Kubernetes (Helm)

See `deploy/helm/maison-adrar-api/`. Install:

```bash
helm install maison-adrar deploy/helm/maison-adrar-api/ -f my-values.yaml
```

Set `config.jwtSecret`, `config.databaseUrl`, etc. via values or secrets.

### Migrations

Run before deploy (same `DATABASE_URL` as the API):

```bash
go run ./cmd/maisonadrar-migrate
```

If a migration was partially applied, fix the DB (see **Database** → ownership above) or adjust `schema_migrations` only when you know what you’re doing.

## API overview

- **Auth**: `POST /v1/auth/register`, `POST /v1/auth/login`, `POST /v1/auth/refresh`, `POST /v1/auth/otp/request`, `POST /v1/auth/otp/verify`
- **Products**: `GET /v1/products`, `GET /v1/products/:slug`
- **Cart** (JWT): `GET /v1/cart`, `POST /v1/cart/items`, `PUT /v1/cart/items/:id`, `DELETE /v1/cart/items/:id`
- **Checkout** (JWT): `POST /v1/checkout` → returns `order` + `payment_intent` (mock)
- **Orders** (JWT): `GET /v1/orders`, `GET /v1/orders/:id`, `POST /v1/orders/:id/ticket`
- **Admin** (JWT + admin/fulfillment role): `GET /v1/admin/orders`, `PUT /v1/admin/orders/:id/validate`, `POST /v1/admin/orders/:id/ticket`, `POST /v1/admin/products`, `POST /v1/admin/discounts`

See `openapi.yaml` and `docs/postman-collection.json` (or curl examples in `docs/curl-examples.md`) for details.

## Admin dashboard

Minimal Next.js admin UI in `admin-dashboard/`:

```bash
cd admin-dashboard
npm install
npm run dev
```

Open http://localhost:3001. Login with a user that has `admin` or `fulfillment` role. To grant admin access to an existing user, run: `UPDATE users SET role_id = (SELECT id FROM roles WHERE name = 'admin') WHERE email = 'your@email.com';`

## MVP branch

The MVP includes: API + migrations + minimal admin UI that can create products, apply a discount, and run checkout with the mocked payment integration. Real Bankily/Sedad/Masrvi/Click/BimBank adapters can be added in follow-up branches.

## License

Proprietary.
"# madr" 
