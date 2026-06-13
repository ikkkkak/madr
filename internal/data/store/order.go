package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func createOrder(ctx context.Context, q *db.DB, o *db.Order) (*db.Order, error) {
	err := q.Pool.QueryRow(ctx, `INSERT INTO orders (user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, COALESCE($16, '{}'::jsonb), $17, $18, $19)
		RETURNING id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at`,
		o.UserID, o.OrderNumber, o.TrackingCode, o.Status, o.TotalCents, o.ShippingFeeCents, o.TaxCents, o.DiscountCents, o.DiscountCode, o.Currency, o.PaymentMethod, o.PaymentStatus, o.PaymentMethodID, o.PaymentProofURL, o.DeliveryProviderID, o.DeliveryMetadata, o.ShippingCity, o.ShippingAddressLine1, o.ShippingAddressLine2).Scan(
		&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.DiscountCode, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentMethodID, &o.PaymentProofURL, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	if err != nil && isUndefinedColumn(err) {
		// Backward compatible path: DB not migrated yet.
		err = q.Pool.QueryRow(ctx, `INSERT INTO orders (user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, COALESCE($15, '{}'::jsonb), $16, $17, $18)
			RETURNING id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at`,
			o.UserID, o.OrderNumber, o.TrackingCode, o.Status, o.TotalCents, o.ShippingFeeCents, o.TaxCents, o.DiscountCents, o.Currency, o.PaymentMethod, o.PaymentStatus, o.PaymentMethodID, o.PaymentProofURL, o.DeliveryProviderID, o.DeliveryMetadata, o.ShippingCity, o.ShippingAddressLine1, o.ShippingAddressLine2).Scan(
			&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentMethodID, &o.PaymentProofURL, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	}
	return o, err
}

func getOrderByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.Order, error) {
	var o db.Order
	err := q.Pool.QueryRow(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE id = $1`, id).Scan(
		&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.DiscountCode, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentMethodID, &o.PaymentProofURL, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	if err != nil && isUndefinedColumn(err) {
		err = q.Pool.QueryRow(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE id = $1`, id).Scan(
			&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentMethodID, &o.PaymentProofURL, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	}
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &o, err
}

func getOrderByUserID(ctx context.Context, q *db.DB, orderID, userID uuid.UUID) (*db.Order, error) {
	var o db.Order
	err := q.Pool.QueryRow(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE id = $1 AND user_id = $2`, orderID, userID).Scan(
		&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.DiscountCode, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentMethodID, &o.PaymentProofURL, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	if err != nil && isUndefinedColumn(err) {
		err = q.Pool.QueryRow(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE id = $1 AND user_id = $2`, orderID, userID).Scan(
			&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentMethodID, &o.PaymentProofURL, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	}
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &o, err
}

func getOrderByTrackingCode(ctx context.Context, q *db.DB, trackingCode string) (*db.Order, error) {
	var o db.Order
	err := q.Pool.QueryRow(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE tracking_code = $1`, trackingCode).Scan(
		&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.DiscountCode, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentMethodID, &o.PaymentProofURL, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	if err != nil && isUndefinedColumn(err) {
		err = q.Pool.QueryRow(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, payment_method_id, payment_proof_url, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE tracking_code = $1`, trackingCode).Scan(
			&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentMethodID, &o.PaymentProofURL, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	}
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &o, err
}

func listOrdersByUserID(ctx context.Context, q *db.DB, userID uuid.UUID, limit, offset int32) ([]db.Order, error) {
	legacy := false
	rows, err := q.Pool.Query(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil && isUndefinedColumn(err) {
		legacy = true
		rows, err = q.Pool.Query(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.Order
	for rows.Next() {
		var o db.Order
		if legacy {
			if err := rows.Scan(&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.DiscountCode, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt); err != nil {
				return nil, err
			}
		}
		list = append(list, o)
	}
	return list, rows.Err()
}

func listOrdersAdmin(ctx context.Context, q *db.DB, status *string, limit, offset int32) ([]db.Order, error) {
	var rows pgx.Rows
	var err error
	legacy := false
	if status != nil && *status != "" {
		rows, err = q.Pool.Query(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE status = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, *status, limit, offset)
	} else {
		rows, err = q.Pool.Query(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	}
	if err != nil && isUndefinedColumn(err) {
		legacy = true
		if status != nil && *status != "" {
			rows, err = q.Pool.Query(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders WHERE status = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, *status, limit, offset)
		} else {
			rows, err = q.Pool.Query(ctx, `SELECT id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at FROM orders ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
		}
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.Order
	for rows.Next() {
		var o db.Order
		if legacy {
			if err := rows.Scan(&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.DiscountCode, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt); err != nil {
				return nil, err
			}
		}
		list = append(list, o)
	}
	return list, rows.Err()
}

func updateOrderStatus(ctx context.Context, q *db.DB, orderID uuid.UUID, status string) (*db.Order, error) {
	var o db.Order
	err := q.Pool.QueryRow(ctx, `UPDATE orders SET status = $2, updated_at = now() WHERE id = $1 RETURNING id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at`, orderID, status).Scan(
		&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.DiscountCode, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	if err != nil && isUndefinedColumn(err) {
		err = q.Pool.QueryRow(ctx, `UPDATE orders SET status = $2, updated_at = now() WHERE id = $1 RETURNING id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at`, orderID, status).Scan(
			&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	}
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &o, err
}

func updateOrderDeliveryMetadata(ctx context.Context, q *db.DB, orderID uuid.UUID, metadataJSON []byte) (*db.Order, error) {
	var o db.Order
	err := q.Pool.QueryRow(ctx, `UPDATE orders SET delivery_metadata = delivery_metadata || $2::jsonb, updated_at = now() WHERE id = $1 RETURNING id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, discount_code, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at`, orderID, metadataJSON).Scan(
		&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.DiscountCode, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	if err != nil && isUndefinedColumn(err) {
		err = q.Pool.QueryRow(ctx, `UPDATE orders SET delivery_metadata = delivery_metadata || $2::jsonb, updated_at = now() WHERE id = $1 RETURNING id, user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2, created_at, updated_at`, orderID, metadataJSON).Scan(
			&o.ID, &o.UserID, &o.OrderNumber, &o.TrackingCode, &o.Status, &o.TotalCents, &o.ShippingFeeCents, &o.TaxCents, &o.DiscountCents, &o.Currency, &o.PaymentMethod, &o.PaymentStatus, &o.DeliveryProviderID, &o.DeliveryMetadata, &o.ShippingCity, &o.ShippingAddressLine1, &o.ShippingAddressLine2, &o.CreatedAt, &o.UpdatedAt)
	}
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &o, err
}

func createOrderItem(ctx context.Context, q *db.DB, orderID, productVariantID uuid.UUID, quantity, unitPriceCents int32, engravingID, giftOptionID *uuid.UUID, metadata []byte) (*db.OrderItem, error) {
	if metadata == nil {
		metadata = []byte("{}")
	}
	var i db.OrderItem
	err := q.Pool.QueryRow(ctx, `INSERT INTO order_items (order_id, product_variant_id, quantity, unit_price_cents, engraving_id, gift_option_id, metadata) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, order_id, product_variant_id, quantity, unit_price_cents, engraving_id, gift_option_id, metadata, created_at`,
		orderID, productVariantID, quantity, unitPriceCents, engravingID, giftOptionID, metadata).Scan(&i.ID, &i.OrderID, &i.ProductVariantID, &i.Quantity, &i.UnitPriceCents, &i.EngravingID, &i.GiftOptionID, &i.Metadata, &i.CreatedAt)
	return &i, err
}

func createEngravingRequest(ctx context.Context, q *db.DB, orderItemID *uuid.UUID, text string, font *string, charLimit *int32) (*db.EngravingRequest, error) {
	var e db.EngravingRequest
	err := q.Pool.QueryRow(ctx, `INSERT INTO engraving_requests (order_item_id, text, font, char_limit, status) VALUES ($1, $2, $3, $4, 'pending') RETURNING id, order_item_id, text, font, char_limit, status, created_at`,
		orderItemID, text, font, charLimit).Scan(&e.ID, &e.OrderItemID, &e.Text, &e.Font, &e.CharLimit, &e.Status, &e.CreatedAt)
	return &e, err
}

func getEngravingRequestByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.EngravingRequest, error) {
	var e db.EngravingRequest
	err := q.Pool.QueryRow(ctx, `SELECT id, order_item_id, text, font, char_limit, status, created_at FROM engraving_requests WHERE id = $1`, id).Scan(
		&e.ID, &e.OrderItemID, &e.Text, &e.Font, &e.CharLimit, &e.Status, &e.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &e, err
}

func createOrderEvent(ctx context.Context, q *db.DB, orderID uuid.UUID, eventType string, actorID *uuid.UUID, metadata []byte) error {
	if metadata == nil {
		metadata = []byte("{}")
	}
	_, err := q.Pool.Exec(ctx, `INSERT INTO order_events (order_id, type, actor_id, metadata) VALUES ($1, $2, $3, $4)`, orderID, eventType, actorID, metadata)
	return err
}

func listOrderItems(ctx context.Context, q *db.DB, orderID uuid.UUID) ([]db.OrderItem, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, order_id, product_variant_id, quantity, unit_price_cents, engraving_id, gift_option_id, metadata, created_at FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.OrderItem
	for rows.Next() {
		var i db.OrderItem
		if err := rows.Scan(&i.ID, &i.OrderID, &i.ProductVariantID, &i.Quantity, &i.UnitPriceCents, &i.EngravingID, &i.GiftOptionID, &i.Metadata, &i.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, i)
	}
	return list, rows.Err()
}

func listOrderEvents(ctx context.Context, q *db.DB, orderID uuid.UUID) ([]db.OrderEvent, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, order_id, type, actor_id, metadata, created_at FROM order_events WHERE order_id = $1 ORDER BY created_at ASC`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.OrderEvent
	for rows.Next() {
		var e db.OrderEvent
		if err := rows.Scan(&e.ID, &e.OrderID, &e.Type, &e.ActorID, &e.Metadata, &e.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}
