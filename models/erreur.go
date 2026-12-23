package models

import "net/http"

// ErreurMetier est un refus prévu, à montrer au client. Code est stable, Message est en français.
type ErreurMetier struct {
	Statut  int
	Code    string
	Message string
}

func (e ErreurMetier) Error() string { return e.Code + " : " + e.Message }

func Invalide(code, message string) error {
	return ErreurMetier{http.StatusUnprocessableEntity, code, message}
}

func Conflit(code, message string) error {
	return ErreurMetier{http.StatusConflict, code, message}
}

func Introuvable(code, message string) error {
	return ErreurMetier{http.StatusNotFound, code, message}
}
