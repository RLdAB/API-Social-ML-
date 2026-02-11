package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	userApp "github.com/RLdAB/API-Social-ML/internal/user/application"
	userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"
	"github.com/go-chi/chi/v5"
)

func newHandlersForTest(repo *mockUserRepo) *UserHandlers {
	if repo.exists == nil {
		repo.exists = map[uint]bool{}
	}
	postRepo := &mockPostRepo{}
	userSvc := userApp.NewUserService(repo, postRepo)
	followSvc := userApp.NewFollowService(repo)
	return NewUserHandlers(followSvc, userSvc, nil)
}

func TestListUsers_OK(t *testing.T) {
	repo := &mockUserRepo{
		listUsers: []userDomain.User{
			{ID: 1, Name: "A", IsSeller: false},
			{ID: 2, Name: "B", IsSeller: true},
		},
	}
	h := newHandlersForTest(repo)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rr := httptest.NewRecorder()

	h.ListUsers(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestGetUserByID_OK(t *testing.T) {
	repo := &mockUserRepo{
		usersByID: map[uint]*userDomain.User{
			1: {ID: 1, Name: "A", IsSeller: true},
		},
	}
	h := newHandlersForTest(repo)

	srv := httptest.NewServer(buildTestRouter(h))
	defer srv.Close()

	res, err := http.Get(srv.URL + "/users/1")
	if err != nil {
		t.Fatalf("http get: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	repo := &mockUserRepo{usersByID: map[uint]*userDomain.User{}}
	h := newHandlersForTest(repo)

	srv := httptest.NewServer(buildTestRouter(h))
	defer srv.Close()

	res, _ := http.Get(srv.URL + "/users/999")
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", res.StatusCode)
	}
}

func TestUpdateUser_InvalidBody(t *testing.T) {
	repo := &mockUserRepo{}
	h := newHandlersForTest(repo)

	srv := httptest.NewServer(buildTestRouter(h))
	defer srv.Close()

	res, _ := http.Post(srv.URL+"/users/1", "application/json", bytes.NewBuffer([]byte("{")))
	// Post vai bater em POST /users, então aqui não serve.
	// Vamos usar client com PUT:
	client := &http.Client{}
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/users/1", bytes.NewBuffer([]byte("{")))
	req.Header.Set("Content-Type", "application/json")
	res, _ = client.Do(req)

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.StatusCode)
	}
}

func TestGetFollowersCount_OK(t *testing.T) {
	repo := &mockUserRepo{followersCount: 3}
	repo.exists = map[uint]bool{1: true}

	h := newHandlersForTest(repo)

	srv := httptest.NewServer(buildTestRouter(h))
	defer srv.Close()

	res, _ := http.Get(srv.URL + "/users/1/followers/count")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
}

func TestFollowUser_OK(t *testing.T) {
	repo := &mockUserRepo{
		exists: map[uint]bool{1: true, 2: true},
		usersByID: map[uint]*userDomain.User{
			2: {ID: 2, Name: "Seller", IsSeller: true},
		},
	}
	h := newHandlersForTest(repo)

	srv := httptest.NewServer(buildTestRouter(h))
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/users/1/follow/2", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", res.StatusCode)
	}
}

func TestUnfollowUser_OK(t *testing.T) {
	repo := &mockUserRepo{
		exists: map[uint]bool{1: true, 2: true},
		usersByID: map[uint]*userDomain.User{
			2: {ID: 2, Name: "Seller", IsSeller: true},
		},
	}
	h := newHandlersForTest(repo)

	srv := httptest.NewServer(buildTestRouter(h))
	defer srv.Close()

	client := &http.Client{}
	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/users/1/follow/2", nil)
	res, _ := client.Do(req)

	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", res.StatusCode)
	}
}

func buildTestRouter(h *UserHandlers) http.Handler {
	r := chi.NewRouter()

	r.Route("/users", func(r chi.Router) {
		r.Get("/", h.ListUsers)
		r.Get("/{userId}", h.GetUserByID)
		r.Put("/{userId}", h.UpdateUser)

		r.Post("/{userId}/follow/{sellerId}", h.FollowUser)
		r.Delete("/{userId}/follow/{sellerId}", h.UnfollowUser)

		r.Get("/{userId}/followers/count", h.GetFollowersCount)
	})

	return r
}
