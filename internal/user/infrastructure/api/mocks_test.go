package api

import (
	postDomain "github.com/RLdAB/API-Social-ML/internal/post/domain"
	userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"
)

// mockPostRepo implementa PostRepository só para instanciar UserService nos testes.
type mockPostRepo struct{}

func (m *mockPostRepo) CreatePost(post *postDomain.Post) error                { return nil }
func (m *mockPostRepo) GetPostsByUser(userID uint) ([]postDomain.Post, error) { return nil, nil }
func (m *mockPostRepo) GetRecentFollowedPosts(followerID uint, weeks int, order string) ([]postDomain.Post, error) {
	return nil, nil
}
func (m *mockPostRepo) CountPromotionsBySeller(sellerID uint) (int, error) { return 0, nil }
func (m *mockPostRepo) GetRecentPromoPosts(userID uint, weeks int) ([]postDomain.Post, error) {
	return nil, nil
}
func (m *mockPostRepo) GetPromoPostsBySeller(sellerID uint) ([]postDomain.Post, error) {
	return nil, nil
}

type mockUserRepo struct {
	created   []*userDomain.User
	createErr error

	usersByID map[uint]*userDomain.User
	findErr   error

	listUsers []userDomain.User

	updateErr error

	// follow related
	exists map[uint]bool

	createFollowErr error
	deleteFollowErr error

	followersCount int
}

func (m *mockUserRepo) CreateUser(user *userDomain.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.created = append(m.created, user)
	// simula persistência
	if m.usersByID != nil && user.ID != 0 {
		m.usersByID[user.ID] = user
	}
	return nil
}

func (m *mockUserRepo) FindByID(id uint) (*userDomain.User, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	if m.usersByID == nil {
		return nil, userDomain.ErrUserNotFound
	}
	u, ok := m.usersByID[id]
	if !ok {
		return nil, userDomain.ErrUserNotFound
	}
	return u, nil
}

func (m *mockUserRepo) UserExists(id uint) bool {
	if m.exists == nil {
		return false
	}
	return m.exists[id]
}

func (m *mockUserRepo) CreateFollow(followerID, sellerID uint) error {
	return m.createFollowErr
}

func (m *mockUserRepo) DeleteFollow(followerID, sellerID uint) error {
	return m.deleteFollowErr
}

func (m *mockUserRepo) GetFollowersCount(userID uint) (int, error) {
	return m.followersCount, nil
}

func (m *mockUserRepo) GetFollowerList(userID uint, order string) ([]userDomain.User, error) {
	return []userDomain.User{}, nil
}

func (m *mockUserRepo) GetFollowingList(userID uint, order string) ([]userDomain.User, error) {
	return []userDomain.User{}, nil
}

func (m *mockUserRepo) ListUsers() ([]userDomain.User, error) {
	if m.listUsers != nil {
		return m.listUsers, nil
	}
	return []userDomain.User{}, nil
}

func (m *mockUserRepo) UpdateUser(id uint, user *userDomain.User) error {
	return m.updateErr
}

func (m *mockUserRepo) GetUserByName(name string) (*userDomain.User, error) {
	return nil, nil
}
