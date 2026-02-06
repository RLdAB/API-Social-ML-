package persistence

import (
	"testing"

	userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}

	if err := db.AutoMigrate(&userDomain.User{}, &userDomain.Follow{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	return db
}

func TestGormUserRepository_CreateUser_And_FindByID(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository(db)

	u := &userDomain.User{Name: "Alice", IsSeller: true}
	if err := repo.CreateUser(u); err != nil {
		t.Fatalf("CreateUser error: %v", err)
	}
	if u.ID == 0 {
		t.Fatalf("expected generated ID")
	}

	found, err := repo.FindByID(u.ID)
	if err != nil {
		t.Fatalf("FindByID error: %v", err)
	}
	if found.Name != "Alice" {
		t.Fatalf("expected Alice, got %s", found.Name)
	}
}

func TestGormUserRepository_UserExists(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository(db)

	u := &userDomain.User{Name: "Bob", IsSeller: false}
	_ = repo.CreateUser(u)

	if !repo.UserExists(u.ID) {
		t.Fatalf("expected true for existing user")
	}
	if repo.UserExists(99999) {
		t.Fatalf("expected false for non-existing user")
	}
}

func TestGormUserRepository_ListUsers(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository(db)

	_ = repo.CreateUser(&userDomain.User{Name: "A", IsSeller: false})
	_ = repo.CreateUser(&userDomain.User{Name: "B", IsSeller: true})

	users, err := repo.ListUsers()
	if err != nil {
		t.Fatalf("ListUsers error: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}

func TestGormUserRepository_UpdateUser(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository(db)

	u := &userDomain.User{Name: "Old", IsSeller: false}
	_ = repo.CreateUser(u)

	err := repo.UpdateUser(u.ID, &userDomain.User{Name: "New", IsSeller: true})
	if err != nil {
		t.Fatalf("UpdateUser error: %v", err)
	}

	found, err := repo.FindByID(u.ID)
	if err != nil {
		t.Fatalf("FindByID error: %v", err)
	}
	if found.Name != "New" || !found.IsSeller {
		t.Fatalf("expected updated values, got name=%s isSeller=%v", found.Name, found.IsSeller)
	}
}

func TestGormUserRepository_CreateFollow_And_Count(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository(db)

	follower := &userDomain.User{Name: "Follower", IsSeller: false}
	seller := &userDomain.User{Name: "Seller", IsSeller: true}
	_ = repo.CreateUser(follower)
	_ = repo.CreateUser(seller)

	if err := repo.CreateFollow(follower.ID, seller.ID); err != nil {
		t.Fatalf("CreateFollow error: %v", err)
	}

	count, err := repo.GetFollowersCount(seller.ID)
	if err != nil {
		t.Fatalf("GetFollowersCount error: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1, got %d", count)
	}

	// cleanup: unfollow
	if err := repo.DeleteFollow(follower.ID, seller.ID); err != nil {
		t.Fatalf("DeleteFollow error: %v", err)
	}

	count2, _ := repo.GetFollowersCount(seller.ID)
	if count2 != 0 {
		t.Fatalf("expected 0 after delete, got %d", count2)
	}
}

func TestGormUserRepository_GetFollowerList_NameAsc(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository(db)

	seller := &userDomain.User{Name: "Seller", IsSeller: true}
	f1 := &userDomain.User{Name: "Carlos", IsSeller: false}
	f2 := &userDomain.User{Name: "Ana", IsSeller: false}

	_ = repo.CreateUser(seller)
	_ = repo.CreateUser(f1)
	_ = repo.CreateUser(f2)

	_ = repo.CreateFollow(f1.ID, seller.ID)
	_ = repo.CreateFollow(f2.ID, seller.ID)

	list, err := repo.GetFollowerList(seller.ID, "name_asc")
	if err != nil {
		t.Fatalf("GetFollowerList error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 followers, got %d", len(list))
	}

	// name_asc: Ana, Carlos
	if list[0].Name != "Ana" || list[1].Name != "Carlos" {
		t.Fatalf("expected order [Ana, Carlos], got [%s, %s]", list[0].Name, list[1].Name)
	}
}

func TestGormUserRepository_GetFollowerList_InvalidOrder(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository(db)

	seller := &userDomain.User{Name: "Seller", IsSeller: true}
	f1 := &userDomain.User{Name: "Ana", IsSeller: false}

	_ = repo.CreateUser(seller)
	_ = repo.CreateUser(f1)
	_ = repo.CreateFollow(f1.ID, seller.ID)

	_, err := repo.GetFollowerList(seller.ID, "invalid")
	if err == nil {
		t.Fatalf("expected error for invalid order, got nil")
	}
}

func TestGormUserRepository_GetFollowingList_NameDesc(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository(db)

	follower := &userDomain.User{Name: "Follower", IsSeller: false}
	s1 := &userDomain.User{Name: "Zeca Shop", IsSeller: true}
	s2 := &userDomain.User{Name: "Ana Store", IsSeller: true}

	_ = repo.CreateUser(follower)
	_ = repo.CreateUser(s1)
	_ = repo.CreateUser(s2)

	_ = repo.CreateFollow(follower.ID, s1.ID)
	_ = repo.CreateFollow(follower.ID, s2.ID)

	list, err := repo.GetFollowingList(follower.ID, "name_desc")
	if err != nil {
		t.Fatalf("GetFollowingList error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 following, got %d", len(list))
	}

	// name_desc: Zeca Shop, Ana Store
	if list[0].Name != "Zeca Shop" || list[1].Name != "Ana Store" {
		t.Fatalf("expected order [Zeca Shop, Ana Store], got [%s, %s]", list[0].Name, list[1].Name)
	}
}

func TestGormUserRepository_CreateFollow_Duplicate(t *testing.T) {
	db := newTestDB(t)
	repo := NewUserRepository(db)

	follower := &userDomain.User{Name: "Follower", IsSeller: false}
	seller := &userDomain.User{Name: "Seller", IsSeller: true}
	_ = repo.CreateUser(follower)
	_ = repo.CreateUser(seller)

	err := repo.CreateFollow(follower.ID, seller.ID)
	if err != nil {
		t.Fatalf("expected first CreateFollow ok, got %v", err)
	}

	err = repo.CreateFollow(follower.ID, seller.ID)
	if err != userDomain.ErrAlreadyFollowing {
		t.Fatalf("expected ErrAlreadyFollowing, got %v", err)
	}
}
