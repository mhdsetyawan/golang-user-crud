package usecases

import (
	"context"
	"golang-user-crud/internal/domain/usecases"
)

func (u *UserUsecase) GetUserByID(ctx context.Context, id int) (*usecases.UserResponse, error) {
	user, err := u.userRepo.GetDetail(ctx, id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, usecases.ErrUserNotFound
	}

	return u.mapUserToResponse(user), nil
}
