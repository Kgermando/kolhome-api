package stockage

import (
	"context"
	"errors"
	"io/fs"
	"mime"
	"os"
	"path"
	"path/filepath"
)

// Disque : fichiers dans un dossier local (développement, essais).
type Disque struct{ dossier string }

func NewDisque(dossier string) *Disque { return &Disque{dossier: dossier} }

func (d *Disque) Nom() string { return "disque " + d.dossier }

func (d *Disque) chemin(cle string) string { return filepath.Join(d.dossier, filepath.FromSlash(cle)) }

func (d *Disque) Ecrire(_ context.Context, cle string, contenu []byte, _ string) error {
	f := d.chemin(cle)
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return err
	}
	return os.WriteFile(f, contenu, 0o644)
}

func (d *Disque) Supprimer(_ context.Context, cle string) error {
	err := os.Remove(d.chemin(cle))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (d *Disque) Lire(_ context.Context, cle string) (Fichier, error) {
	f, err := os.Open(d.chemin(cle))
	if errors.Is(err, fs.ErrNotExist) {
		return Fichier{}, ErrIntrouvable
	}
	if err != nil {
		return Fichier{}, err
	}
	infos, err := f.Stat()
	if err != nil {
		f.Close()
		return Fichier{}, err
	}
	return Fichier{ReadCloser: f, Taille: infos.Size(), Type: mime.TypeByExtension(path.Ext(cle))}, nil
}
