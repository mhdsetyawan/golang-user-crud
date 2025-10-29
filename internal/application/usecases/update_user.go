package usecases

import (
	"context"
	"golang-user-crud/internal/domain/entities"
	"golang-user-crud/internal/domain/usecases"
	"time"
)

func (u *UserUsecase) UpdateUser(ctx context.Context, id int, req *usecases.UpdateUserRequest) (*usecases.UserResponse, error) {
	// Check if user exists
	existingUser, err := u.userRepo.GetDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	if existingUser == nil {
		return nil, usecases.ErrUserNotFound
	}

	// Validate nationality
	nationality, err := u.userRepo.GetNationalityByID(ctx, req.NationalityID)
	if err != nil || nationality == nil {
		return nil, usecases.ErrNationalityNotFound
	}

	// Parse user DOB
	userDOB, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return nil, usecases.ErrInvalidDate
	}

	// Update user fields
	existingUser.NationalityID = req.NationalityID
	existingUser.Name = req.Name
	existingUser.DOB = userDOB
	existingUser.PhoneNumber = req.PhoneNumber
	existingUser.Email = req.Email

	// Update family list (delete existing and create new)
	existingUser.FamilyList = nil // Clear existing family list
	for _, familyReq := range req.FamilyList {
		familyDOB, err := time.Parse("2006-01-02", familyReq.DOB)
		if err != nil {
			return nil, usecases.ErrInvalidDate
		}

		existingUser.FamilyList = append(existingUser.FamilyList, entities.Family{
			Relation: familyReq.Relation,
			Name:     familyReq.Name,
			DOB:      familyDOB,
		})
	}

	if err := u.userRepo.Update(ctx, existingUser); err != nil {
		return nil, err
	}

	// Get updated user with relations
	updatedUser, err := u.userRepo.GetDetail(ctx, id)
	if err != nil {
		return nil, err
	}

	return u.mapUserToResponse(updatedUser), nil
}
