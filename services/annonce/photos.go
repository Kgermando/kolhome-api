package annonce

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"slices"

	_ "github.com/gen2brain/webp"
	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/annonce"
	"github.com/kgermando/kolhome-api/services/photo"
)

const (
	photosMax  = 15
	largeurMin = 600
	pixelsMax  = 30_000_000
	// PoidsMax d'un envoi. Le site réduit déjà la photo sur le téléphone.
	PoidsMax = 12 << 20
)

var (
	pieces   = []string{"salon", "chambre", "cuisine", "salle-de-bain", "exterieur"}
	errImage = models.Invalide("photo_illisible", "Cette photo ne peut pas être lue. Essayez une photo JPEG.")
)

// AjouterPhoto attend une image déjà droite : l'orientation EXIF n'est pas lue ici.
func (s *Service) AjouterPhoto(ctx context.Context, a Auteur, id uuid.UUID, piece string, contenu []byte) (*models.Annonce, error) {
	if !slices.Contains(pieces, piece) {
		return nil, models.Invalide("piece_inconnue", "Choisissez la pièce montrée sur la photo.")
	}
	annonce, err := s.Trouver(ctx, a, id)
	if err != nil {
		return nil, err
	}
	if !a.peutModifier(annonce.Statut) {
		return nil, errVerrouille
	}
	infos, _, err := image.DecodeConfig(bytes.NewReader(contenu))
	if err != nil || infos.Width <= 0 || infos.Height <= 0 || infos.Width > pixelsMax/infos.Height {
		return nil, errImage
	}
	if infos.Width < largeurMin || infos.Height < largeurMin*3/4 {
		return nil, models.Invalide("photo_petite", "Cette photo est trop petite. Prenez-la avec l'appareil photo du téléphone.")
	}
	fichier, err := s.preparer(ctx, contenu)
	if err != nil {
		return nil, err
	}
	res, err := s.changer(ctx, a, id, func(tx depot.Tx, statut models.StatutAnnonce) error {
		if !a.peutModifier(statut) {
			return errVerrouille
		}
		n, err := tx.CompterPhotos(ctx, id)
		if err != nil {
			return err
		}
		if n >= photosMax {
			return models.Conflit("trop_de_photos", "Une annonce a 15 photos au maximum. Retirez-en une d'abord.")
		}
		return tx.AjouterPhoto(ctx, id, depot.Photo{Piece: piece, Chemin: fichier.Chemin, Largeur: fichier.Largeur, Hauteur: fichier.Hauteur})
	})
	if err != nil {
		photo.Supprimer(ctx, s.stockage, fichier.Chemin)
	}
	return res, err
}

func (s *Service) preparer(ctx context.Context, contenu []byte) (photo.Resultat, error) {
	select {
	case s.atelier <- struct{}{}:
		defer func() { <-s.atelier }()
	case <-ctx.Done():
		return photo.Resultat{}, ctx.Err()
	}
	img, _, err := image.Decode(bytes.NewReader(contenu))
	if err != nil {
		return photo.Resultat{}, errImage
	}
	return photo.Enregistrer(ctx, s.stockage, img)
}

func (s *Service) RetirerPhoto(ctx context.Context, a Auteur, id, media uuid.UUID) (*models.Annonce, error) {
	var chemin string
	res, err := s.changer(ctx, a, id, func(tx depot.Tx, statut models.StatutAnnonce) (err error) {
		if !a.peutModifier(statut) {
			return errVerrouille
		}
		if chemin, err = tx.RetirerPhoto(ctx, id, media); err != nil || statut != models.Publiee {
			return err
		}
		return avecPhoto(ctx, tx, id)
	})
	if err == nil && chemin != "" {
		photo.Supprimer(ctx, s.stockage, chemin)
	}
	return res, err
}

func (s *Service) PhotoEnPremier(ctx context.Context, a Auteur, id, media uuid.UUID) (*models.Annonce, error) {
	return s.changer(ctx, a, id, func(tx depot.Tx, statut models.StatutAnnonce) error {
		if !a.peutModifier(statut) {
			return errVerrouille
		}
		return tx.MettreEnPremier(ctx, id, media)
	})
}
