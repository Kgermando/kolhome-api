package stockage

import (
	"context"
	"net/http"

	"github.com/kgermando/kolhome-api/models"
)

// Absent remplace le disque en production quand Backblaze B2 n'est pas configuré :
// le disque d'un conteneur n'est pas inscriptible et se vide à chaque redéploiement.
// L'envoi de photos est refusé avec un message clair au lieu d'échouer au hasard.
type Absent struct{}

var errAbsent = models.ErreurMetier{
	Statut:  http.StatusServiceUnavailable,
	Code:    "stockage_absent",
	Message: "L'envoi de photos n'est pas encore configuré. Prévenez l'équipe technique.",
}

func (Absent) Nom() string { return "aucun (Backblaze B2 non configuré, envoi de photos désactivé)" }

func (Absent) Ecrire(context.Context, string, []byte, string) error { return errAbsent }

func (Absent) Supprimer(context.Context, string) error { return nil }

func (Absent) Lire(context.Context, string) (Fichier, error) { return Fichier{}, ErrIntrouvable }
