// Package journal garde la trace des connexions et des changements faits dans KolHome.
package journal

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/journal"
)

const parPage = 50

// Types de lignes qu'on peut filtrer.
const (
	TypeConnexions = "connexions"
	TypeActions    = "actions"
)

type Service struct{ depot *depot.Repository }

func New(d *depot.Repository) *Service { return &Service{depot: d} }

// Noter écrit une ligne. Une panne du journal ne doit pas faire échouer l'action : elle est seulement signalée.
func (s *Service) Noter(ctx context.Context, n depot.Nouvelle) {
	if err := s.depot.Ajouter(context.WithoutCancel(ctx), n); err != nil {
		slog.Error("journal des actions : écriture impossible", "action", n.Action, "erreur", err)
	}
}

// Lister renvoie une page du journal, la plus récente d'abord.
func (s *Service) Lister(ctx context.Context, compte *uuid.UUID, type_ string, page int) (models.ListeJournal, error) {
	if type_ != TypeConnexions && type_ != TypeActions {
		type_ = ""
	}
	f := depot.Filtre{Compte: compte, Type: type_, Limite: parPage, Decalage: (page - 1) * parPage}
	total, err := s.depot.Compter(ctx, f)
	if err != nil {
		return models.ListeJournal{}, err
	}
	entrees, err := s.depot.Lister(ctx, f)
	if err != nil {
		return models.ListeJournal{}, err
	}
	return models.ListeJournal{Entrees: entrees, Total: total, Page: page, Pages: max(1, (total+parPage-1)/parPage)}, nil
}
