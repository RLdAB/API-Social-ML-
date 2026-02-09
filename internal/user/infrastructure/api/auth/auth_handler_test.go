package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	userDomain "github.com/RLdAB/API-Social-ML/internal/user/domain"
)

type fakeAuthService struct {
	user *userDomain.User
	err  error
}

func (f *fakeAuthService) Authenticate(name, password string) (*userDomain.User, error) {
	return f.user, f.err
}

func TestAuthHandlers_Login_InvalidJSON(t *testing.T) {
	h := NewAuthHandlers(&fakeAuthService{})

	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString("{invalid}"))
	rr := httptest.NewRecorder()

	h.Login(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d. body=%s", rr.Code, rr.Body.String())
	}
}

func TestAuthHandlers_Login_InvalidCredentials(t *testing.T) {
	h := NewAuthHandlers(&fakeAuthService{err: userDomain.ErrInvalidCredentials})

	body, _ := json.Marshal(LoginRequest{Name: "Maria", Password: "errado"})
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	h.Login(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d. body=%s", rr.Code, rr.Body.String())
	}

}

func TestAuthHandlers_Login_Sucess(t *testing.T) {
	u := &userDomain.User{ID: 1, Name: "Maria", IsSeller: false, Password: "123"}
	h := NewAuthHandlers(&fakeAuthService{user: u})

	body, _ := json.Marshal(LoginRequest{Name: "Maria", Password: "123"})
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	h.Login(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d. body=%s", rr.Code, rr.Body.String())
	}

	// nāo pode vazar password
	if bytes.Contains(rr.Body.Bytes(), []byte("password")) {
		t.Fatalf("response leaked password: %s", rr.Body.String())
	}

	// check do JSON
	var resp LoginResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if resp.Message != "authenticated" {
		t.Fatalf("unexpected message: %s", resp.Message)
	}
	if resp.User.ID != 1 || resp.User.Name != "Maria" {
		t.Fatalf("unexpected user payload: %+v", resp.User)
	}
}
