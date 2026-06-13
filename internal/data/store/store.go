package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

type Store struct {
	db *db.DB
}

// ProductWithMainImage is used for new-drops API responses.
type ProductWithMainImage struct {
	ID                uuid.UUID  `json:"id"`
	Name              string     `json:"name"`
	NameEn            *string    `json:"name_en"`
	NameFr            *string    `json:"name_fr"`
	NameAr            *string    `json:"name_ar"`
	Description       *string    `json:"description"`
	DescriptionEn     *string    `json:"description_en"`
	DescriptionFr     *string    `json:"description_fr"`
	DescriptionAr     *string    `json:"description_ar"`
	BasePriceCents    int32      `json:"base_price_cents"`
	Currency          string     `json:"currency"`
	Gender            *string    `json:"gender"`
	MainImageURL      *string    `json:"main_image_url"`
	GravureEnabled bool `json:"gravure_enabled"`
	// GiftWrapAvailable omitted from list; use true when migration not run
	GiftWrapAvailable bool `json:"gift_wrap_available"`
}

func NewStore(database *db.DB) *Store {
	return &Store{db: database}
}

// User
func (s *Store) CreateUser(ctx context.Context, email, phone *string, passwordHash string, roleID *uuid.UUID) (*db.User, error) {
	return createUser(ctx, s.db, email, phone, passwordHash, roleID)
}

func (s *Store) GetUserByID(ctx context.Context, id uuid.UUID) (*db.User, error) {
	return getUserByID(ctx, s.db, id)
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*db.User, error) {
	return getUserByEmail(ctx, s.db, email)
}

func (s *Store) GetUserByPhone(ctx context.Context, phone string) (*db.User, error) {
	return getUserByPhone(ctx, s.db, phone)
}

const (
	appwriteSyntheticPhoneHost       = "@phone.maison-adrar.app"
	appwriteSyntheticPhoneLegacyHost = "@phone.maison-adrar.local"
)

func inferPhoneFromSyntheticEmail(email string) *string {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return nil
	}
	if strings.HasSuffix(trimmed, appwriteSyntheticPhoneLegacyHost) {
		local := strings.TrimSpace(strings.TrimSuffix(trimmed, appwriteSyntheticPhoneLegacyHost))
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, local)
		if digits == "" {
			return nil
		}
		p := "+" + digits
		return &p
	}
	if strings.HasSuffix(trimmed, appwriteSyntheticPhoneHost) {
		local := strings.TrimSpace(strings.TrimSuffix(trimmed, appwriteSyntheticPhoneHost))
		local = strings.TrimPrefix(local, "p")
		local = strings.TrimPrefix(local, "P")
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, local)
		if digits == "" {
			return nil
		}
		p := "+" + digits
		return &p
	}
	return nil
}

