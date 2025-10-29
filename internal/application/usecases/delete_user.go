package usecases

import "context"

func (u *UserUsecase) DeleteUser(ctx context.Context, id int) error {
	return u.userRepo.Delete(ctx, id)
}
