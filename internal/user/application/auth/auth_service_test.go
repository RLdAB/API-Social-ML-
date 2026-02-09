package application

import (
	"errors"
	"testing"

	userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"
	"gorm.io/gorm"
)

type fakeUserRepo struct {
	userByName map[string]*userDomain.User
	err        error
}

func (f *fakeUserRepo) GetUserByName(name string) (*userDomain.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	u, ok := f.userByName[name]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return u, nil
}

func (f *fakeUserRepo) CreateUser(user *userDomain.User) error {
	return nil
}

func (f *fakeUserRepo) FindByID(id uint) (*userDomain.User, error) {
	return nil, nil
}

func (f *fakeUserRepo) UserExists(id uint) bool {
	return false
}

func (f *fakeUserRepo) CreateFollow(followerID, sellerID uint) error {
	return nil
}

func (f *fakeUserRepo) DeleteFollow(followerID, sellerID uint) error {
	return nil
}

func (f *fakeUserRepo) GetFollowersCount(userID uint) (int, error) {
	return 0, nil
}

func (f *fakeUserRepo) GetFollowerList(userID uint, order string) ([]userDomain.User, error) {
	return []userDomain.User{}, nil
}

func (f *fakeUserRepo) GetFollowingList(userID uint, order string) ([]userDomain.User, error) {
	return []userDomain.User{}, nil
}

func (f *fakeUserRepo) ListUsers() ([]userDomain.User, error) {
	return []userDomain.User{}, nil
}

func (f *fakeUserRepo) UpdateUser(id uint, user *userDomain.User) error {
	return nil
}

func TestAuthService_Authenticate_InvalidInput(t *testing.T) {
	svc := NewAuthService(&fakeUserRepo{userByName: map[string]*userDomain.User{}})

	_, err := svc.Authenticate("", "123")
	if !errors.Is(err, userDomain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	_, err = svc.Authenticate("Maria", "")
	if !errors.Is(err, userDomain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Authenticate_UserNotFound(t *testing.T) {
	svc := NewAuthService(&fakeUserRepo{userByName: map[string]*userDomain.User{}})

	_, err := svc.Authenticate("NaoExiste", "123")
	if !errors.Is(err, userDomain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Authenticate_WrongPassword(t *testing.T) {
	repo := &fakeUserRepo{
		userByName: map[string]*userDomain.User{
			"Maria": {ID: 1, Name: "Maria", Password: "123"},
		},
	}
	svc := NewAuthService(repo)

	_, err := svc.Authenticate("Maria", "errado")
	if !errors.Is(err, userDomain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Authenticate_RepoError(t *testing.T) {
	repo := &fakeUserRepo{err: errors.New("db down")}
	svc := NewAuthService(repo)

	_, err := svc.Authenticate("Maria", "123")
	if err == nil || err.Error() != "db down" {
		t.Fatalf("expected propagated error, got %v", err)
	}
}

func TestAuthService_Authenticate_Sucess(t *testing.T) {
	repo := &fakeUserRepo{
		userByName: map[string]*userDomain.User{
			"Maria": {ID: 1, Name: "Maria", Password: "123", IsSeller: false},
		},
	}
	svc := NewAuthService(repo)

	u, err := svc.Authenticate("Maria", "123")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if u.ID != 1 || u.Name != "Maria" {
		t.Fatalf("unexpected user: %+v", u)
	}
}
