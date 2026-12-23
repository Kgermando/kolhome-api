// Package sitemap sert /sitemap.xml.
package sitemap

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/config"
	depot "github.com/kgermando/kolhome-api/repository/logement"
	service "github.com/kgermando/kolhome-api/services/sitemap"
	"github.com/kgermando/kolhome-api/utils"
)

type Handler struct{ service *service.Service }

func New(cfg config.Config, db *pgxpool.Pool) *Handler {
	return &Handler{service: service.New(depot.New(db, false), cfg.SiteURL, cfg.LanguesIndexees)}
}

func (h *Handler) Montrer(c *gin.Context) {
	corps, err := h.service.Generer(c.Request.Context())
	if err != nil {
		utils.ErreurInterne(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.Data(http.StatusOK, "application/xml; charset=utf-8", corps)
}
