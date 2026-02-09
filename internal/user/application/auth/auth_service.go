package application

import (
	"errors"

	userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo userDomain.UserRepository
}

func NewAuthService(userRepo userDomain.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Authenticate(name, password string) (*userDomain.User, error) {
	// 1 - valida request de negócio
	if name == "" || password == "" {
		return nil, userDomain.ErrInvalidCredentials
	}

	// 2 - busca usuário
	u, err := s.userRepo.GetUserByName(name)
	if err != nil {
		// nāo revelar se "user nāo existe"
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, userDomain.ErrInvalidCredentials
		}
		return nil, err
	}

	// 3 - compara senha (sem hash por enquanto)
	if u.Password != password {
		return nil, userDomain.ErrInvalidCredentials
	}

	// 4 - sucesso
	return u, nil
}
