package repositories

import (
	"context"
	"fmt"
	"golang-user-crud/internal/domain/entities"
)

func (r *userRepository) List(ctx context.Context, page, limit int) ([]*entities.User, int64, error) {
	var users []*entities.User
	var total int64

	// Hitung total records
	if err := r.db.WithContext(ctx).Model(&entities.User{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	offset := (page - 1) * limit
	result := r.db.WithContext(ctx).
		Preload("Nationality").
		Preload("FamilyList").
		Offset(offset).
		Limit(limit).
		Find(&users)

	if result.Error != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", result.Error)
	}

	return users, total, nil
}
