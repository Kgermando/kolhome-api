package reservation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/database"
	"github.com/kgermando/kolhome-api/models"
	reglage "github.com/kgermando/kolhome-api/repository/reglage"
	depot "github.com/kgermando/kolhome-api/repository/reservation"
	depottaux "github.com/kgermando/kolhome-api/repository/taux"
	"github.com/kgermando/kolhome-api/services/taux"
	"github.com/kgermando/kolhome-api/utils"
)

// Ces tests ont besoin d'une base vide : TEST_DATABASE_URL.
func preparer(t *testing.T, clients int) (*Service, *pgxpool.Pool, []uuid.UUID) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL absent")
	}
	ctx := t.Context()
	db, err := database.Connecter(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := database.Migrer(ctx, db); err != nil {
		t.Fatal(err)
	}
	executer(t, db, `TRUNCATE utilisateurs, reservations CASCADE`)
	executer(t, db, `INSERT INTO reglages DEFAULT VALUES ON CONFLICT DO NOTHING`)
	executer(t, db, `UPDATE operateurs_paiement SET numero = '000'`)
	var ids []uuid.UUID
	for i := range clients {
		var id uuid.UUID
		if err := db.QueryRow(ctx, `INSERT INTO utilisateurs (role, nom_complet, telephone) VALUES ('client', 'Test', $1) RETURNING id`,
			fmt.Sprintf("+24399000%04d", i)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	executer(t, db, `INSERT INTO logements (proprietaire_id, quartier_id, type, slug, statut, chambres, capacite, prix_nuit_cents,
    commission_bps, commission_fixee_par, commission_fixee_le, verifie_par, verifie_le, publie_le)
SELECT u.id, q.id, 'appartement', 'test', 'publie', 1, 2, 8000, 1500, u.id, now(), u.id, now(), now()
FROM (SELECT id FROM utilisateurs LIMIT 1) u, (SELECT id FROM quartiers LIMIT 1) q`)
	executer(t, db, `INSERT INTO logement_traductions (logement_id, langue, nom) SELECT id, 'fr', 'Test' FROM logements`)
	return New(depot.New(db), reglage.New(db), taux.New(depottaux.New(db)), false), db, ids
}

func executer(t *testing.T, db *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := db.Exec(context.Background(), sql); err != nil {
		t.Fatal(err)
	}
}

func demande(debut, fin int) Demande {
	auj := utils.Aujourdhui(time.Now())
	return Demande{Logement: "test", Personnes: 2, Arrivee: auj.AddDate(0, 0, debut).Format(utils.FormatJour), Depart: auj.AddDate(0, 0, fin).Format(utils.FormatJour)}
}

func code(err error) string {
	var m models.ErreurMetier
	if errors.As(err, &m) {
		return m.Code
	}
	return fmt.Sprint(err)
}

func TestVingtClientsEnMemeTempsUneSeuleReservation(t *testing.T) {
	s, _, clients := preparer(t, 20)
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		codes = map[string]int{}
	)
	for i, c := range clients {
		wg.Go(func() {
			// Des séjours différents, qui ont tous la nuit 12 en commun.
			_, err := s.Creer(context.Background(), models.Francais, c, demande(10+i%3, 13+i%4))
			mu.Lock()
			defer mu.Unlock()
			codes[code(err)]++
		})
	}
	wg.Wait()
	if codes["<nil>"] != 1 || codes["dates_prises"] != 19 {
		t.Fatalf("résultats : %v", codes)
	}
}

func TestDepartEtArriveeLeMemeJour(t *testing.T) {
	s, _, c := preparer(t, 2)
	for i, d := range []Demande{demande(10, 12), demande(12, 14)} {
		if _, err := s.Creer(t.Context(), models.Francais, c[i], d); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReferenceTardive(t *testing.T) {
	s, db, c := preparer(t, 3)
	creer := func(client uuid.UUID) *models.ReservationDetail {
		r, err := s.Creer(t.Context(), models.Francais, client, demande(10, 12))
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	payer := func(client uuid.UUID, r *models.ReservationDetail, ref string) (*models.ReservationDetail, error) {
		return s.DeclarerPaiement(t.Context(), models.Francais, client, r.ID, Declaration{Operateur: "mpesa", Reference: ref, Devise: "USD"})
	}
	expirer := func() {
		executer(t, db, `UPDATE reservations SET expire_le = now() - interval '1 minute' WHERE statut = 'attente_acompte'`)
	}

	// Dates encore libres : la réservation repart en vérification.
	r1 := creer(c[0])
	expirer()
	r1, err := payer(c[0], r1, "abc 12345")
	if err != nil || r1.Statut != models.AcompteAVerifier || r1.APayer != nil {
		t.Fatalf("%+v, %v", r1, err)
	}
	if _, err := s.Creer(t.Context(), models.Francais, c[1], demande(11, 13)); code(err) != "dates_prises" {
		t.Fatalf("les dates devaient être bloquées : %v", err)
	}
	executer(t, db, `DELETE FROM occupations`)

	// Dates reprises entre-temps : le paiement est gardé, la réservation reste expirée.
	r2 := creer(c[1])
	expirer()
	creer(c[2])
	if _, err := payer(c[1], r2, "ABC12345"); code(err) != "reference_utilisee" {
		t.Fatalf("une référence ne sert qu'une fois : %v", err)
	}
	r2, err = payer(c[1], r2, "XYZ98765")
	if err != nil || r2.Statut != models.Expiree || len(r2.Paiements) != 1 {
		t.Fatalf("%+v, %v", r2, err)
	}
	// Le client d'un autre ne voit rien.
	if _, err := s.Trouver(t.Context(), models.Francais, c[0], r2.ID); code(err) != "reservation_introuvable" {
		t.Fatal(err)
	}
}

func TestSoldePuisAnnulation(t *testing.T) {
	s, db, c := preparer(t, 1)
	r, err := s.Creer(t.Context(), models.Francais, c[0], demande(20, 22))
	if err != nil {
		t.Fatal(err)
	}
	d := Declaration{Operateur: "mpesa", Reference: "ACOMPTE1", Devise: "USD"}
	if _, err = s.DeclarerPaiement(t.Context(), models.Francais, c[0], r.ID, d); err != nil {
		t.Fatal(err)
	}
	executer(t, db, `UPDATE reservations SET statut = 'confirmee'`)
	executer(t, db, `UPDATE paiements SET statut = 'confirme'`)
	r, err = s.Trouver(t.Context(), models.Francais, c[0], r.ID)
	if err != nil || r.APayer == nil || r.APayer.Type != "solde" || r.APayer.Montant.Cents != 80_00 {
		t.Fatalf("%+v, %v", r, err)
	}
	r, err = s.Annuler(t.Context(), models.Francais, c[0], r.ID)
	if err != nil || r.Statut != models.Annulee {
		t.Fatalf("%+v, %v", r, err)
	}
	var rembourse int64
	if err := db.QueryRow(t.Context(), `SELECT sum(montant_cents) FROM remboursements`).Scan(&rembourse); err != nil || rembourse != 80_00 {
		t.Fatalf("remboursement %d, %v", rembourse, err)
	}
	if _, err := s.Creer(t.Context(), models.Francais, c[0], demande(20, 22)); err != nil {
		t.Fatalf("les dates devaient être libres : %v", err)
	}
}
