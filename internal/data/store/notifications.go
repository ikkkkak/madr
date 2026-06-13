package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func upsertNotificationSubscription(
	ctx context.Context,
	q *db.DB,
	params UpsertNotificationSubscriptionParams,
) (*db.NotificationSubscription, error) {
	var ns db.NotificationSubscription
	err := q.Pool.QueryRow(ctx, `
INSERT INTO notification_subscriptions (
  user_id, phone_number, push_token, device_info, platform, is_active, metadata_json
) VALUES ($1, $2, $3, $4, $5, true, COALESCE($6, '{}'::jsonb))
ON CONFLICT (push_token) DO UPDATE
SET user_id       = COALESCE(EXCLUDED.user_id, notification_subscriptions.user_id),
    phone_number  = COALESCE(EXCLUDED.phone_number, notification_subscriptions.phone_number),
    device_info   = EXCLUDED.device_info,
    platform      = EXCLUDED.platform,
    metadata_json = EXCLUDED.metadata_json,
    is_active     = true,
    updated_at    = now()
RETURNING id, user_id, phone_number, push_token, device_info, platform, is_active, metadata_json, created_at, updated_at
`, params.UserID, params.PhoneNumber, params.PushToken, params.DeviceInfo, params.Platform, params.MetadataJSON).Scan(
		&ns.ID,
		&ns.UserID,
		&ns.PhoneNumber,
		&ns.PushToken,
		&ns.DeviceInfo,
		&ns.Platform,
		&ns.IsActive,
		&ns.MetadataJson,
		&ns.CreatedAt,
		&ns.UpdatedAt,
	)
	return &ns, err
}

type UpsertNotificationSubscriptionParams struct {
	UserID      *uuid.UUID
	PhoneNumber *string
	PushToken   string
	DeviceInfo  *string
	Platform    string
	MetadataJSON []byte
}

func listActiveSubscriptionsByUserID(ctx context.Context, q *db.DB, userID uuid.UUID) ([]db.NotificationSubscription, error) {
	rows, err := q.Pool.Query(ctx, `
SELECT id, user_id, phone_number, push_token, device_info, platform, is_active, metadata_json, created_at, updated_at
FROM notification_subscriptions
WHERE user_id = $1 AND is_active = true
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.NotificationSubscription
	for rows.Next() {
		var ns db.NotificationSubscription
		if err := rows.Scan(
			&ns.ID,
			&ns.UserID,
			&ns.PhoneNumber,
			&ns.PushToken,
			&ns.DeviceInfo,
			&ns.Platform,
			&ns.IsActive,
			&ns.MetadataJson,
			&ns.CreatedAt,
			&ns.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, ns)
	}
	return list, rows.Err()
}

func hasActiveSubscriptionByToken(ctx context.Context, q *db.DB, token string) (bool, error) {
	var exists bool
	err := q.Pool.QueryRow(ctx, `
SELECT EXISTS(
  SELECT 1 FROM notification_subscriptions
  WHERE push_token = $1 AND is_active = true
)`, token).Scan(&exists)
	return exists, err
}

func hasActiveSubscriptionByUserAndToken(ctx context.Context, q *db.DB, userID uuid.UUID, token string) (bool, error) {
	var exists bool
	err := q.Pool.QueryRow(ctx, `
SELECT EXISTS(
  SELECT 1 FROM notification_subscriptions
  WHERE push_token = $1 AND user_id = $2 AND is_active = true
)`, token, userID).Scan(&exists)
	return exists, err
}

func hasActiveSubscriptionByUserID(ctx context.Context, q *db.DB, userID uuid.UUID) (bool, error) {
	var exists bool
	err := q.Pool.QueryRow(ctx, `
SELECT EXISTS(
  SELECT 1 FROM notification_subscriptions
  WHERE user_id = $1 AND is_active = true
)`, userID).Scan(&exists)
	return exists, err
}

func createNotificationRecord(
	ctx context.Context,
	q *db.DB,
	n *db.Notification,
) (*db.Notification, error) {
	err := q.Pool.QueryRow(ctx, `
INSERT INTO notifications (
  user_id, subscription_id, push_token, title, message, type, data_payload_json, status
) VALUES ($1, $2, $3, $4, $5, $6, COALESCE($7, '{}'::jsonb), $8)
RETURNING id, user_id, subscription_id, push_token, title, message, type, data_payload_json, status, error_message, created_at, sent_at
`, n.UserID, n.SubscriptionID, n.PushToken, n.Title, n.Message, n.Type, n.DataPayloadJson, n.Status).Scan(
		&n.ID,
		&n.UserID,
		&n.SubscriptionID,
		&n.PushToken,
		&n.Title,
		&n.Message,
		&n.Type,
		&n.DataPayloadJson,
		&n.Status,
		&n.ErrorMessage,
		&n.CreatedAt,
		&n.SentAt,
	)
	return n, err
}

func markNotificationSent(ctx context.Context, q *db.DB, id uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `
UPDATE notifications
SET status = 'sent', sent_at = now()
WHERE id = $1
`, id)
	return err
}

func markNotificationFailed(ctx context.Context, q *db.DB, id uuid.UUID, msg string) error {
	_, err := q.Pool.Exec(ctx, `
UPDATE notifications
SET status = 'failed', error_message = $2, sent_at = now()
WHERE id = $1
`, id, msg)
	return err
}

