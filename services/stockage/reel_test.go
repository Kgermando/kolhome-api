package stockage

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"
)

// Essai contre un vrai bucket (B2 ou tout service S3). Lancé seulement si B2_ESSAI=1 et les variables B2_* sont définies :
//
//	B2_ESSAI=1 B2_ENDPOINT=… B2_BUCKET=… B2_KEY_ID=… B2_APPLICATION_KEY=… go test ./services/stockage -run Reel
func TestBucketReel(t *testing.T) {
	if os.Getenv("B2_ESSAI") != "1" {
		t.Skip("B2_ESSAI absent")
	}
	b, err := NewB2(B2Config{Endpoint: os.Getenv("B2_ENDPOINT"), Region: os.Getenv("B2_REGION"), Bucket: os.Getenv("B2_BUCKET"),
		CleID: os.Getenv("B2_KEY_ID"), Cle: os.Getenv("B2_APPLICATION_KEY")})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	cle := "00/essai-kolhome-320.webp"
	if err := b.Ecrire(ctx, cle, []byte("essai"), "image/webp"); err != nil {
		t.Fatal(err)
	}
	f, err := b.Lire(ctx, cle)
	if err != nil {
		t.Fatal(err)
	}
	contenu, _ := io.ReadAll(f)
	f.Close()
	if !bytes.Equal(contenu, []byte("essai")) {
		t.Fatalf("lu : %q", contenu)
	}
	if err := b.Supprimer(ctx, cle); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Lire(ctx, cle); err != ErrIntrouvable {
		t.Fatalf("après suppression : %v", err)
	}
}
