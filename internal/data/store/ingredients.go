package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func listIngredients(ctx context.Context, q *db.DB) ([]db.Ingredient, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, name, image_url, color_hex, description, created_at, updated_at FROM ingredients ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.Ingredient
	for rows.Next() {
		var i db.Ingredient
		if err := rows.Scan(&i.ID, &i.Name, &i.ImageURL, &i.ColorHex, &i.Description, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, i)
	}
	return list, rows.Err()
}

func createIngredient(ctx context.Context, q *db.DB, name string, imageURL, colorHex, description *string) (*db.Ingredient, error) {
	var i db.Ingredient
	err := q.Pool.QueryRow(ctx, `INSERT INTO ingredients (name, image_url, color_hex, description) VALUES ($1, $2, $3, $4) RETURNING id, name, image_url, color_hex, description, created_at, updated_at`,
		name, imageURL, colorHex, description).Scan(&i.ID, &i.Name, &i.ImageURL, &i.ColorHex, &i.Description, &i.CreatedAt, &i.UpdatedAt)
	return &i, err
}

func getIngredientByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.Ingredient, error) {
	var i db.Ingredient
	err := q.Pool.QueryRow(ctx, `SELECT id, name, image_url, color_hex, description, created_at, updated_at FROM ingredients WHERE id = $1`, id).Scan(
		&i.ID, &i.Name, &i.ImageURL, &i.ColorHex, &i.Description, &i.CreatedAt, &i.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &i, err
}

func listProductIngredients(ctx context.Context, q *db.DB, productID uuid.UUID) ([]db.ProductIngredient, error) {
	rows, err := q.Pool.Query(ctx, `SELECT product_id, ingredient_id, percent, note FROM product_ingredients WHERE product_id = $1`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.ProductIngredient
	for rows.Next() {
		var pi db.ProductIngredient
		if err := rows.Scan(&pi.ProductID, &pi.IngredientID, &pi.Percent, &pi.Note); err != nil {
			return nil, err
		}
		list = append(list, pi)
	}
	return list, rows.Err()
}

// listProductIngredientsWithDetails joins product_ingredients with ingredients on ingredient_id (single query).
func listProductIngredientsWithDetails(ctx context.Context, q *db.DB, productID uuid.UUID) ([]db.ProductIngredientWithDetails, error) {
	rows, err := q.Pool.Query(ctx, `
		SELECT pi.ingredient_id, COALESCE(i.name, ''), i.image_url, i.color_hex, i.description, pi.percent, pi.note
		FROM product_ingredients pi
		LEFT JOIN ingredients i ON i.id = pi.ingredient_id
		WHERE pi.product_id = $1
		ORDER BY pi.ingredient_id`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.ProductIngredientWithDetails
	for rows.Next() {
		var r db.ProductIngredientWithDetails
		if err := rows.Scan(&r.IngredientID, &r.IngredientName, &r.ImageURL, &r.ColorHex, &r.Description, &r.Percent, &r.Note); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func setProductIngredient(ctx context.Context, q *db.DB, productID, ingredientID uuid.UUID, percent *float64, note *string) error {
	_, err := q.Pool.Exec(ctx, `INSERT INTO product_ingredients (product_id, ingredient_id, percent, note) VALUES ($1, $2, $3, $4)
ON CONFLICT (product_id, ingredient_id) DO UPDATE SET percent = EXCLUDED.percent, note = EXCLUDED.note`,
		productID, ingredientID, percent, note)
	return err
}

func deleteProductIngredientsByProductID(ctx context.Context, q *db.DB, productID uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM product_ingredients WHERE product_id = $1`, productID)
	return err
}
