package auth

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/utilisateur"
)

const comptesParPage = 30

var (
	rolesPossibles  = []models.Role{models.RoleClient, models.RoleProprietaire, models.RoleEquipe, models.RoleAdmin}
	errSoiMeme      = models.Conflit("soi_meme", "Vous ne pouvez pas changer votre propre compte ici.")
	errDernierAdmin = models.Conflit("dernier_admin", "C'est le dernier admin actif. Nommez d'abord un autre admin.")
	errRoleInvalide = models.Invalide("role_invalide", "Choisissez client, propriétaire, équipe ou admin.")
)

// ListerComptes : filtres facultatifs, 30 comptes par page.
func (s *Service) ListerComptes(ctx context.Context, role, statut, recherche string, page int) (models.ListeComptes, error) {
	if !slices.Contains(rolesPossibles, models.Role(role)) {
		role = ""
	}
	if statut != "actifs" && statut != "desactives" {
		statut = ""
	}
	f := depot.FiltreComptes{Role: role, Statut: statut, Recherche: recherche, Limite: comptesParPage, Decalage: (page - 1) * comptesParPage}
	total, err := s.depot.CompterComptes(ctx, f)
	if err != nil {
		return models.ListeComptes{}, err
	}
	comptes, err := s.depot.ListerComptes(ctx, f)
	if err != nil {
		return models.ListeComptes{}, err
	}
	return models.ListeComptes{Comptes: comptes, Total: total, Page: page, Pages: max(1, (total+comptesParPage-1)/comptesParPage)}, nil
}

// ChangerRole : l'admin donne n'importe quel rôle, sauf à lui-même, et garde toujours un admin actif.
func (s *Service) ChangerRole(ctx context.Context, auteur models.Utilisateur, id uuid.UUID, role models.Role) error {
	if !slices.Contains(rolesPossibles, role) {
		return errRoleInvalide
	}
	if auteur.ID == id {
		return errSoiMeme
	}
	return s.appliquer(ctx, id, func() (bool, error) { return s.depot.ChangerRole(ctx, id, role) })
}

// ChangerActif : un compte désactivé ne peut plus se connecter et ses sessions sont fermées.
func (s *Service) ChangerActif(ctx context.Context, auteur models.Utilisateur, id uuid.UUID, actif bool) error {
	if auteur.ID == id {
		return errSoiMeme
	}
	return s.appliquer(ctx, id, func() (bool, error) { return s.depot.ChangerActif(ctx, id, actif) })
}

// appliquer distingue, quand rien n'a changé, un compte absent du dernier admin actif.
func (s *Service) appliquer(ctx context.Context, id uuid.UUID, changer func() (bool, error)) error {
	fait, err := changer()
	if err != nil || fait {
		return err
	}
	u, err := s.depot.ParID(ctx, id)
	if err != nil {
		return err
	}
	if u == nil {
		return errCompte
	}
	return errDernierAdmin
}
