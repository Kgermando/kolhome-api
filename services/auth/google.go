package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/utilisateur"
	"github.com/kgermando/kolhome-api/services/google"
)

type ConnexionGoogle struct {
	Jeton string `json:"jeton"`
	// Telephone n'est demandé qu'à la première connexion : Google ne le donne pas.
	Telephone string        `json:"telephone"`
	Langue    models.Langue `json:"langue"`
}

var errGoogle = models.ErreurMetier{Statut: http.StatusUnauthorized, Code: "google_refuse", Message: "Google n'a pas confirmé votre compte. Réessayez."}

// Google connecte, ou crée le compte client à la première visite.
func (s *Service) Google(ctx context.Context, v *google.Verificateur, c ConnexionGoogle) (Session, error) {
	if !v.Actif() {
		return Session{}, models.ErreurMetier{Statut: http.StatusServiceUnavailable, Code: "google_indisponible", Message: "La connexion avec Google n'est pas ouverte."}
	}
	id, err := v.Verifier(ctx, c.Jeton)
	if errors.Is(err, google.ErrJeton) {
		return Session{}, errGoogle
	}
	if err != nil {
		return Session{}, err
	}
	u, err := s.depot.ParGoogle(ctx, id.Sub)
	if err != nil {
		return Session{}, err
	}
	if u != nil {
		return s.ouvrir(ctx, *u)
	}
	if c.Telephone == "" {
		return Session{}, models.Invalide("telephone_requis", "Indiquez votre numéro de téléphone pour finir.")
	}
	nom, telephone, err := identite(id.Nom, c.Telephone)
	if err != nil {
		return Session{}, err
	}
	if !id.EmailVerifie {
		id.Email = ""
	}
	if !c.Langue.Valide() {
		c.Langue = models.Francais
	}
	nouveau, err := s.depot.CreerGoogle(ctx, id.Sub, id.Email, nom, telephone, c.Langue)
	if errors.Is(err, depot.ErrTelephonePris) {
		// Lier ici permettrait de prendre le compte d'un autre avec son seul numéro.
		return Session{}, models.Conflit("telephone_pris", "Un compte existe déjà avec ce numéro. Connectez-vous avec votre mot de passe.")
	}
	if err != nil {
		return Session{}, err
	}
	return s.ouvrir(ctx, nouveau)
}
