package usecases

import (
	"golang-user-crud/internal/domain/entities"
	"golang-user-crud/internal/domain/repositories"
	"golang-user-crud/internal/domain/usecases"
)

type UserUsecase struct {
	userRepo repositories.UserRepository
}

func NewUserUsecase(userRepo repositories.UserRepository) usecases.UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
	}
}

// Helper method to map entity to response
func (u *UserUsecase) mapUserToResponse(user *entities.User) *usecases.UserResponse {
	response := &usecases.UserResponse{
		ID:            user.ID,
		NationalityID: user.NationalityID,
		Name:          user.Name,
		DOB:           user.DOB.Format("2006-01-02"),
		PhoneNumber:   user.PhoneNumber,
		Email:         user.Email,
		Nationality: usecases.NationalityResponse{
			ID:   user.Nationality.ID,
			Name: user.Nationality.Name,
			Code: user.Nationality.Code,
		},
	}

	// Map family list
	for _, family := range user.FamilyList {
		response.FamilyList = append(response.FamilyList, usecases.FamilyResponse{
			ID:       family.ID,
			Relation: family.Relation,
			Name:     family.Name,
			DOB:      family.DOB.Format("2006-01-02"),
		})
	}

	return response
}
