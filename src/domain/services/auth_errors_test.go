package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"perdimidocumento/src/domain/models"
	"perdimidocumento/src/domain/ports"
)

type authUsersStub struct {
	create func(context.Context, string, string) error
	lookup func(context.Context, string) (models.User, error)
}

func (s authUsersStub) CreateUser(ctx context.Context, username, hash string) error {
	return s.create(ctx, username, hash)
}

func (s authUsersStub) UserByName(ctx context.Context, username string) (models.User, error) {
	return s.lookup(ctx, username)
}

type authSessionsStub struct {
	create func(context.Context, int64, string, time.Time) error
	lookup func(context.Context, string) (models.User, error)
	delete func(context.Context, string) error
}

func (s authSessionsStub) CreateSession(ctx context.Context, id int64, token string, expiry time.Time) error {
	return s.create(ctx, id, token, expiry)
}

func (s authSessionsStub) UserBySession(ctx context.Context, token string) (models.User, error) {
	return s.lookup(ctx, token)
}

func (s authSessionsStub) DeleteSession(ctx context.Context, token string) error {
	return s.delete(ctx, token)
}

type authHasherStub struct {
	hashErr error
}

func (s authHasherStub) Hash(string) (string, error)  { return "hash", s.hashErr }
func (s authHasherStub) Compare(string, string) error { return nil }

type authTokensStub struct {
	newErr error
}

func (s authTokensStub) New() (string, error)     { return "token", s.newErr }
func (s authTokensStub) Hash(token string) string { return "hash:" + token }

func TestRegisterPropagatesFailures(t *testing.T) {
	hashErr := errors.New("hash falló")
	t.Run("error de hash no crea usuario", func(t *testing.T) {
		called := false
		service := AuthService{
			Hasher: authHasherStub{hashErr: hashErr},
			Users: authUsersStub{create: func(context.Context, string, string) error {
				called = true
				return nil
			}},
		}
		if err := service.Register(context.Background(), "ana", "clave"); !errors.Is(err, hashErr) || called {
			t.Fatalf("error: %v, repositorio invocado: %v", err, called)
		}
	})
	t.Run("conflicto del repositorio", func(t *testing.T) {
		service := AuthService{
			Hasher: authHasherStub{},
			Users: authUsersStub{create: func(_ context.Context, username, hash string) error {
				if username != "ana" || hash != "hash" {
					t.Fatalf("usuario=%q hash=%q", username, hash)
				}
				return ports.ErrConflict
			}},
		}
		if err := service.Register(context.Background(), "ana", "clave"); !errors.Is(err, ports.ErrConflict) {
			t.Fatalf("conflicto esperado: %v", err)
		}
	})
}

func TestLoginPropagatesDependencyFailures(t *testing.T) {
	for _, step := range []string{"usuario", "token", "sesion"} {
		t.Run(step, func(t *testing.T) {
			expected := errors.New("dependencia no disponible")
			sessionCalls := 0
			service := AuthService{
				Users: authUsersStub{lookup: func(context.Context, string) (models.User, error) {
					if step == "usuario" {
						return models.User{}, expected
					}
					return models.User{ID: 8, PasswordHash: "hash"}, nil
				}},
				Hasher: authHasherStub{},
				Tokens: authTokensStub{},
				Sessions: authSessionsStub{create: func(_ context.Context, userID int64, token string, _ time.Time) error {
					sessionCalls++
					if userID != 8 || token != "hash:token" {
						t.Fatalf("sesión: usuario=%d token=%q", userID, token)
					}
					return expected
				}},
			}
			if step == "token" {
				service.Tokens = authTokensStub{newErr: expected}
			}
			session, err := service.Login(context.Background(), "ana", "clave")
			if !errors.Is(err, expected) || session.Token != "" {
				t.Fatalf("sesión: %+v, error: %v", session, err)
			}
			if (sessionCalls == 1) != (step == "sesion") {
				t.Fatalf("llamadas para guardar sesión: %d", sessionCalls)
			}
		})
	}
}

func TestSessionOperationsPropagateErrors(t *testing.T) {
	expected := errors.New("sesiones no disponibles")
	service := AuthService{
		Tokens: authTokensStub{},
		Sessions: authSessionsStub{
			lookup: func(_ context.Context, token string) (models.User, error) {
				if token != "hash:token" {
					t.Fatalf("token de consulta: %q", token)
				}
				return models.User{}, expected
			},
			delete: func(_ context.Context, token string) error {
				if token != "hash:token" {
					t.Fatalf("token de cierre: %q", token)
				}
				return expected
			},
		},
	}
	if _, err := service.UserByToken(context.Background(), "token"); !errors.Is(err, expected) {
		t.Fatalf("error de consulta: %v", err)
	}
	if err := service.Logout(context.Background(), "token"); !errors.Is(err, expected) {
		t.Fatalf("error de cierre: %v", err)
	}
}
