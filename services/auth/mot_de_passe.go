package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Réglages Argon2id recommandés par l'OWASP.
const (
	memoireKo  = 19 * 1024
	passes     = 2
	paralleles = 1
	tailleSel  = 16
	tailleCle  = 32
)

// Limite le nombre de calculs simultanés : chacun prend 19 Mo.
var places = make(chan struct{}, 4)

func deriver(motDePasse string, sel []byte) []byte {
	places <- struct{}{}
	defer func() { <-places }()
	return argon2.IDKey([]byte(motDePasse), sel, passes, memoireKo, paralleles, tailleCle)
}

func hacher(motDePasse string) string {
	sel := make([]byte, tailleSel)
	rand.Read(sel) // ne renvoie jamais d'erreur depuis Go 1.24
	b64 := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("argon2id$%s$%s", b64(sel), b64(deriver(motDePasse, sel)))
}

func verifier(motDePasse, hash string) bool {
	parties := strings.Split(hash, "$")
	if len(parties) != 3 || parties[0] != "argon2id" {
		return false
	}
	sel, err1 := base64.RawStdEncoding.DecodeString(parties[1])
	cle, err2 := base64.RawStdEncoding.DecodeString(parties[2])
	return err1 == nil && err2 == nil && subtle.ConstantTimeCompare(cle, deriver(motDePasse, sel)) == 1
}
