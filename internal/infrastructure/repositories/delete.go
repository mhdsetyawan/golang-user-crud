package repositories

import (
	"context"
	"fmt"
	"golang-user-crud/internal/domain/entities"

	"gorm.io/gorm"
)

func (r *userRepository) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete family list first
		if err := tx.Where("cst_id = ?", id).Delete(&entities.Family{}).Error; err != nil {
			return fmt.Errorf("failed to delete family members: %w", err)
		}

		// Delete user
		if err := tx.Delete(&entities.User{}, "cst_id = ?", id).Error; err != nil {
			return fmt.Errorf("failed to delete user: %w", err)
		}

		return nil
	})
}
