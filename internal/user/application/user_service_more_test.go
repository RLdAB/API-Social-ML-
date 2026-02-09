package application

import (
	"errors"
	"testing"

	postDomain "github.com/RLdAB/API-Social-ML/internal/post/domain"
	userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"
)

// mock repos focados no UserService
type userRepoForUserService struct {
	users     map[uint]*userDomain.User
	list      []userDomain.User
	updateErr error
	listErr   error
	findErr   error
	exists    map[uint]bool
}

func (m *userRepoForUserService) CreateUser(user *userDomain.User) error { return nil }

func (m *userRepoForUserService) FindByID(id uint) (*userDomain.User, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	u, ok := m.users[id]
	if !ok {
		return nil, userDomain.ErrUserNotFound
	}
	return u, nil
}

func (m *userRepoForUserService) UserExists(id uint) bool {
	return m.exists[id]
}

func (m *userRepoForUserService) ListUsers() ([]userDomain.User, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.list, nil
}

func (m *userRepoForUserService) UpdateUser(id uint, user *userDomain.User) error {
	return m.updateErr
}

// stubs (não usados nesses testes)
func (m *userRepoForUserService) CreateFollow(followerID, sellerID uint) error { return nil }
func (m *userRepoForUserService) DeleteFollow(followerID, sellerID uint) error { return nil }
func (m *userRepoForUserService) GetFollowersCount(userID uint) (int, error)   { return 0, nil }
func (m *userRepoForUserService) GetFollowerList(userID uint, order string) ([]userDomain.User, error) {
	return nil, nil
}
func (m *userRepoForUserService) GetFollowingList(userID uint, order string) ([]userDomain.User, error) {
	return nil, nil
}

type postRepoForUserService struct {
	recentPosts []postDomain.Post
	recentErr   error

	promoCount int
	promoErr   error
}

func (m *postRepoForUserService) CreatePost(post *postDomain.Post) error { return nil }
func (m *postRepoForUserService) GetPostsByUser(userID uint) ([]postDomain.Post, error) {
	return nil, nil
}

func (m *postRepoForUserService) GetRecentFollowedPosts(followerID uint, weeks int, order string) ([]postDomain.Post, error) {
	return m.recentPosts, m.recentErr
}

func (m *postRepoForUserService) CountPromotionsBySeller(sellerID uint) (int, error) {
	return m.promoCount, m.promoErr
}

func (m *postRepoForUserService) GetRecentPromoPosts(userID uint, weeks int) ([]postDomain.Post, error) {
	return nil, nil
}
func (m *postRepoForUserService) GetPromoPostsBySeller(sellerID uint) ([]postDomain.Post, error) {
	return nil, nil
}

func TestUserService_ListUsers_OK(t *testing.T) {
	ur := &userRepoForUserService{
		list:   []userDomain.User{{ID: 1, Name: "A"}, {ID: 2, Name: "B"}},
		exists: map[uint]bool{},
		users:  map[uint]*userDomain.User{},
	}
	pr := &postRepoForUserService{}
	svc := NewUserService(ur, pr)

	users, err := svc.ListUsers()
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2, got %d", len(users))
	}
}

func TestUserService_GetUserByID_OK(t *testing.T) {
	ur := &userRepoForUserService{
		users:  map[uint]*userDomain.User{1: {ID: 1, Name: "A"}},
		exists: map[uint]bool{},
	}
	pr := &postRepoForUserService{}
	svc := NewUserService(ur, pr)

	u, err := svc.GetUserByID(1)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if u.Name != "A" {
		t.Fatalf("expected A, got %s", u.Name)
	}
}

func TestUserService_UpdateUser_InvalidName(t *testing.T) {
	ur := &userRepoForUserService{exists: map[uint]bool{}, users: map[uint]*userDomain.User{}}
	pr := &postRepoForUserService{}
	svc := NewUserService(ur, pr)

	err := svc.UpdateUser(1, &userDomain.User{Name: ""})
	if err != userDomain.ErrInvalidUser {
		t.Fatalf("expected ErrInvalidUser, got %v", err)
	}
}

func TestUserService_GetRecentFollowedPosts_UserNotFound(t *testing.T) {
	ur := &userRepoForUserService{exists: map[uint]bool{1: false}, users: map[uint]*userDomain.User{}}
	pr := &postRepoForUserService{}
	svc := NewUserService(ur, pr)

	_, err := svc.GetRecentFollowedPosts(1, 2, "date_desc")
	if err != userDomain.ErrUserNotFound {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestUserService_GetRecentFollowedPosts_OK(t *testing.T) {
	ur := &userRepoForUserService{exists: map[uint]bool{1: true}, users: map[uint]*userDomain.User{}}
	pr := &postRepoForUserService{
		recentPosts: []postDomain.Post{{ID: 1, UserID: 2}},
	}
	svc := NewUserService(ur, pr)

	posts, err := svc.GetRecentFollowedPosts(1, 2, "date_desc")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if len(posts) != 1 {
		t.Fatalf("expected 1, got %d", len(posts))
	}
}

func TestUserService_CountPromotionsBySeller_NotSeller(t *testing.T) {
	ur := &userRepoForUserService{
		users:  map[uint]*userDomain.User{1: {ID: 1, Name: "X", IsSeller: false}},
		exists: map[uint]bool{},
	}
	pr := &postRepoForUserService{promoCount: 10}
	svc := NewUserService(ur, pr)

	_, err := svc.CountPromotionsBySeller(1)
	if err != userDomain.ErrNotASeller {
		t.Fatalf("expected ErrNotASeller, got %v", err)
	}
}

func TestUserService_CountPromotionsBySeller_OK(t *testing.T) {
	ur := &userRepoForUserService{
		users:  map[uint]*userDomain.User{1: {ID: 1, Name: "X", IsSeller: true}},
		exists: map[uint]bool{},
	}
	pr := &postRepoForUserService{promoCount: 3}
	svc := NewUserService(ur, pr)

	n, err := svc.CountPromotionsBySeller(1)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if n != 3 {
		t.Fatalf("expected 3, got %d", n)
	}
}

func TestUserService_ListUsers_Error(t *testing.T) {
	ur := &userRepoForUserService{
		listErr: errors.New("boom"),
		exists:  map[uint]bool{},
		users:   map[uint]*userDomain.User{},
	}
	pr := &postRepoForUserService{}
	svc := NewUserService(ur, pr)

	_, err := svc.ListUsers()
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func (ur *userRepoForUserService) GetUserByName(name string) (*userDomain.User, error) {
	return nil, nil
}
