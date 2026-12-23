package models

import "github.com/google/uuid"

// Media est une photo ou une vidéo. Pour une photo, Chemin est la base des variantes :
// « ab/uuid » donne /medias/ab/uuid-640.webp.
type Media struct {
	ID      uuid.UUID `json:"id"`
	Type    string    `json:"-"`
	Piece   *string   `json:"piece"`
	Chemin  string    `json:"chemin"`
	Largeur *int      `json:"largeur"`
	Hauteur *int      `json:"hauteur"`
}
