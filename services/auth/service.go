// Package auth gère les comptes, les mots de passe et les sessions.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/utilisateur"
	"github.com/kgermando/kolhome-api/utils"
)

const (
	DureeSession = 90 * 24 * time.Hour
)

var (
	errIdentifiants  = models.ErreurMetier{Statut: http.StatusUnauthorized, Code: "identifiants_incorrects", Message: "Le numéro ou le mot de passe est incorrect."}
	errTelephonePris = models.Conflit("telephone_pris", "Un compte existe déjà avec ce numéro. Connectez-vous.")
	errTropDEssais   = models.ErreurMetier{Statut: http.StatusTooManyRequests, Code: "trop_d_essais", Message: "Trop d'essais. Réessayez dans 15 minutes."}
)

type Service struct {
	depot    *depot.Repository
	limiteur *limiteur
	// leurre : calculé aussi pour un numéro inconnu, afin que la durée de réponse ne le révèle pas.
	leurre string
}

func New(d *depot.Repository) *Service {
	return &Service{depot: d, limiteur: &limiteur{echecs: map[string][]time.Time{}}, leurre: hacher("leurre")}
}

type Inscription struct {
	Nom        string        `json:"nom"`
	Telephone  string        `json:"telephone"`
	MotDePasse string        `json:"motDePasse"`
	Langue     models.Langue `json:"langue"`
}

// Session porte le jeton en clair : il n'est connu que du client.
type Session struct {
	Utilisateur models.Utilisateur
	Jeton       string
}

func (s *Service) Inscrire(ctx context.Context, i Inscription) (Session, error) {
	nom, telephone, err := identite(i.Nom, i.Telephone)
	if err != nil {
		return Session{}, err
	}
	if err := motDePasseValide(i.MotDePasse); err != nil {
		return Session{}, err
	}
	if !i.Langue.Valide() {
		i.Langue = models.Francais
	}
	u, err := s.depot.Creer(ctx, models.RoleClient, nom, telephone, hacher(i.MotDePasse), i.Langue)
	if errors.Is(err, depot.ErrTelephonePris) {
		return Session{}, errTelephonePris
	}
	if err != nil {
		return Session{}, err
	}
	return s.ouvrir(ctx, u)
}

func (s *Service) Connecter(ctx context.Context, telephone, motDePasse string) (Session, error) {
	numero, ok := utils.Telephone(telephone)
	if !ok || len(motDePasse) > 4*motDePasseMax {
		return Session{}, errIdentifiants
	}
	if s.limiteur.bloque(numero, time.Now()) {
		return Session{}, errTropDEssais
	}
	u, hash, err := s.depot.ParTelephone(ctx, numero)
	if err != nil {
		return Session{}, err
	}
	if u == nil {
		hash = s.leurre
	}
	if !verifier(motDePasse, hash) || u == nil {
		s.limiteur.echec(numero, time.Now())
		return Session{}, errIdentifiants
	}
	s.limiteur.reussite(numero)
	return s.ouvrir(ctx, *u)
}

func (s *Service) ouvrir(ctx context.Context, u models.Utilisateur) (Session, error) {
	brut := make([]byte, 32)
	rand.Read(brut)
	jeton := base64.RawURLEncoding.EncodeToString(brut)
	err := s.depot.OuvrirSession(ctx, u.ID, empreinte(jeton), time.Now().Add(DureeSession))
	return Session{Utilisateur: u, Jeton: jeton}, err
}

// Reconnaitre renvoie nil si le jeton n'ouvre aucune session.
func (s *Service) Reconnaitre(ctx context.Context, jeton string) (*models.Utilisateur, error) {
	if jeton == "" {
		return nil, nil
	}
	return s.depot.ParSession(ctx, empreinte(jeton))
}

func (s *Service) Deconnecter(ctx context.Context, jeton string) error {
	return s.depot.FermerSession(ctx, empreinte(jeton))
}

func (s *Service) Nettoyer(ctx context.Context) error {
	s.limiteur.nettoyer(time.Now())
	return s.depot.NettoyerSessions(ctx)
}

func empreinte(jeton string) []byte {
	h := sha256.Sum256([]byte(jeton))
	return h[:]
}
