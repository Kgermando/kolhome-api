// Package media sert les photos des logements, depuis Backblaze B2 ou le disque.
package media

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/services/stockage"
)

// Seules les variantes produites par services/photo sont servies : le bucket ne s'explore pas.
var cleValide = regexp.MustCompile(`^[0-9a-f]{2}/[0-9a-f-]{36}-(320|640|960|1280)\.webp$|^[0-9a-f]{2}/[0-9a-f-]{36}-partage\.jpg$`)

type Handler struct{ stockage stockage.Stockage }

func New(st stockage.Stockage) *Handler { return &Handler{stockage: st} }

// Montrer : GET /medias/ab/uuid-640.webp. Gardée un an par les navigateurs : un nom ne change jamais de contenu.
func (h *Handler) Montrer(c *gin.Context) {
	cle := strings.TrimPrefix(c.Param("cle"), "/")
	if !cleValide.MatchString(cle) {
		c.Status(http.StatusNotFound)
		return
	}
	f, err := h.stockage.Lire(c.Request.Context(), cle)
	if errors.Is(err, stockage.ErrIntrouvable) {
		c.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		slog.Error("photo illisible", "cle", cle, "erreur", err)
		c.Status(http.StatusBadGateway)
		return
	}
	defer f.Close()
	entetes := c.Writer.Header()
	entetes.Set("Cache-Control", "public, max-age=31536000, immutable")
	entetes.Set("X-Content-Type-Options", "nosniff")
	entetes.Set("Content-Type", typeDe(cle, f.Type))
	if f.Taille >= 0 {
		entetes.Set("Content-Length", strconv.FormatInt(f.Taille, 10))
	}
	c.Status(http.StatusOK)
	if c.Request.Method == http.MethodHead {
		return
	}
	if _, err := io.Copy(c.Writer, f); err != nil {
		slog.Warn("photo interrompue", "cle", cle, "erreur", err)
	}
}

func typeDe(cle, annonce string) string {
	switch {
	case strings.HasSuffix(cle, ".webp"):
		return "image/webp"
	case strings.HasSuffix(cle, ".jpg"):
		return "image/jpeg"
	}
	return annonce
}
