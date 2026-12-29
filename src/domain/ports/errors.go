package ports

import "errors"

var ErrConflict = errors.New("ya existe")
var ErrNotFound = errors.New("no encontrado")
var ErrInvalidCredentials = errors.New("credenciales_incorrectas")
var ErrSubscriptionLimit = errors.New("límite de suscripciones alcanzado")
