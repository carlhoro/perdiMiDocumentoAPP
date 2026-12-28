package proxies

import (
	"context"
	"strings"
	"unicode/utf8"

	"perdimidocumento/src/domain/models"
	"perdimidocumento/src/domain/ports"
)

type DocumentSearchProxy struct {
	Subject ports.IDocumentSearcher
}

func (p DocumentSearchProxy) Search(ctx context.Context, number string) ([]models.Document, error) {
	number = strings.TrimSpace(number)
	if number == "" || utf8.RuneCountInString(number) > 200 {
		return nil, models.ErrInvalidDocumentNumber
	}
	return p.Subject.Search(ctx, number)
}
