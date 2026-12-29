package models

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestDocumentFactoryOptionalContactPhone(t *testing.T) {
	for _, tc := range []struct {
		name, phone, want string
		invalid           bool
	}{
		{name: "omitido"},
		{name: "solo espacios", phone: " \t "},
		{name: "normalizado", phone: "  +57 123  ", want: "+57 123"},
		{name: "200 caracteres Unicode", phone: strings.Repeat("á", 200), want: strings.Repeat("á", 200)},
		{name: "201 caracteres Unicode", phone: strings.Repeat("á", 201), invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := (DocumentFactory{}).Create("001", "id", "Ana", "Oficina", 0, tc.phone)
			if tc.invalid {
				if !errors.Is(err, ErrInvalidDocument) {
					t.Fatalf("error esperado de validación, obtenido: %v", err)
				}
				return
			}
			if err != nil || doc.ContactPhone != tc.want || doc.ReportedBy != 0 {
				t.Fatalf("documento: %+v, error: %v", doc, err)
			}
		})
	}
}

func TestDocumentFactoryRequiredFieldsLength(t *testing.T) {
	for index, name := range []string{"numero", "tipo", "titular", "direccion"} {
		for _, length := range []int{200, 201} {
			t.Run(fmt.Sprintf("%s/%d", name, length), func(t *testing.T) {
				fields := [4]string{"001", "id", "Ana", "Oficina"}
				fields[index] = " " + strings.Repeat("á", length) + " "
				doc, err := (DocumentFactory{}).Create(fields[0], fields[1], fields[2], fields[3], 1, "")
				if length == 201 {
					if !errors.Is(err, ErrInvalidDocument) {
						t.Fatalf("error esperado para 201 caracteres: %v", err)
					}
					return
				}
				values := [4]string{doc.Number, doc.Type, doc.OwnerName, doc.Address}
				if err != nil || values[index] != strings.Repeat("á", 200) {
					t.Fatalf("documento: %+v, error: %v", doc, err)
				}
			})
		}
	}
}
