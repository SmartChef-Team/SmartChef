package dto

import "time"

type AddRestrictionRequest struct {
	Type  string `json:"type" binding:"required,oneof=allergy diet dislike"`
	Value string `json:"value" binding:"required"`
}

type UpdateProfileRequest struct {
	Name       *string `json:"name"`
	FamilySize *int    `json:"family_size"`
	Address    *string `json:"address"`
}

type UserResponse struct {
	ID              int64      `json:"id"`
	Email           string     `json:"email"`
	Name            string     `json:"name"`
	FamilySize      *int       `json:"family_size"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Address         string     `json:"address"`
}
