// Package stockage garde les fichiers des photos : sur Backblaze B2 en production, sur le disque en local.
package stockage

import (
	"context"
	"errors"
	"io"
)

// ErrIntrouvable : aucun fichier sous cette clé.
var ErrIntrouvable = errors.New("fichier introuvable")

// Stockage range les fichiers sous une clé comme « ab/uuid-640.webp ».
type Stockage interface {
	Ecrire(ctx context.Context, cle string, contenu []byte, typeContenu string) error
	// Supprimer ne renvoie pas d'erreur si le fichier n'existe déjà plus.
	Supprimer(ctx context.Context, cle string) error
	// Lire renvoie le contenu ; l'appelant le ferme.
	Lire(ctx context.Context, cle string) (Fichier, error)
	Nom() string
}

type Fichier struct {
	io.ReadCloser
	Taille int64
	Type   string
}

// Config : sans bucket B2, les fichiers vont dans Dossier.
type Config struct {
	Dossier string
	B2      B2Config
}

func New(c Config) (Stockage, error) {
	if c.B2.Bucket == "" {
		return NewDisque(c.Dossier), nil
	}
	return NewB2(c.B2)
}
