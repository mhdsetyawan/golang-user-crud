package repositories

import (
	"context"
	"fmt"
	"golang-user-crud/internal/domain/entities"

	"gorm.io/gorm"
)

func (r *userRepository) Create(ctx context.Context, user *entities.User) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create user (customer)
		if err := tx.Create(user).Error; err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}

		// Create family list
		for i := range user.FamilyList {
			user.FamilyList[i].ID = 0 // Reset ID
			user.FamilyList[i].CustomerID = user.ID
			if err := tx.Create(&user.FamilyList[i]).Error; err != nil {
				return fmt.Errorf("failed to create family member: %w", err)
			}
		}

		return nil
	})
}
