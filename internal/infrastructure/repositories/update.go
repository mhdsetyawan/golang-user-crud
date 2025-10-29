package repositories

import (
	"context"
	"fmt"
	"golang-user-crud/internal/domain/entities"

	"gorm.io/gorm"
)

func (r *userRepository) Update(ctx context.Context, user *entities.User) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Update user
		if err := tx.Save(user).Error; err != nil {
			return fmt.Errorf("failed to update user: %w", err)
		}

		// Delete existing family list
		if err := tx.Where("cst_id = ?", user.ID).Delete(&entities.Family{}).Error; err != nil {
			return fmt.Errorf("failed to delete existing family list: %w", err)
		}

		// Create new family list
		for i := range user.FamilyList {
			user.FamilyList[i].CustomerID = user.ID
			user.FamilyList[i].ID = 0 // Reset ID to allow new creation
			if err := tx.Create(&user.FamilyList[i]).Error; err != nil {
				return fmt.Errorf("failed to create family member: %w", err)
			}
		}

		return nil
	})
}