// GetOrCreateUserFromAppwrite links an Appwrite account to a local user row.
func (s *Store) GetOrCreateUserFromAppwrite(ctx context.Context, appwriteID string, email, phoneNumber, phone *string) (*db.User, error) {
	// Try by appwrite_user_id first.
	var existing db.User
	err := s.db.Pool.QueryRow(ctx, `
SELECT id, email, phone, password_hash, is_verified, role_id, COALESCE(notification_enabled, false), expo_push_token, metadata, created_at, updated_at, deleted_at, appwrite_user_id
FROM users
WHERE appwrite_user_id = $1 AND deleted_at IS NULL
`, appwriteID).Scan(
		&existing.ID,
		&existing.Email,
		&existing.Phone,
		&existing.PasswordHash,
		&existing.IsVerified,
		&existing.RoleID,
		&existing.NotificationEnabled,
		&existing.ExpoPushToken,
		&existing.Metadata,
		&existing.CreatedAt,
		&existing.UpdatedAt,
		&existing.DeletedAt,
		&existing.AppwriteUserID,
	)
	if err == nil {
		log.Printf("[Appwrite][SERVER] GetOrCreateUserFromAppwrite FOUND existing user_id=%s appwrite_user_id=%s", existing.ID, appwriteID)
		// If we didn't get a real phone from Appwrite (common when using synthetic email),
		// infer it from the synthetic email and persist it once.
		if existing.Phone == nil {
			var candidate *string
			if phoneNumber != nil && *phoneNumber != "" {
				candidate = phoneNumber
			} else if phone != nil && *phone != "" {
				candidate = phone
			} else if existing.Email != nil && *existing.Email != "" {
				candidate = inferPhoneFromSyntheticEmail(*existing.Email)
			} else if email != nil && *email != "" {
				candidate = inferPhoneFromSyntheticEmail(*email)
			}
			if candidate != nil && *candidate != "" {
				if _, uerr := s.db.Pool.Exec(ctx, `
UPDATE users
SET phone = $2, updated_at = now()
WHERE id = $1 AND phone IS NULL AND deleted_at IS NULL
`, existing.ID, candidate); uerr == nil {
					existing.Phone = candidate
				}
			}
		}
		return &existing, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) && err != sql.ErrNoRows {
		log.Printf("[Appwrite][SERVER] GetOrCreateUserFromAppwrite lookup err=%v appwrite_id=%s", err, appwriteID)
		return nil, err
	}
	// no rows: no existing mapping yet, check by email then create one.
	log.Printf("[Appwrite][SERVER] GetOrCreateUserFromAppwrite no existing row by appwrite_user_id — checking/creating user appwrite_id=%s email=%v phone=%v", appwriteID, email, phoneNumber)
	// No existing user linked yet: create or attach one.
	var emailVal, phoneVal *string
	if email != nil && *email != "" {
		emailVal = email
	}
	if phoneNumber != nil && *phoneNumber != "" {
		phoneVal = phoneNumber
	} else if phone != nil && *phone != "" {
		phoneVal = phone
	} else if emailVal != nil {
		phoneVal = inferPhoneFromSyntheticEmail(*emailVal)
	}

	if emailVal != nil && *emailVal != "" {
		if linked, lerr := s.linkAppwriteUserByEmail(ctx, *emailVal, appwriteID, phoneVal); lerr == nil && linked != nil {
			return linked, nil
		}
	}
	if phoneVal != nil && *phoneVal != "" {
		if linked, lerr := s.linkAppwriteUserByPhone(ctx, *phoneVal, appwriteID, emailVal); lerr == nil && linked != nil {
			return linked, nil
		}
	}

	var u db.User
	err = s.db.Pool.QueryRow(ctx, `
INSERT INTO users (email, phone, password_hash, is_verified, role_id, notification_enabled, expo_push_token, metadata, appwrite_user_id)
VALUES ($1, $2, NULL, true, NULL, false, NULL, '{}', $3)
RETURNING id, email, phone, password_hash, is_verified, role_id, COALESCE(notification_enabled, false), expo_push_token, metadata, created_at, updated_at, deleted_at, appwrite_user_id
`, emailVal, phoneVal, appwriteID).Scan(
		&u.ID,
		&u.Email,
		&u.Phone,
		&u.PasswordHash,
		&u.IsVerified,
		&u.RoleID,
		&u.NotificationEnabled,
		&u.ExpoPushToken,
		&u.Metadata,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.DeletedAt,
		&u.AppwriteUserID,
	)
	if err != nil {
		log.Printf("[Appwrite][SERVER] GetOrCreateUserFromAppwrite INSERT failed err=%v appwrite_id=%s", err, appwriteID)
		return nil, err
	}
	log.Printf("[Appwrite][SERVER] GetOrCreateUserFromAppwrite CREATED new user_id=%s appwrite_user_id=%s", u.ID, appwriteID)
	return &u, nil
}

func (s *Store) linkAppwriteUserByEmail(ctx context.Context, email, appwriteID string, phone *string) (*db.User, error) {
	u, err := getUserByEmail(ctx, s.db, email)
	if err != nil || u == nil || u.DeletedAt != nil {
		return nil, err
	}
	_, err = s.db.Pool.Exec(ctx, `
UPDATE users
SET appwrite_user_id = $2,
    phone = COALESCE(phone, $3),
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
  AND (appwrite_user_id IS NULL OR appwrite_user_id = $2)
`, u.ID, appwriteID, phone)
	if err != nil {
		return nil, err
	}
	return getUserByID(ctx, s.db, u.ID)
}

func (s *Store) linkAppwriteUserByPhone(ctx context.Context, phone, appwriteID string, email *string) (*db.User, error) {
	u, err := getUserByPhone(ctx, s.db, phone)
	if err != nil || u == nil || u.DeletedAt != nil {
		return nil, err
	}
	_, err = s.db.Pool.Exec(ctx, `
UPDATE users
SET appwrite_user_id = $2,
    email = COALESCE(email, $3),
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
  AND (appwrite_user_id IS NULL OR appwrite_user_id = $2)
`, u.ID, appwriteID, email)
	if err != nil {
		return nil, err
	}
	return getUserByID(ctx, s.db, u.ID)
}

func (s *Store) GetRoleByName(ctx context.Context, name string) (*db.Role, error) {
	return getRoleByName(ctx, s.db, name)
}

func (s *Store) GetRoleByID(ctx context.Context, id uuid.UUID) (*db.Role, error) {
	return getRoleByID(ctx, s.db, id)
}

func (s *Store) ListUsers(ctx context.Context, limit, offset int32) ([]db.User, error) {
	return listUsers(ctx, s.db, limit, offset)
}

