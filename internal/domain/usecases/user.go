package usecases

import (
	"context"
	"errors"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrNationalityNotFound = errors.New("nationality not found")
	ErrInvalidDate         = errors.New("invalid date format, use YYYY-MM-DD")
	ErrEmailExists         = errors.New("email already exists")
)

type UserUsecase interface {
	ListUser(ctx context.Context, page, limit int) ([]*UserResponse, int64, error)
	CreateUser(ctx context.Context, req *CreateUserRequest) (*UserResponse, error)
	GetUserByID(ctx context.Context, id int) (*UserResponse, error)
	UpdateUser(ctx context.Context, id int, req *UpdateUserRequest) (*UserResponse, error)
	DeleteUser(ctx context.Context, id int) error
}

// Request and Response DTOs
type CreateUserRequest struct {
	NationalityID int             `json:"nationality_id" validate:"required"`
	Name          string          `json:"cst_name" validate:"required"`
	DOB           string          `json:"cst_dob" validate:"required"`
	PhoneNumber   string          `json:"cst_phoneNum" validate:"required"`
	Email         string          `json:"cst_email" validate:"required,email"`
	FamilyList    []FamilyRequest `json:"family_list"`
}

type FamilyRequest struct {
	Relation string `json:"fl_relation" validate:"required"`
	Name     string `json:"fl_name" validate:"required"`
	DOB      string `json:"fl_dob" validate:"required"`
}

type UpdateUserRequest struct {
	NationalityID int             `json:"nationality_id" validate:"required"`
	Name          string          `json:"cst_name" validate:"required"`
	DOB           string          `json:"cst_dob" validate:"required"`
	PhoneNumber   string          `json:"cst_phoneNum" validate:"required"`
	Email         string          `json:"cst_email" validate:"required,email"`
	FamilyList    []FamilyRequest `json:"family_list"`
}

type UserResponse struct {
	ID            int                 `json:"cst_id"`
	NationalityID int                 `json:"nationality_id"`
	Nationality   NationalityResponse `json:"nationality"`
	Name          string              `json:"cst_name"`
	DOB           string              `json:"cst_dob"`
	PhoneNumber   string              `json:"cst_phoneNum"`
	Email         string              `json:"cst_email"`
	FamilyList    []FamilyResponse    `json:"family_list"`
}

type NationalityResponse struct {
	ID   int    `json:"nationality_id"`
	Name string `json:"nationality_name"`
	Code string `json:"nationality_code"`
}

type FamilyResponse struct {
	ID       int    `json:"fl_id"`
	Relation string `json:"fl_relation"`
	Name     string `json:"fl_name"`
	DOB      string `json:"fl_dob"`
}
