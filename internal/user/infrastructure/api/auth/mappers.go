package auth

import userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"

func toUserResponse(u userDomain.User) UserResponse {
	return UserResponse{
		ID:       u.ID,
		Name:     u.Name,
		IsSeller: u.IsSeller,
	}
}
