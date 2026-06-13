package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func listOurStorySections(ctx context.Context, q *db.DB) ([]db.OurStorySection, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, title_en, title_fr, title_ar, subtitle_en, subtitle_fr, subtitle_ar,
  description_en, description_fr, description_ar, banner_image, video_url, "order", created_at, updated_at
FROM our_story_sections ORDER BY "order", created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.OurStorySection
	for rows.Next() {
		var s db.OurStorySection
		if err := rows.Scan(&s.ID, &s.TitleEn, &s.TitleFr, &s.TitleAr, &s.SubtitleEn, &s.SubtitleFr, &s.SubtitleAr,
			&s.DescriptionEn, &s.DescriptionFr, &s.DescriptionAr, &s.BannerImage, &s.VideoURL, &s.Order, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func getOurStorySectionByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.OurStorySection, error) {
	var s db.OurStorySection
	err := q.Pool.QueryRow(ctx, `SELECT id, title_en, title_fr, title_ar, subtitle_en, subtitle_fr, subtitle_ar,
  description_en, description_fr, description_ar, banner_image, video_url, "order", created_at, updated_at
FROM our_story_sections WHERE id = $1`, id).Scan(&s.ID, &s.TitleEn, &s.TitleFr, &s.TitleAr, &s.SubtitleEn, &s.SubtitleFr, &s.SubtitleAr,
		&s.DescriptionEn, &s.DescriptionFr, &s.DescriptionAr, &s.BannerImage, &s.VideoURL, &s.Order, &s.CreatedAt, &s.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &s, err
}

func createOurStorySection(ctx context.Context, q *db.DB, s *db.OurStorySection) (*db.OurStorySection, error) {
	var out db.OurStorySection
	err := q.Pool.QueryRow(ctx, `INSERT INTO our_story_sections
  (title_en, title_fr, title_ar, subtitle_en, subtitle_fr, subtitle_ar, description_en, description_fr, description_ar, banner_image, video_url, "order")
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, title_en, title_fr, title_ar, subtitle_en, subtitle_fr, subtitle_ar, description_en, description_fr, description_ar, banner_image, video_url, "order", created_at, updated_at`,
		s.TitleEn, s.TitleFr, s.TitleAr, s.SubtitleEn, s.SubtitleFr, s.SubtitleAr,
		s.DescriptionEn, s.DescriptionFr, s.DescriptionAr, s.BannerImage, s.VideoURL, s.Order).
		Scan(&out.ID, &out.TitleEn, &out.TitleFr, &out.TitleAr, &out.SubtitleEn, &out.SubtitleFr, &out.SubtitleAr,
			&out.DescriptionEn, &out.DescriptionFr, &out.DescriptionAr, &out.BannerImage, &out.VideoURL, &out.Order, &out.CreatedAt, &out.UpdatedAt)
	return &out, err
}

func updateOurStorySection(ctx context.Context, q *db.DB, s *db.OurStorySection) (*db.OurStorySection, error) {
	var out db.OurStorySection
	err := q.Pool.QueryRow(ctx, `UPDATE our_story_sections SET
  title_en = COALESCE($2, title_en), title_fr = COALESCE($3, title_fr), title_ar = COALESCE($4, title_ar),
  subtitle_en = COALESCE($5, subtitle_en), subtitle_fr = COALESCE($6, subtitle_fr), subtitle_ar = COALESCE($7, subtitle_ar),
  description_en = COALESCE($8, description_en), description_fr = COALESCE($9, description_fr), description_ar = COALESCE($10, description_ar),
  banner_image = COALESCE($11, banner_image), video_url = COALESCE($12, video_url), "order" = COALESCE(NULLIF($13, 0), "order")
WHERE id = $1
RETURNING id, title_en, title_fr, title_ar, subtitle_en, subtitle_fr, subtitle_ar, description_en, description_fr, description_ar, banner_image, video_url, "order", created_at, updated_at`,
		s.ID, s.TitleEn, s.TitleFr, s.TitleAr, s.SubtitleEn, s.SubtitleFr, s.SubtitleAr,
		s.DescriptionEn, s.DescriptionFr, s.DescriptionAr, s.BannerImage, s.VideoURL, s.Order).
		Scan(&out.ID, &out.TitleEn, &out.TitleFr, &out.TitleAr, &out.SubtitleEn, &out.SubtitleFr, &out.SubtitleAr,
			&out.DescriptionEn, &out.DescriptionFr, &out.DescriptionAr, &out.BannerImage, &out.VideoURL, &out.Order, &out.CreatedAt, &out.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &out, err
}

func deleteOurStorySection(ctx context.Context, q *db.DB, id uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM our_story_sections WHERE id = $1`, id)
	return err
}
