// Package taches lance les travaux réguliers de l'API.
package taches

import (
	"context"
	"log/slog"
	"time"
)

type Tache struct {
	Nom   string
	Tous  time.Duration
	Faire func(context.Context) error
}

// Lancer exécute chaque tâche tout de suite, puis à intervalle régulier, jusqu'à l'arrêt de l'API.
func Lancer(ctx context.Context, taches ...Tache) {
	for _, t := range taches {
		go func() {
			horloge := time.NewTicker(t.Tous)
			defer horloge.Stop()
			for {
				if err := t.Faire(ctx); err != nil && ctx.Err() == nil {
					slog.Error("tâche en échec", "tache", t.Nom, "erreur", err)
				}
				select {
				case <-ctx.Done():
					return
				case <-horloge.C:
				}
			}
		}()
	}
}
