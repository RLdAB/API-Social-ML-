package application

import (
	"testing"

	"github.com/RLdAB/API-Social-ML/internal/user/domain"
	userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"
)

type mockFollowRepo struct {
	exists map[uint]bool
	users  map[uint]*domain.User

	createFollowCalled bool
	deleteFollowCalled bool

	createFollowErr error
	deleteFollowErr error

	lastFollower uint
	lastSeller   uint
}

func (m *mockFollowRepo) UserExists(id uint) bool { return m.exists[id] }

func (m *mockFollowRepo) FindByID(id uint) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}

func (m *mockFollowRepo) CreateFollow(followerID, sellerID uint) error {
	m.createFollowCalled = true
	m.lastFollower = followerID
	m.lastSeller = sellerID
	return m.createFollowErr
}

func (m *mockFollowRepo) DeleteFollow(followerID, sellerID uint) error {
	m.deleteFollowCalled = true
	m.lastFollower = followerID
	m.lastSeller = sellerID
	return m.deleteFollowErr
}

// Métodos não usados nesses testes
func (m *mockFollowRepo) CreateUser(user *domain.User) error         { return nil }
func (m *mockFollowRepo) GetFollowersCount(userID uint) (int, error) { return 0, nil }
func (m *mockFollowRepo) GetFollowerList(userID uint, order string) ([]domain.User, error) {
	return nil, nil
}
func (m *mockFollowRepo) GetFollowingList(userID uint, order string) ([]domain.User, error) {
	return nil, nil
}
func (m *mockFollowRepo) ListUsers() ([]domain.User, error)           { return nil, nil }
func (m *mockFollowRepo) UpdateUser(id uint, user *domain.User) error { return nil }

func TestFollowService_Execute_SelfFollow(t *testing.T) {
	repo := &mockFollowRepo{exists: map[uint]bool{1: true}}
	svc := NewFollowService(repo)

	err := svc.Execute(1, 1)
	if err != domain.ErrSelfFollow {
		t.Fatalf("expected ErrSelfFollow, got %v", err)
	}
}

func TestFollowService_Execute_UserNotFound(t *testing.T) {
	repo := &mockFollowRepo{exists: map[uint]bool{1: true, 2: false}}
	svc := NewFollowService(repo)

	err := svc.Execute(1, 2)
	if err != domain.ErrUserNotFound {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestFollowService_Execute_TargetNotSeller(t *testing.T) {
	repo := &mockFollowRepo{
		exists: map[uint]bool{1: true, 2: true},
		users:  map[uint]*domain.User{2: {ID: 2, IsSeller: false}},
	}
	svc := NewFollowService(repo)

	err := svc.Execute(1, 2)
	if err != domain.ErrNotASeller {
		t.Fatalf("expected ErrNotASeller, got %v", err)
	}
}

func TestFollowService_Execute_OK(t *testing.T) {
	repo := &mockFollowRepo{
		exists: map[uint]bool{1: true, 2: true},
		users:  map[uint]*domain.User{2: {ID: 2, IsSeller: true}},
	}
	svc := NewFollowService(repo)

	err := svc.Execute(1, 2)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if !repo.createFollowCalled {
		t.Fatalf("expected CreateFollow called")
	}
}

func TestFollowService_Unfollow_OK(t *testing.T) {
	repo := &mockFollowRepo{
		exists: map[uint]bool{1: true, 2: true},
		users:  map[uint]*domain.User{2: {ID: 2, IsSeller: true}},
	}
	svc := NewFollowService(repo)

	err := svc.Unfollow(1, 2)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if !repo.deleteFollowCalled {
		t.Fatalf("expected DeleteFollow called")
	}
}

func TestFollowService_Unfollow_TargetNotSeller(t *testing.T) {
	repo := &mockFollowRepo{
		exists: map[uint]bool{1: true, 2: true},
		users:  map[uint]*domain.User{2: {ID: 2, IsSeller: false}},
	}
	svc := NewFollowService(repo)

	err := svc.Unfollow(1, 2)
	if err != domain.ErrNotASeller {
		t.Fatalf("expected ErrNotASeller, got %v", err)
	}
}

func TestFollowService_Execute_FindByIDError(t *testing.T) {
	repo := &mockFollowRepo{
		exists: map[uint]bool{1: true, 2: true},
		users:  map[uint]*domain.User{}, // não tem o 2 => ErrUserNotFound
	}
	svc := NewFollowService(repo)

	err := svc.Execute(1, 2)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func (m *mockFollowRepo) GetUserByName(name string) (*userDomain.User, error) {
	return nil, nil
}
