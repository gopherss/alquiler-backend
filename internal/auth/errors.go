package auth

import "errors"

var (
	ErrValidation         = errors.New("datos inválidos")
	ErrEmailInUse         = errors.New("el correo ya está registrado")
	ErrInvalidCredentials = errors.New("credenciales inválidas")
	ErrUserDisabled       = errors.New("usuario deshabilitado")
	ErrForbidden          = errors.New("acceso denegado")
)
