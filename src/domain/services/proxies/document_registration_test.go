package proxies

import (
	"context"
	"errors"
	"strings"
	"testing"

	"perdimidocumento/src/domain/models"
)

type registrationFunc func(context.Context, int64, string, string, string, string, string) (models.Document, error)

func (f registrationFunc) Register(ctx context.Context, userID int64, number, kind, owner, address, phone string) (models.Document, error) {
	return f(ctx, userID, number, kind, owner, address, phone)
}

type auditFunc func(context.Context, int64, string) error

func (f auditFunc) LogRejectedDocument(ctx context.Context, userID int64, number string) error {
	return f(ctx, userID, number)
}

func TestRegistrationProxyForwardsAnonymousContact(t *testing.T) {
	proxy := DocumentRegistrationProxy{
		Factory: models.DocumentFactory{},
		Subject: registrationFunc(func(_ context.Context, userID int64, number, kind, owner, address, phone string) (models.Document, error) {
			if userID != 0 || number != "001" || kind != "id" || owner != "Ana" || address != "Oficina" || phone != "+57 123" {
				t.Fatalf("datos delegados: %d %q %q %q %q %q", userID, number, kind, owner, address, phone)
			}
			return models.Document{ID: 7, ContactPhone: phone}, nil
		}),
		Auditor: auditFunc(func(context.Context, int64, string) error {
			t.Fatal("no debe auditar un registro válido como rechazo")
			return nil
		}),
	}
	doc, err := proxy.Register(context.Background(), 0, " 001 ", " id ", " Ana ", " Oficina ", " +57 123 ")
	if err != nil || doc.ID != 7 || doc.ContactPhone != "+57 123" {
		t.Fatalf("documento: %+v, error: %v", doc, err)
	}
}

func TestRegistrationProxyAuditsAnonymousInvalidPhone(t *testing.T) {
	called := false
	proxy := DocumentRegistrationProxy{
		Factory: models.DocumentFactory{},
		Subject: registrationFunc(func(context.Context, int64, string, string, string, string, string) (models.Document, error) {
			t.Fatal("no debe delegar un documento inválido")
			return models.Document{}, nil
		}),
		Auditor: auditFunc(func(_ context.Context, userID int64, number string) error {
			called = true
			if userID != 0 || number != "001" {
				t.Fatalf("auditoría: usuario=%d número=%q", userID, number)
			}
			return nil
		}),
	}
	_, err := proxy.Register(context.Background(), 0, " 001 ", "id", "Ana", "Oficina", strings.Repeat("á", 201))
	if !errors.Is(err, models.ErrInvalidDocument) || !called {
		t.Fatalf("error: %v, auditoría: %v", err, called)
	}
}

func TestRegistrationProxyPreservesAuditFailure(t *testing.T) {
	auditErr := errors.New("auditoría no disponible")
	proxy := DocumentRegistrationProxy{
		Factory: models.DocumentFactory{},
		Auditor: auditFunc(func(_ context.Context, userID int64, number string) error {
			if userID != 0 || number != strings.Repeat("á", 200) {
				t.Fatalf("auditoría: usuario=%d número=%q", userID, number)
			}
			return auditErr
		}),
	}
	_, err := proxy.Register(context.Background(), 0, " "+strings.Repeat("á", 201)+" ", "id", "Ana", "Oficina", "")
	if !errors.Is(err, auditErr) || errors.Is(err, models.ErrInvalidDocument) {
		t.Fatalf("error de auditoría esperado: %v", err)
	}
}
