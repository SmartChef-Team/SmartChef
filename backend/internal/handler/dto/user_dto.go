package dto

import "time"

type AddRestrictionRequest struct {
	Type  string `json:"type" binding:"required,oneof=allergy diet dislike"`
	Value string `json:"value" binding:"required"`
}

type UserResponse struct {
	ID              int64      `json:"id"`
	Email           string     `json:"email"`
	FamilySize      *int       `json:"family_size"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Address         string     `json:"address"`
}
