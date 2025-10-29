package usecases

import (
	"context"
	"golang-user-crud/internal/domain/entities"
	"golang-user-crud/internal/domain/usecases"
	"time"
)

func (u *UserUsecase) CreateUser(ctx context.Context, req *usecases.CreateUserRequest) (*usecases.UserResponse, error) {
	// Validate nationality exists
	nationality, err := u.userRepo.GetNationalityByID(ctx, req.NationalityID)
	if err != nil || nationality == nil {
		return nil, usecases.ErrNationalityNotFound
	}

	// Parse user DOB
	userDOB, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return nil, usecases.ErrInvalidDate
	}

	// Create user entity
	user := &entities.User{
		NationalityID: req.NationalityID,
		Name:          req.Name,
		DOB:           userDOB,
		PhoneNumber:   req.PhoneNumber,
		Email:         req.Email,
	}

	// Create family list entities
	for _, familyReq := range req.FamilyList {
		familyDOB, err := time.Parse("2006-01-02", familyReq.DOB)
		if err != nil {
			return nil, usecases.ErrInvalidDate
		}

		user.FamilyList = append(user.FamilyList, entities.Family{
			Relation: familyReq.Relation,
			Name:     familyReq.Name,
			DOB:      familyDOB,
		})
	}

	// Save to repository
	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return u.mapUserToResponse(user), nil
}
