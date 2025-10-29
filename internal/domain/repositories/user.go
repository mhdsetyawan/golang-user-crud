package repositories

import (
	"context"
	"golang-user-crud/internal/domain/entities"
)

type UserRepository interface {
	// User operations
	Create(ctx context.Context, user *entities.User) error
	GetDetail(ctx context.Context, id int) (*entities.User, error)
	Update(ctx context.Context, user *entities.User) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, page, limit int) ([]*entities.User, int64, error)

	// Nationality operations
	GetNationalityByID(ctx context.Context, id int) (*entities.Nationality, error)
}
