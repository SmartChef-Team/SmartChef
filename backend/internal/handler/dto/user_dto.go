package dto

type CreateUserRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=6"`
	FamilySize int    `json:"family_size" binding:"required,gt=0"`
	Address    string `json:"address"`
}

type AddRestrictionRequest struct {
	Type  string `json:"type" binding:"required,oneof=allergy diet dislike"`
	Value string `json:"value" binding:"required"`
}

type UserResponse struct {
	ID         int64  `json:"id"`
	Email      string `json:"email"`
	FamilySize int    `json:"family_size"`
	Address    string `json:"address"`
}
