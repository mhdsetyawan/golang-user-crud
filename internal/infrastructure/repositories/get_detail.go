package repositories

import (
	"context"
	"fmt"
	"golang-user-crud/internal/domain/entities"

	"gorm.io/gorm"
)

func (r *userRepository) GetDetail(ctx context.Context, id int) (*entities.User, error) {
	var user entities.User
	result := r.db.WithContext(ctx).
		Preload("Nationality").
		Preload("FamilyList").
		First(&user, "cst_id = ?", id)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user detail: %w", result.Error)
	}
	return &user, nil
}
