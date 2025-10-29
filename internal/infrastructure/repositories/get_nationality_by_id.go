package repositories

import (
	"context"
	"fmt"
	"golang-user-crud/internal/domain/entities"

	"gorm.io/gorm"
)

func (r *userRepository) GetNationalityByID(ctx context.Context, id int) (*entities.Nationality, error) {
	var nationality entities.Nationality
	result := r.db.WithContext(ctx).First(&nationality, "nationality_id = ?", id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get nationality: %w", result.Error)
	}
	return &nationality, nil
}
