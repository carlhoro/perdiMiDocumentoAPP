package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"perdimidocumento/src/domain/models"
	"perdimidocumento/src/domain/ports"
)

type documentRepoFunc func(context.Context, models.Document) (models.Document, error)

func (f documentRepoFunc) RegisterDocument(ctx context.Context, doc models.Document) (models.Document, error) {
	return f(ctx, doc)
}

func TestDocumentRegistrationRejectsInvalidPhoneWithoutPersistence(t *testing.T) {
	called := false
	service := DocumentRegistrationService{
		Factory: models.DocumentFactory{},
		Repository: documentRepoFunc(func(context.Context, models.Document) (models.Document, error) {
			called = true
			return models.Document{}, nil
		}),
	}
	_, err := service.Register(context.Background(), 0, "001", "id", "Ana", "Oficina", strings.Repeat("1", 201))
	if !errors.Is(err, models.ErrInvalidDocument) || called {
		t.Fatalf("error: %v, repositorio invocado: %v", err, called)
	}
}

func TestDocumentRegistrationPropagatesRepositoryError(t *testing.T) {
	expected := errors.New("registro no disponible")
	service := DocumentRegistrationService{
		Factory: models.DocumentFactory{},
		Repository: documentRepoFunc(func(_ context.Context, doc models.Document) (models.Document, error) {
			if doc.ReportedBy != 0 || doc.ContactPhone != "123" {
				t.Fatalf("documento recibido: %+v", doc)
			}
			return models.Document{}, expected
		}),
	}
	_, err := service.Register(context.Background(), 0, "001", "id", "Ana", "Oficina", " 123 ")
	if !errors.Is(err, expected) {
		t.Fatalf("error esperado del repositorio: %v", err)
	}
}

type subscriptionRepoFunc func(context.Context, int64, string, int) error

func (f subscriptionRepoFunc) Subscribe(ctx context.Context, id int64, number string, limit int) error {
	return f(ctx, id, number, limit)
}

func TestSubscriptionPropagatesLimitRejection(t *testing.T) {
	service := SubscriptionService{Repository: subscriptionRepoFunc(func(_ context.Context, id int64, number string, limit int) error {
		if id != 3 || number != "001" || limit != MaxSubscriptions {
			t.Fatalf("suscripción: usuario=%d número=%q límite=%d", id, number, limit)
		}
		return ports.ErrSubscriptionLimit
	})}
	if err := service.Subscribe(context.Background(), 3, "001"); !errors.Is(err, ports.ErrSubscriptionLimit) {
		t.Fatalf("rechazo esperado: %v", err)
	}
}

type searchRepoFunc func(context.Context, string) ([]models.Document, error)

func (f searchRepoFunc) SearchDocuments(ctx context.Context, number string) ([]models.Document, error) {
	return f(ctx, number)
}

type notificationRepoFunc func(context.Context, int64) ([]models.Notification, error)

func (f notificationRepoFunc) FindNotificationsByUser(ctx context.Context, id int64) ([]models.Notification, error) {
	return f(ctx, id)
}

func TestReadersPropagateRepositoryErrors(t *testing.T) {
	expected := errors.New("lectura no disponible")
	search := DocumentSearchService{Repository: searchRepoFunc(func(_ context.Context, number string) ([]models.Document, error) {
		if number != "001" {
			t.Fatalf("número de búsqueda: %q", number)
		}
		return nil, expected
	})}
	if _, err := search.Search(context.Background(), "001"); !errors.Is(err, expected) {
		t.Fatalf("error de búsqueda: %v", err)
	}

	notifications := NotificationService{Repository: notificationRepoFunc(func(_ context.Context, id int64) ([]models.Notification, error) {
		if id != 3 {
			t.Fatalf("usuario: %d", id)
		}
		return nil, expected
	})}
	if _, err := notifications.ListNotifications(context.Background(), 3); !errors.Is(err, expected) {
		t.Fatalf("error de notificaciones: %v", err)
	}
}
