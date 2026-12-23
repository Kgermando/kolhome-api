package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLangue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", Langue, func(c *gin.Context) { c.String(http.StatusOK, string(LangueDe(c))) })

	cas := []struct {
		url    string
		statut int
		corps  string
	}{
		{"/", http.StatusOK, "fr"},
		{"/?langue=sw", http.StatusOK, "sw"},
		{"/?langue=de", http.StatusBadRequest, ""},
	}
	for _, cc := range cas {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, cc.url, nil))
		if w.Code != cc.statut || (cc.corps != "" && w.Body.String() != cc.corps) {
			t.Errorf("%s : obtenu %d %q", cc.url, w.Code, w.Body.String())
		}
	}
}
