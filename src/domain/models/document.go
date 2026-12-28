package models

import (
	"errors"
	"time"
)

var ErrInvalidDocumentNumber = errors.New("Número obligatorio (máximo 200 caracteres)")

type Document struct {
	ID         int64
	Number     string
	Type       string
	OwnerName  string
	Address    string
	ReportedBy int64
	CreatedAt  time.Time
}
