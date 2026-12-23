package stockage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Signature AWS v4, acceptée par l'API S3 de Backblaze B2.
// https://docs.aws.amazon.com/AmazonS3/latest/API/sig-v4-header-based-auth.html

const formatHeure = "20060102T150405Z"

// ContenuVide : empreinte SHA-256 d'un corps vide.
const ContenuVide = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

type signataire struct {
	cle, secret, region string
}

func empreinte(contenu []byte) string {
	h := sha256.Sum256(contenu)
	return hex.EncodeToString(h[:])
}

func hmacSHA256(cle []byte, texte string) []byte {
	h := hmac.New(sha256.New, cle)
	h.Write([]byte(texte))
	return h.Sum(nil)
}

// signer ajoute x-amz-date, x-amz-content-sha256 et Authorization. Tous les en-têtes déjà posés sont signés.
func (s signataire) signer(req *http.Request, empreinteCorps string, maintenant time.Time) {
	heure := maintenant.UTC().Format(formatHeure)
	jour := heure[:8]
	req.Header.Set("x-amz-date", heure)
	req.Header.Set("x-amz-content-sha256", empreinteCorps)

	noms := []string{"host"}
	valeurs := map[string]string{"host": req.Host}
	if req.Host == "" {
		valeurs["host"] = req.URL.Host
	}
	for nom, v := range req.Header {
		n := strings.ToLower(nom)
		if n == "authorization" {
			continue
		}
		noms = append(noms, n)
		valeurs[n] = strings.Join(strings.Fields(strings.Join(v, ",")), " ")
	}
	sort.Strings(noms)
	var entetes strings.Builder
	for _, n := range noms {
		entetes.WriteString(n + ":" + valeurs[n] + "\n")
	}
	signes := strings.Join(noms, ";")

	canonique := strings.Join([]string{
		req.Method,
		cheminCanonique(req.URL.EscapedPath()),
		requeteCanonique(req.URL.Query()),
		entetes.String(),
		signes,
		empreinteCorps,
	}, "\n")
	portee := jour + "/" + s.region + "/s3/aws4_request"
	aSigner := "AWS4-HMAC-SHA256\n" + heure + "\n" + portee + "\n" + empreinte([]byte(canonique))

	cle := hmacSHA256([]byte("AWS4"+s.secret), jour)
	cle = hmacSHA256(cle, s.region)
	cle = hmacSHA256(cle, "s3")
	cle = hmacSHA256(cle, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(cle, aSigner))

	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+s.cle+"/"+portee+
		", SignedHeaders="+signes+", Signature="+signature)
}

func cheminCanonique(p string) string {
	if p == "" {
		return "/"
	}
	return p
}

func requeteCanonique(q url.Values) string {
	cles := make([]string, 0, len(q))
	for k := range q {
		cles = append(cles, k)
	}
	sort.Strings(cles)
	var parties []string
	for _, k := range cles {
		for _, v := range q[k] {
			parties = append(parties, encoder(k)+"="+encoder(v))
		}
	}
	return strings.Join(parties, "&")
}

// encoder suit la règle AWS : seuls A-Z a-z 0-9 - _ . ~ restent tels quels.
func encoder(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}
