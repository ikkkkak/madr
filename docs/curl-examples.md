# cURL examples for Maison Adrar API

Base URL: `http://localhost:8080`

## Health

```bash
curl -s http://localhost:8080/health
```

## Auth

### Register

```bash
curl -s -X POST http://localhost:8080/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Login

```bash
curl -s -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

Save the `access_token` from the response as `TOKEN` for the next requests.

### Refresh

```bash
curl -s -X POST http://localhost:8080/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"YOUR_REFRESH_TOKEN"}'
```

## Products (public)

### List products

```bash
curl -s "http://localhost:8080/v1/products?limit=10&offset=0"
```

### Get product by slug

```bash
curl -s http://localhost:8080/v1/products/my-perfume-slug
```

## Cart (requires JWT)

```bash
TOKEN="your_access_token_here"
```

### Get cart

```bash
curl -s http://localhost:8080/v1/cart \
  -H "Authorization: Bearer $TOKEN"
```

### Add item

```bash
curl -s -X POST http://localhost:8080/v1/cart/items \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"product_variant_id":"VARIANT_UUID","quantity":2,"engraving_text":"Happy Birthday"}'
```

### Update item

```bash
curl -s -X PUT "http://localhost:8080/v1/cart/items/CART_ITEM_UUID" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"quantity":1}'
```

### Remove item

```bash
curl -s -X DELETE "http://localhost:8080/v1/cart/items/CART_ITEM_UUID" \
  -H "Authorization: Bearer $TOKEN"
```

## Checkout (requires JWT)

```bash
curl -s -X POST http://localhost:8080/v1/checkout \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "shipping_city":"Tevragh-Zeina",
    "shipping_address_line1":"123 Main St",
    "shipping_address_line2":"Apt 4",
    "discount_code":"PROMO20",
    "payment_method":"mock"
  }'
```

Response includes `order` and `payment_intent` (mock provider).

## Orders (requires JWT)

### List orders

```bash
curl -s "http://localhost:8080/v1/orders?limit=20&offset=0" \
  -H "Authorization: Bearer $TOKEN"
```

### Get order

```bash
curl -s "http://localhost:8080/v1/orders/ORDER_UUID" \
  -H "Authorization: Bearer $TOKEN"
```

### Upload ticket (user)

```bash
curl -s -X POST "http://localhost:8080/v1/orders/ORDER_UUID/ticket" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"ticket_url":"https://cdn.example.com/ticket.jpg"}'
```

## Admin (requires JWT with admin or fulfillment role)

Use an access token for a user with role `admin` or `fulfillment`.

### List orders

```bash
curl -s "http://localhost:8080/v1/admin/orders?status=pending_payment&limit=50" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

### Validate order

```bash
curl -s -X PUT "http://localhost:8080/v1/admin/orders/ORDER_UUID/validate" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

### Upload ticket (admin)

```bash
curl -s -X POST "http://localhost:8080/v1/admin/orders/ORDER_UUID/ticket" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"ticket_url":"https://cdn.example.com/ticket.jpg"}'
```

### Create product

```bash
curl -s -X POST http://localhost:8080/v1/admin/products \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name":"Eau de Parfum Rose",
    "slug":"eau-de-parfum-rose",
    "base_price_cents":25000,
    "currency":"MRU",
    "gravure_enabled":true,
    "is_active":true
  }'
```

### Create discount code (24h promo)

```bash
curl -s -X POST http://localhost:8080/v1/admin/discounts \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "code":"PROMO24",
    "type":"percentage",
    "value":20,
    "min_order_cents":10000,
    "max_uses":100,
    "valid_from":"2025-03-08T00:00:00Z",
    "valid_to":"2025-03-09T00:00:00Z"
  }'
```
