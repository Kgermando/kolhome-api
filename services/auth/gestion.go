package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/utilisateur"
)

var errCompte = models.Introuvable("compte_introuvable", "Ce compte n'existe pas.")

// PremierAdmin crée le compte de l'équipe au premier démarrage. Ensuite, les variables ADMIN_* ne servent plus.
func (s *Service) PremierAdmin(ctx context.Context, nom, telephone, motDePasse string) error {
	if telephone == "" || motDePasse == "" {
		return nil
	}
	existe, err := s.depot.AdminExiste(ctx)
	if err != nil || existe {
		return err
	}
	nom, numero, err := identite(nom, telephone)
	if err != nil {
		return err
	}
	if err := motDePasseValide(motDePasse); err != nil {
		return err
	}
	if _, err := s.depot.Creer(ctx, models.RoleAdmin, nom, numero, hacher(motDePasse), models.Francais); err != nil {
		return err
	}
	slog.Info("compte admin créé")
	return nil
}

func (s *Service) Lister(ctx context.Context, role, recherche string) ([]models.Utilisateur, error) {
	return s.depot.Lister(ctx, role, recherche)
}

// CreerCompte crée un propriétaire, un membre de l'équipe ou un autre admin. Il renvoie un mot de passe
// provisoire, montré une seule fois à l'admin.
func (s *Service) CreerCompte(ctx context.Context, role models.Role, nom, telephone string) (models.Utilisateur, string, error) {
	if role != models.RoleProprietaire && role != models.RoleEquipe && role != models.RoleAdmin {
		return models.Utilisateur{}, "", models.Invalide("role_invalide", "Choisissez propriétaire, équipe ou admin.")
	}
	nom, numero, err := identite(nom, telephone)
	if err != nil {
		return models.Utilisateur{}, "", err
	}
	provisoire := motDePasseProvisoire()
	u, err := s.depot.Creer(ctx, role, nom, numero, hacher(provisoire), models.Francais)
	if errors.Is(err, depot.ErrTelephonePris) {
		return u, "", models.Conflit("telephone_pris", "Un compte existe déjà avec ce numéro. Cherchez-le dans la liste.")
	}
	return u, provisoire, err
}

func (s *Service) DevenirProprietaire(ctx context.Context, id uuid.UUID) error {
	return s.depot.DevenirProprietaire(ctx, id)
}

// Reinitialiser aide un compte, admin compris, qui a oublié son mot de passe. L'admin change
// le sien lui-même, dans « Mon compte ».
func (s *Service) Reinitialiser(ctx context.Context, auteur models.Utilisateur, id uuid.UUID) (string, error) {
	if auteur.ID == id {
		return "", errSoiMeme
	}
	u, err := s.depot.ParID(ctx, id)
	if err != nil {
		return "", err
	}
	if u == nil {
		return "", errCompte
	}
	provisoire := motDePasseProvisoire()
	if err := s.depot.ChangerMotDePasse(ctx, id, hacher(provisoire), nil); err != nil {
		return "", err
	}
	s.limiteur.reussite(u.Telephone)
	return provisoire, nil
}

// ChangerMotDePasse garde ouverte la session en cours et ferme toutes les autres.
func (s *Service) ChangerMotDePasse(ctx context.Context, u models.Utilisateur, jeton, ancien, nouveau string) error {
	if s.limiteur.bloque(u.Telephone, time.Now()) {
		return errTropDEssais
	}
	_, hash, err := s.depot.ParTelephone(ctx, u.Telephone)
	if err != nil {
		return err
	}
	if len(ancien) > 4*motDePasseMax || !verifier(ancien, hash) {
		s.limiteur.echec(u.Telephone, time.Now())
		return models.Invalide("ancien_incorrect", "Le mot de passe actuel est incorrect.")
	}
	if err := motDePasseValide(nouveau); err != nil {
		return err
	}
	return s.depot.ChangerMotDePasse(ctx, u.ID, hacher(nouveau), empreinte(jeton))
}

// Facile à dicter au téléphone : sans 0, o, 1, i ni l.
const alphabetProvisoire = "abcdefghjkmnpqrstuvwxyz23456789"

func motDePasseProvisoire() string {
	octets := make([]byte, 10)
	rand.Read(octets)
	for i, o := range octets {
		octets[i] = alphabetProvisoire[int(o)%len(alphabetProvisoire)]
	}
	return string(octets[:5]) + "-" + string(octets[5:])
}
