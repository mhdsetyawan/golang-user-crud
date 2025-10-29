package usecases

import (
	"context"
	"golang-user-crud/internal/domain/usecases"
	"math"
)

func (u *UserUsecase) ListUser(ctx context.Context, page, limit int) ([]*usecases.UserResponse, int64, error) {
	users, total, err := u.userRepo.List(ctx, page, limit)
	if err != nil {
		return nil, 0, err
	}

	// Count total page
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 && total > 0 {
		totalPages = 1
	}

	responses := make([]*usecases.UserResponse, len(users))
	for i, user := range users {
		responses[i] = u.mapUserToResponse(user)
	}

	return responses, int64(totalPages), nil
}