func (s *Store) UpdateUserRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return updateUserRole(ctx, s.db, userID, roleID)
}

func (s *Store) CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt interface{}) error {
	return createRefreshToken(ctx, s.db, userID, tokenHash, expiresAt)
}

func (s *Store) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*db.RefreshToken, error) {
	return getRefreshTokenByHash(ctx, s.db, tokenHash)
}

func (s *Store) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	return revokeRefreshToken(ctx, s.db, tokenHash)
}

// User devices (for "remember this device" login suggestions)
func (s *Store) UpsertUserDevice(ctx context.Context, userID uuid.UUID, deviceID, deviceType string) error {
	_, err := s.db.Pool.Exec(ctx, `
INSERT INTO user_devices (user_id, device_id, device_type, last_seen_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (user_id, device_id)
DO UPDATE SET device_type = EXCLUDED.device_type,
              last_seen_at = now()
`, userID, deviceID, deviceType)
	return err
}

func (s *Store) GetUserPhoneByDeviceID(ctx context.Context, deviceID string) (string, error) {
	var phone sql.NullString
	err := s.db.Pool.QueryRow(ctx, `
SELECT u.phone
FROM user_devices d
JOIN users u ON u.id = d.user_id
WHERE d.device_id = $1
ORDER BY d.last_seen_at DESC
LIMIT 1
`, deviceID).Scan(&phone)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !phone.Valid {
		return "", nil
	}
	return phone.String, nil
}

// Product
func (s *Store) GetProductByID(ctx context.Context, id uuid.UUID) (*db.Product, error) {
	return getProductByID(ctx, s.db, id)
}

func (s *Store) GetProductBySlug(ctx context.Context, slug string) (*db.Product, error) {
	return getProductBySlug(ctx, s.db, slug)
}

func (s *Store) ListProducts(ctx context.Context, productTypeID *uuid.UUID, gender *string, minPrice, maxPrice *int32, query *string, limit, offset int32) ([]db.Product, error) {
	return listProducts(ctx, s.db, productTypeID, gender, minPrice, maxPrice, query, limit, offset)
}

