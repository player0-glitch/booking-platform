package authentication

import (
	"context"
	"time"

	"booking-platform/internal/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PasswordRepository struct {
	db *gorm.DB
}

func NewPasswordRepository(db *gorm.DB) *PasswordRepository {
	return &PasswordRepository{
		db: db,
	}
}

func (r *PasswordRepository) FindUserID(ctx context.Context, email string) (uuid.UUID, error) {
	var row struct{ UserID uuid.UUID }

	err := r.db.WithContext(ctx).Table("users").
		Where("LOWER(email) = LOWER(?) AND deleted_at IS NULL", email).
		Take(&row).Error
	if err != nil {
		return uuid.Nil, err
	}

	return row.UserID, nil
}

func (r *PasswordRepository) CreateEntry(ctx context.Context,
	userID uuid.UUID, hash string, expiresAt time.Time,
) error {
	p := &PasswordReset{
		UserID:    userID,
		TokenHash: hash,
		ExpiresAt: expiresAt,
	}
	return r.db.WithContext(ctx).
		Create(&p).Error
}

// LookupToken locks rows with Strength 'update' to prevent  two requests from consuming the same taken
// this operation is transaction-aware
func (r *PasswordRepository) LookupTokenForUpdate(ctx context.Context, tokenHash string) (*PasswordReset, error) {
	db := database.DBFromTransaction(ctx, r.db)
	var record PasswordReset

	err := db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("token_hash = ? AND expires_at > CURRENT_TIMESTAMP",
			tokenHash).
		Take(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// UpdatePasswordReset Updates the user's password hash with the hash from reset password and removes user from password reset entry
func (r *PasswordRepository) UpdatePasswordReset(ctx context.Context, passwordHash []byte, userID uuid.UUID) error {
	// Will pass r.db to run in a transaction if called within such a context
	db := database.DBFromTransaction(ctx, r.db)

	txErr := db.Table("users").
		Where("id = ?", userID).Update("password_hash", passwordHash)
	return txErr.Error
}

// DeleteEntryByUserID Deletes a user's password request once password is successfully reset
func (r *PasswordRepository) DeleteEntryByUserID(ctx context.Context, userID uuid.UUID) error {
	db := database.DBFromTransaction(ctx, r.db)

	return db.
		Where("user_id = ?", userID).
		Delete(&PasswordReset{}).Error
}

func (r *PasswordRepository) DeleteEntry(ctx context.Context, tokenHash string) error {
	db := database.DBFromTransaction(ctx, r.db)
	return db.Where("token_hash = ?", tokenHash).Delete(&PasswordReset{}).Error
}
