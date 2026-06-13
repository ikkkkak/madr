package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

// GetContentPageBySlug returns the full multi-language record for admin editing.
func (s *Store) GetContentPageBySlug(ctx context.Context, slug string) (*db.ContentPage, error) {
	var p db.ContentPage
	err := s.db.Pool.QueryRow(ctx, `
SELECT slug, title_en, title_fr, title_ar, body_en, body_fr, body_ar, updated_at
FROM content_pages
WHERE slug = $1
`, slug).Scan(
		&p.Slug,
		&p.TitleEn,
		&p.TitleFr,
		&p.TitleAr,
		&p.BodyEn,
		&p.BodyFr,
		&p.BodyAr,
		&p.UpdatedAt,
	)
	if err == nil {
		return &p, nil
	}
	if errors.Is(err, pgx.ErrNoRows) || err == sql.ErrNoRows {
		return nil, nil
	}
	return nil, err
}

// UpsertContentPage updates/creates a page.
func (s *Store) UpsertContentPage(ctx context.Context, slug string, titleEn, titleFr, titleAr, bodyEn, bodyFr, bodyAr *string) (*db.ContentPage, error) {
	var p db.ContentPage
	err := s.db.Pool.QueryRow(ctx, `
INSERT INTO content_pages (slug, title_en, title_fr, title_ar, body_en, body_fr, body_ar)
VALUES ($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT (slug) DO UPDATE SET
  title_en = EXCLUDED.title_en,
  title_fr = EXCLUDED.title_fr,
  title_ar = EXCLUDED.title_ar,
  body_en = EXCLUDED.body_en,
  body_fr = EXCLUDED.body_fr,
  body_ar = EXCLUDED.body_ar
RETURNING slug, title_en, title_fr, title_ar, body_en, body_fr, body_ar, updated_at
`, slug, titleEn, titleFr, titleAr, bodyEn, bodyFr, bodyAr).Scan(
		&p.Slug,
		&p.TitleEn,
		&p.TitleFr,
		&p.TitleAr,
		&p.BodyEn,
		&p.BodyFr,
		&p.BodyAr,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// ListFAQs returns all FAQs (admin: include inactive; public handler can filter).
func (s *Store) ListFAQs(ctx context.Context, includeInactive bool) ([]db.FAQ, error) {
	rows, err := s.db.Pool.Query(ctx, `
SELECT id, "order", is_active, question_en, question_fr, question_ar, answer_en, answer_fr, answer_ar, created_at, updated_at
FROM faqs
WHERE ($1::boolean = true) OR (is_active = true)
ORDER BY "order" ASC, created_at ASC
`, includeInactive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []db.FAQ
	for rows.Next() {
		var f db.FAQ
		if err := rows.Scan(
			&f.ID,
			&f.Order,
			&f.IsActive,
			&f.QuestionEn,
			&f.QuestionFr,
			&f.QuestionAr,
			&f.AnswerEn,
			&f.AnswerFr,
			&f.AnswerAr,
			&f.CreatedAt,
			&f.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

func (s *Store) CreateFAQ(ctx context.Context, order int32, isActive bool, qEn, qFr, qAr, aEn, aFr, aAr *string) (*db.FAQ, error) {
	var f db.FAQ
	err := s.db.Pool.QueryRow(ctx, `
INSERT INTO faqs ("order", is_active, question_en, question_fr, question_ar, answer_en, answer_fr, answer_ar)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
RETURNING id, "order", is_active, question_en, question_fr, question_ar, answer_en, answer_fr, answer_ar, created_at, updated_at
`, order, isActive, qEn, qFr, qAr, aEn, aFr, aAr).Scan(
		&f.ID,
		&f.Order,
		&f.IsActive,
		&f.QuestionEn,
		&f.QuestionFr,
		&f.QuestionAr,
		&f.AnswerEn,
		&f.AnswerFr,
		&f.AnswerAr,
		&f.CreatedAt,
		&f.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *Store) UpdateFAQ(ctx context.Context, id uuid.UUID, order int32, isActive bool, qEn, qFr, qAr, aEn, aFr, aAr *string) (*db.FAQ, error) {
	var f db.FAQ
	err := s.db.Pool.QueryRow(ctx, `
UPDATE faqs
SET "order"=$2, is_active=$3,
    question_en=$4, question_fr=$5, question_ar=$6,
    answer_en=$7, answer_fr=$8, answer_ar=$9
WHERE id=$1
RETURNING id, "order", is_active, question_en, question_fr, question_ar, answer_en, answer_fr, answer_ar, created_at, updated_at
`, id, order, isActive, qEn, qFr, qAr, aEn, aFr, aAr).Scan(
		&f.ID,
		&f.Order,
		&f.IsActive,
		&f.QuestionEn,
		&f.QuestionFr,
		&f.QuestionAr,
		&f.AnswerEn,
		&f.AnswerFr,
		&f.AnswerAr,
		&f.CreatedAt,
		&f.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *Store) DeleteFAQ(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.Pool.Exec(ctx, `DELETE FROM faqs WHERE id = $1`, id)
	return err
}

