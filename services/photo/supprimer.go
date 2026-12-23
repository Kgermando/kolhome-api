package photo

import (
	"context"
	"log/slog"

	"github.com/kgermando/kolhome-api/services/stockage"
)

// Supprimer efface toutes les variantes d'une photo. Un échec laisse un fichier inutile, sans gêner personne.
func Supprimer(ctx context.Context, st stockage.Stockage, chemin string) {
	// Hors de la requête : la suppression continue même si le visiteur ferme la page.
	ctx = context.WithoutCancel(ctx)
	for _, cle := range Cles(chemin) {
		if err := st.Supprimer(ctx, cle); err != nil {
			slog.Warn("photo non effacée", "cle", cle, "erreur", err)
		}
	}
}