// ListProductsWithMainImage returns filtered products with their main image URL for public listing/search.
func (s *Store) ListProductsWithMainImage(
	ctx context.Context,
	productTypeID *uuid.UUID,
	gender *string,
	minPrice, maxPrice *int32,
	query *string,
	limit, offset int32,
) ([]ProductWithMainImage, error) {
	sql := `
SELECT
  p.id,
  p.name,
  p.name_en,
  p.name_fr,
  p.name_ar,
  p.description,
  p.description_en,
  p.description_fr,
  p.description_ar,
  p.base_price_cents,
  p.currency,
  p.gender,
  (
    SELECT url
    FROM product_images pi
    WHERE pi.product_id = p.id
    ORDER BY position
    LIMIT 1
  ) AS main_image_url,
  COALESCE(p.gravure_enabled, false)
FROM products p
WHERE p.deleted_at IS NULL
  AND p.is_active = true`
	legacySelect := `
SELECT
  p.id,
  p.name,
  p.description,
  p.base_price_cents,
  p.currency,
  p.gender,
  (
    SELECT url
    FROM product_images pi
    WHERE pi.product_id = p.id
    ORDER BY position
    LIMIT 1
  ) AS main_image_url,
  COALESCE(p.gravure_enabled, false)
FROM products p
WHERE p.deleted_at IS NULL
  AND p.is_active = true`

	args := []interface{}{}
	n := 1

	if productTypeID != nil {
		sql += ` AND p.product_type_id = $` + fmt.Sprint(n)
		legacySelect += ` AND p.product_type_id = $` + fmt.Sprint(n)
		args = append(args, *productTypeID)
		n++
	}
	if gender != nil {
		sql += ` AND p.gender = $` + fmt.Sprint(n)
		legacySelect += ` AND p.gender = $` + fmt.Sprint(n)
		args = append(args, *gender)
		n++
	}
	if minPrice != nil {
		sql += ` AND p.base_price_cents >= $` + fmt.Sprint(n)
		legacySelect += ` AND p.base_price_cents >= $` + fmt.Sprint(n)
		args = append(args, *minPrice)
		n++
	}
	if maxPrice != nil {
		sql += ` AND p.base_price_cents <= $` + fmt.Sprint(n)
		legacySelect += ` AND p.base_price_cents <= $` + fmt.Sprint(n)
		args = append(args, *maxPrice)
		n++
	}
	if query != nil && *query != "" {
		sql += ` AND (p.name ILIKE $` + fmt.Sprint(n) + ` OR p.description ILIKE $` + fmt.Sprint(n) + `)`
		legacySelect += ` AND (p.name ILIKE $` + fmt.Sprint(n) + ` OR p.description ILIKE $` + fmt.Sprint(n) + `)`
		args = append(args, "%"+*query+"%")
		n++
	}

	sql += ` ORDER BY p.created_at DESC LIMIT $` + fmt.Sprint(n) + ` OFFSET $` + fmt.Sprint(n+1)
	legacySelect += ` ORDER BY p.created_at DESC LIMIT $` + fmt.Sprint(n) + ` OFFSET $` + fmt.Sprint(n+1)
	args = append(args, limit, offset)

	rows, err := s.db.Pool.Query(ctx, sql, args...)
	legacy := false
	if err != nil && isUndefinedColumn(err) {
		legacy = true
		rows, err = s.db.Pool.Query(ctx, legacySelect, args...)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ProductWithMainImage
	for rows.Next() {
		var p ProductWithMainImage
		if legacy {
			var desc *string
			if err := rows.Scan(
				&p.ID,
				&p.Name,
				&desc,
				&p.BasePriceCents,
				&p.Currency,
				&p.Gender,
				&p.MainImageURL,
				&p.GravureEnabled,
			); err != nil {
				return nil, err
			}
			p.Description = desc
		} else {
			if err := rows.Scan(
				&p.ID,
				&p.Name,
				&p.NameEn,
				&p.NameFr,
				&p.NameAr,
				&p.Description,
				&p.DescriptionEn,
				&p.DescriptionFr,
				&p.DescriptionAr,
				&p.BasePriceCents,
				&p.Currency,
				&p.Gender,
				&p.MainImageURL,
				&p.GravureEnabled,
			); err != nil {
				return nil, err
			}
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// ListNewDropsWithMainImage returns latest active products with a main image URL.
func (s *Store) ListNewDropsWithMainImage(ctx context.Context, limit int32) ([]ProductWithMainImage, error) {
	rows, err := s.db.Pool.Query(ctx, `
SELECT
  p.id,
  p.name,
  p.name_en,
  p.name_fr,
  p.name_ar,
  p.description,
  p.description_en,
  p.description_fr,
  p.description_ar,
  p.base_price_cents,
  p.currency,
  p.gender,
  (
    SELECT url
    FROM product_images pi
    WHERE pi.product_id = p.id
    ORDER BY position
    LIMIT 1
  ) AS main_image_url,
  COALESCE(p.gravure_enabled, false)
FROM products p
WHERE p.deleted_at IS NULL
  AND p.is_active = true
ORDER BY p.created_at DESC
LIMIT $1`, limit)
	legacy := false
	if err != nil && isUndefinedColumn(err) {
		// Backward compatible path: DB not migrated yet.
		legacy = true
		rows, err = s.db.Pool.Query(ctx, `
SELECT
  p.id,
  p.name,
  p.description,
  p.base_price_cents,
  p.currency,
  p.gender,
  (
    SELECT url
    FROM product_images pi
    WHERE pi.product_id = p.id
    ORDER BY position
    LIMIT 1
  ) AS main_image_url,
  COALESCE(p.gravure_enabled, false)
FROM products p
WHERE p.deleted_at IS NULL
  AND p.is_active = true
ORDER BY p.created_at DESC
LIMIT $1`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ProductWithMainImage
	for rows.Next() {
		var p ProductWithMainImage
		if legacy {
			var desc *string
			if err := rows.Scan(
				&p.ID,
				&p.Name,
				&desc,
				&p.BasePriceCents,
				&p.Currency,
				&p.Gender,
				&p.MainImageURL,
				&p.GravureEnabled,
			); err != nil {
				return nil, err
			}
			p.Description = desc
		} else {
			if err := rows.Scan(
				&p.ID,
				&p.Name,
				&p.NameEn,
				&p.NameFr,
				&p.NameAr,
				&p.Description,
				&p.DescriptionEn,
				&p.DescriptionFr,
				&p.DescriptionAr,
				&p.BasePriceCents,
				&p.Currency,
				&p.Gender,
				&p.MainImageURL,
				&p.GravureEnabled,
			); err != nil {
				return nil, err
			}
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// ListBestSellersWithMainImage returns best-seller products with a main image URL.
func (s *Store) ListBestSellersWithMainImage(ctx context.Context, limit int32) ([]ProductWithMainImage, error) {
	rows, err := s.db.Pool.Query(ctx, `
SELECT
  p.id,
  p.name,
  p.name_en,
  p.name_fr,
  p.name_ar,
  p.description,
  p.description_en,
  p.description_fr,
  p.description_ar,
  p.base_price_cents,
  p.currency,
  p.gender,
  (
    SELECT url
    FROM product_images pi
    WHERE pi.product_id = p.id
    ORDER BY position
    LIMIT 1
  ) AS main_image_url,
  COALESCE(p.gravure_enabled, false)
FROM products p
WHERE p.deleted_at IS NULL
  AND p.is_active = true
  AND p.is_best_seller = true
ORDER BY p.created_at DESC
LIMIT $1`, limit)
	legacy := false
	if err != nil && isUndefinedColumn(err) {
		legacy = true
		rows, err = s.db.Pool.Query(ctx, `
SELECT
  p.id,
  p.name,
  p.description,
  p.base_price_cents,
  p.currency,
  p.gender,
  (
    SELECT url
    FROM product_images pi
    WHERE pi.product_id = p.id
    ORDER BY position
    LIMIT 1
  ) AS main_image_url,
  COALESCE(p.gravure_enabled, false)
FROM products p
WHERE p.deleted_at IS NULL
  AND p.is_active = true
  AND p.is_best_seller = true
ORDER BY p.created_at DESC
LIMIT $1`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ProductWithMainImage
	for rows.Next() {
		var p ProductWithMainImage
		if legacy {
			var desc *string
			if err := rows.Scan(
				&p.ID,
				&p.Name,
				&desc,
				&p.BasePriceCents,
				&p.Currency,
				&p.Gender,
				&p.MainImageURL,
				&p.GravureEnabled,
			); err != nil {
				return nil, err
			}
			p.Description = desc
		} else {
			if err := rows.Scan(
				&p.ID,
				&p.Name,
				&p.NameEn,
				&p.NameFr,
				&p.NameAr,
				&p.Description,
				&p.DescriptionEn,
				&p.DescriptionFr,
				&p.DescriptionAr,
				&p.BasePriceCents,
				&p.Currency,
				&p.Gender,
				&p.MainImageURL,
				&p.GravureEnabled,
			); err != nil {
				return nil, err
			}
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (s *Store) CreateProduct(ctx context.Context, p *db.Product) (*db.Product, error) {
	return createProduct(ctx, s.db, p)
}

func (s *Store) GetProductVariantByID(ctx context.Context, id uuid.UUID) (*db.ProductVariant, error) {
	return getProductVariantByID(ctx, s.db, id)
}

func (s *Store) ListProductVariantsByProductID(ctx context.Context, productID uuid.UUID) ([]db.ProductVariant, error) {
	return listProductVariantsByProductID(ctx, s.db, productID)
}

func (s *Store) CreateProductVariant(ctx context.Context, productID uuid.UUID, name string, priceCents int32, sku *string, availableQty *int32) (*db.ProductVariant, error) {
	return createProductVariant(ctx, s.db, productID, name, priceCents, sku, availableQty)
}

func (s *Store) GetProductTypeByID(ctx context.Context, id uuid.UUID) (*db.ProductType, error) {
	return getProductTypeByID(ctx, s.db, id)
}

func (s *Store) ListProductTypes(ctx context.Context) ([]db.ProductType, error) {
	return listProductTypes(ctx, s.db)
}

func (s *Store) ListAllProductsAdmin(ctx context.Context, limit, offset int32) ([]db.Product, error) {
	return listAllProductsAdmin(ctx, s.db, limit, offset)
}

func (s *Store) UpdateProductAdmin(ctx context.Context, p *db.Product) (*db.Product, error) {
	return updateProductAdmin(ctx, s.db, p)
}

func (s *Store) SoftDeleteProduct(ctx context.Context, id uuid.UUID) error {
	return softDeleteProduct(ctx, s.db, id)
}

func (s *Store) CreateProductType(ctx context.Context, p *db.ProductType) (*db.ProductType, error) {
	return createProductType(ctx, s.db, p)
}

func (s *Store) UpdateProductType(ctx context.Context, p *db.ProductType) (*db.ProductType, error) {
	return updateProductType(ctx, s.db, p)
}

func (s *Store) ListOurStorySections(ctx context.Context) ([]db.OurStorySection, error) {
	return listOurStorySections(ctx, s.db)
}

func (s *Store) GetOurStorySectionByID(ctx context.Context, id uuid.UUID) (*db.OurStorySection, error) {
	return getOurStorySectionByID(ctx, s.db, id)
}

func (s *Store) CreateOurStorySection(ctx context.Context, section *db.OurStorySection) (*db.OurStorySection, error) {
	return createOurStorySection(ctx, s.db, section)
}

func (s *Store) UpdateOurStorySection(ctx context.Context, section *db.OurStorySection) (*db.OurStorySection, error) {
	return updateOurStorySection(ctx, s.db, section)
}

func (s *Store) DeleteOurStorySection(ctx context.Context, id uuid.UUID) error {
	return deleteOurStorySection(ctx, s.db, id)
}

// Home sections

func (s *Store) ListHomeSections(ctx context.Context, includeInactive bool) ([]db.HomeSection, error) {
	return listHomeSections(ctx, s.db, includeInactive)
}

func (s *Store) GetHomeSectionByID(ctx context.Context, id uuid.UUID) (*db.HomeSection, error) {
	return getHomeSectionByID(ctx, s.db, id)
}

func (s *Store) CreateHomeSection(ctx context.Context, section *db.HomeSection) (*db.HomeSection, error) {
	return createHomeSection(ctx, s.db, section)
}

func (s *Store) UpdateHomeSection(ctx context.Context, section *db.HomeSection) (*db.HomeSection, error) {
	return updateHomeSection(ctx, s.db, section)
}

func (s *Store) DeleteHomeSection(ctx context.Context, id uuid.UUID) error {
	return deleteHomeSection(ctx, s.db, id)
}

func (s *Store) ListHomeSectionProducts(ctx context.Context, sectionID uuid.UUID) ([]db.HomeSectionProduct, error) {
	return listHomeSectionProducts(ctx, s.db, sectionID)
}

func (s *Store) SetHomeSectionProducts(ctx context.Context, sectionID uuid.UUID, productIDs []uuid.UUID) error {
	return setHomeSectionProducts(ctx, s.db, sectionID, productIDs)
}

func (s *Store) ListHomeSectionProductCards(ctx context.Context, sectionID uuid.UUID) ([]db.HomeSectionProductCard, error) {
	return listHomeSectionProductCards(ctx, s.db, sectionID)
}

func (s *Store) DeleteProductType(ctx context.Context, id uuid.UUID) error {
	return deleteProductType(ctx, s.db, id)
}

func (s *Store) ListProductImages(ctx context.Context, productID uuid.UUID) ([]db.ProductImage, error) {
	return listProductImages(ctx, s.db, productID)
}

func (s *Store) AddProductImage(ctx context.Context, productID uuid.UUID, url string, position int32, imgType string) (*db.ProductImage, error) {
	return addProductImage(ctx, s.db, productID, url, position, imgType)
}

func (s *Store) DeleteProductImagesByProductID(ctx context.Context, productID uuid.UUID) error {
	return deleteProductImagesByProductID(ctx, s.db, productID)
}

func (s *Store) DeleteProductVariantsByProductID(ctx context.Context, productID uuid.UUID) error {
	return deleteProductVariantsByProductID(ctx, s.db, productID)
}

// Notifications / push subscriptions

func (s *Store) UpsertNotificationSubscription(ctx context.Context, params UpsertNotificationSubscriptionParams) (*db.NotificationSubscription, error) {
	return upsertNotificationSubscription(ctx, s.db, params)
}

func (s *Store) ListActiveSubscriptionsByUserID(ctx context.Context, userID uuid.UUID) ([]db.NotificationSubscription, error) {
	return listActiveSubscriptionsByUserID(ctx, s.db, userID)
}

func (s *Store) HasActiveSubscriptionByToken(ctx context.Context, token string) (bool, error) {
	return hasActiveSubscriptionByToken(ctx, s.db, token)
}

// HasActiveSubscriptionByUserAndToken is what the mobile client needs when the same device token
// was previously linked to another account — token-only checks would hide the prompt incorrectly.
func (s *Store) HasActiveSubscriptionByUserAndToken(ctx context.Context, userID uuid.UUID, token string) (bool, error) {
	return hasActiveSubscriptionByUserAndToken(ctx, s.db, userID, token)
}

func (s *Store) HasActiveSubscriptionByUserID(ctx context.Context, userID uuid.UUID) (bool, error) {
	return hasActiveSubscriptionByUserID(ctx, s.db, userID)
}

func (s *Store) CreateNotificationRecord(ctx context.Context, n *db.Notification) (*db.Notification, error) {
	return createNotificationRecord(ctx, s.db, n)
}

func (s *Store) MarkNotificationSent(ctx context.Context, id uuid.UUID) error {
	return markNotificationSent(ctx, s.db, id)
}

func (s *Store) MarkNotificationFailed(ctx context.Context, id uuid.UUID, msg string) error {
	return markNotificationFailed(ctx, s.db, id, msg)
}

func (s *Store) ListIngredients(ctx context.Context) ([]db.Ingredient, error) {
	return listIngredients(ctx, s.db)
}

func (s *Store) CreateIngredient(ctx context.Context, name string, imageURL, colorHex, description *string) (*db.Ingredient, error) {
	return createIngredient(ctx, s.db, name, imageURL, colorHex, description)
}

func (s *Store) GetIngredientByID(ctx context.Context, id uuid.UUID) (*db.Ingredient, error) {
	return getIngredientByID(ctx, s.db, id)
}

func (s *Store) ListProductIngredients(ctx context.Context, productID uuid.UUID) ([]db.ProductIngredient, error) {
	return listProductIngredients(ctx, s.db, productID)
}

func (s *Store) ListProductIngredientsWithDetails(ctx context.Context, productID uuid.UUID) ([]db.ProductIngredientWithDetails, error) {
	return listProductIngredientsWithDetails(ctx, s.db, productID)
}

func (s *Store) SetProductIngredient(ctx context.Context, productID, ingredientID uuid.UUID, percent *float64, note *string) error {
	return setProductIngredient(ctx, s.db, productID, ingredientID, percent, note)
}

func (s *Store) DeleteProductIngredientsByProductID(ctx context.Context, productID uuid.UUID) error {
	return deleteProductIngredientsByProductID(ctx, s.db, productID)
}

// Cart
func (s *Store) GetCartByUserID(ctx context.Context, userID uuid.UUID) (*db.Cart, error) {
	return getCartByUserID(ctx, s.db, userID)
}

func (s *Store) CreateCart(ctx context.Context, userID uuid.UUID) (*db.Cart, error) {
	return createCart(ctx, s.db, userID)
}

func (s *Store) ListCartItems(ctx context.Context, cartID uuid.UUID) ([]db.CartItem, error) {
	return listCartItems(ctx, s.db, cartID)
}

func (s *Store) AddCartItem(ctx context.Context, cartID, productVariantID uuid.UUID, quantity, unitPriceCents int32, metadata []byte) (*db.CartItem, error) {
	return addCartItem(ctx, s.db, cartID, productVariantID, quantity, unitPriceCents, metadata)
}

func (s *Store) UpdateCartItem(ctx context.Context, id uuid.UUID, quantity, unitPriceCents int32, metadata []byte) (*db.CartItem, error) {
	return updateCartItem(ctx, s.db, id, quantity, unitPriceCents, metadata)
}

func (s *Store) GetCartItemByID(ctx context.Context, id uuid.UUID) (*db.CartItem, error) {
	return getCartItemByID(ctx, s.db, id)
}

func (s *Store) DeleteCartItem(ctx context.Context, id uuid.UUID) error {
	return deleteCartItem(ctx, s.db, id)
}

func (s *Store) DeleteCartItemsByCartID(ctx context.Context, cartID uuid.UUID) error {
	return deleteCartItemsByCartID(ctx, s.db, cartID)
}

// Order
func (s *Store) CreateOrder(ctx context.Context, o *db.Order) (*db.Order, error) {
	return createOrder(ctx, s.db, o)
}

func (s *Store) GetOrderByID(ctx context.Context, id uuid.UUID) (*db.Order, error) {
	return getOrderByID(ctx, s.db, id)
}

func (s *Store) GetOrderByUserID(ctx context.Context, orderID, userID uuid.UUID) (*db.Order, error) {
	return getOrderByUserID(ctx, s.db, orderID, userID)
}

func (s *Store) GetOrderByTrackingCode(ctx context.Context, trackingCode string) (*db.Order, error) {
	return getOrderByTrackingCode(ctx, s.db, trackingCode)
}

func (s *Store) ListOrdersByUserID(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]db.Order, error) {
	return listOrdersByUserID(ctx, s.db, userID, limit, offset)
}

func (s *Store) ListOrdersAdmin(ctx context.Context, status *string, limit, offset int32) ([]db.Order, error) {
	return listOrdersAdmin(ctx, s.db, status, limit, offset)
}

func (s *Store) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status string) (*db.Order, error) {
	return updateOrderStatus(ctx, s.db, orderID, status)
}

func (s *Store) UpdateOrderDeliveryMetadata(ctx context.Context, orderID uuid.UUID, metadataJSON []byte) (*db.Order, error) {
	return updateOrderDeliveryMetadata(ctx, s.db, orderID, metadataJSON)
}

func (s *Store) CreateOrderItem(ctx context.Context, orderID, productVariantID uuid.UUID, quantity, unitPriceCents int32, engravingID, giftOptionID *uuid.UUID, metadata []byte) (*db.OrderItem, error) {
	return createOrderItem(ctx, s.db, orderID, productVariantID, quantity, unitPriceCents, engravingID, giftOptionID, metadata)
}

func (s *Store) CreateEngravingRequest(ctx context.Context, orderItemID *uuid.UUID, text string, font *string, charLimit *int32) (*db.EngravingRequest, error) {
	return createEngravingRequest(ctx, s.db, orderItemID, text, font, charLimit)
}

func (s *Store) CreateOrderEvent(ctx context.Context, orderID uuid.UUID, eventType string, actorID *uuid.UUID, metadata []byte) error {
	return createOrderEvent(ctx, s.db, orderID, eventType, actorID, metadata)
}

func (s *Store) ListOrderItems(ctx context.Context, orderID uuid.UUID) ([]db.OrderItem, error) {
	return listOrderItems(ctx, s.db, orderID)
}

func (s *Store) UpdateOrderItemEngraving(ctx context.Context, orderItemID, engravingID uuid.UUID) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE order_items SET engraving_id = $2 WHERE id = $1`, orderItemID, engravingID)
	return err
}

func (s *Store) GetEngravingRequestByID(ctx context.Context, id uuid.UUID) (*db.EngravingRequest, error) {
	return getEngravingRequestByID(ctx, s.db, id)
}

func (s *Store) ListOrderEvents(ctx context.Context, orderID uuid.UUID) ([]db.OrderEvent, error) {
	return listOrderEvents(ctx, s.db, orderID)
}

// Discount
func (s *Store) GetDiscountByCode(ctx context.Context, code string) (*db.DiscountCode, error) {
	return getDiscountByCode(ctx, s.db, code)
}

func (s *Store) IncrementDiscountUses(ctx context.Context, id uuid.UUID) error {
	return incrementDiscountUses(ctx, s.db, id)
}

func (s *Store) CreateDiscountCode(ctx context.Context, dc *db.DiscountCode) (*db.DiscountCode, error) {
	return createDiscountCode(ctx, s.db, dc)
}

func (s *Store) ListDiscountCodes(ctx context.Context, limit, offset int32) ([]db.DiscountCode, error) {
	return listDiscountCodes(ctx, s.db, limit, offset)
}

func (s *Store) ListActiveDiscountCodes(ctx context.Context) ([]db.DiscountCode, error) {
	return listActiveDiscountCodes(ctx, s.db)
}

// Shipping
func (s *Store) GetCityZoneByName(ctx context.Context, name string) (*db.CityZone, error) {
	return getCityZoneByName(ctx, s.db, name)
}

func (s *Store) GetDeliveryProvider1erClasse(ctx context.Context) (*db.DeliveryProvider, error) {
	return getDeliveryProviderByName(ctx, s.db, "1er Classe")
}

// Payment
func (s *Store) CreatePaymentTransaction(ctx context.Context, orderID uuid.UUID, provider, providerTxID string, amountCents int32, status string, payload []byte) (*db.PaymentTransaction, error) {
	return createPaymentTransaction(ctx, s.db, orderID, provider, providerTxID, amountCents, status, payload)
}

// Banners
func (s *Store) ListActiveBanners(ctx context.Context) ([]db.Banner, error) {
	return listActiveBanners(ctx, s.db)
}

func (s *Store) CreateBanner(ctx context.Context, title *string, imageURL string, linkURL *string, position int32, active bool) (*db.Banner, error) {
	return createBanner(ctx, s.db, title, imageURL, linkURL, position, active)
}

func (s *Store) ListBannersAdmin(ctx context.Context, limit, offset int32) ([]db.Banner, error) {
	return listBannersAdmin(ctx, s.db, limit, offset)
}

// Gift banners
func (s *Store) ListActiveGiftBanners(ctx context.Context) ([]db.GiftBanner, error) {
	return listActiveGiftBanners(ctx, s.db)
}

func (s *Store) CreateGiftBanner(ctx context.Context, title, subtitle *string, imageURL string, gender *string, productTypeID *uuid.UUID, position int32, active bool) (*db.GiftBanner, error) {
	return createGiftBanner(ctx, s.db, title, subtitle, imageURL, gender, productTypeID, position, active)
}

func (s *Store) ListGiftBannersAdmin(ctx context.Context, limit, offset int32) ([]db.GiftBanner, error) {
	return listGiftBannersAdmin(ctx, s.db, limit, offset)
}

func (s *Store) UpdateBanner(ctx context.Context, id uuid.UUID, title, imageURL, linkURL *string, position *int32, active *bool) (*db.Banner, error) {
	return updateBanner(ctx, s.db, id, title, imageURL, linkURL, position, active)
}

func (s *Store) UpdateGiftBanner(ctx context.Context, id uuid.UUID, title, subtitle, imageURL, gender *string, productTypeID *uuid.UUID, position *int32, active *bool) (*db.GiftBanner, error) {
	return updateGiftBanner(ctx, s.db, id, title, subtitle, imageURL, gender, productTypeID, position, active)
}

// Favorites
func (s *Store) AddFavorite(ctx context.Context, userID, productID uuid.UUID) (*db.Favorite, error) {
	return addFavorite(ctx, s.db, userID, productID)
}

func (s *Store) RemoveFavorite(ctx context.Context, userID, productID uuid.UUID) error {
	return removeFavorite(ctx, s.db, userID, productID)
}

func (s *Store) ListFavorites(ctx context.Context, userID uuid.UUID) ([]db.ListFavoritesRow, error) {
	return listFavorites(ctx, s.db, userID)
}
