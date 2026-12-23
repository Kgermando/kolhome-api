# kolhome-api

API de KolHome : Go, Gin, PostgreSQL 18.

```sh
cp .env.example .env          # puis renseigner la base PostgreSQL 18 (conteneur déjà en place sur la machine)
go run .                      # http://localhost:8090, migrations appliquées au démarrage
go test ./...
```

- `GET /health`
- `GET /api/v1/quartiers?langue=fr|en|sw`
- `GET /api/v1/logements?quartier=&prix=&page=&langue=` ; `prix` : `jusqu-a-50`, `50-a-100`, `100-a-150`, `plus-de-150`
- `GET /api/v1/logements/:slug?langue=`
- `GET /api/v1/taux`, `GET /api/v1/parametres` : taux BCC du jour ; délais, remboursements et numéros marchands
- `POST /api/v1/auth/inscription`, `/connexion`, `/deconnexion` ; `GET /api/v1/auth/moi`
- `GET /api/v1/logements/:slug/dates-prises`, `GET /api/v1/logements/:slug/devis?arrivee=&depart=`
- Client connecté : `GET` et `POST /api/v1/reservations`, `GET /api/v1/reservations/:id`, `GET …/:id/recu.pdf?langue=` (reçu, après un paiement confirmé), `POST …/:id/paiements`, `POST …/:id/annulation`
- `PUT /api/v1/auth/mot-de-passe`, `POST /api/v1/auth/google`
- Équipe (`/api/v1/admin`, rôles `admin` et `equipe`) : `tableau`, `reservations`, `paiements`, `remboursements`, `logements` (+ `verification`, `traductions/:langue` pour l'anglais et le swahili, photos). Réservé au rôle `admin` : `commission`, `statut`, `reversements`, `utilisateurs` (création d'un compte `proprietaire` ou `equipe`), `taux`, `reglages`. Détail : `tableau`, `reservations` (+ `:id`, `:id/annulation`), `paiements` (+ `:id/confirmation`, `:id/rejet`), `remboursements` (+ `:id/fait`), `reversements` (+ `a-faire`), `logements` (+ `commission`, `verification`, `statut`, photos), `utilisateurs` (+ `:id/proprietaire`, `:id/mot-de-passe`), `taux` (+ `:id`), `reglages` (+ `whatsapp`, `operateurs/:code`)
- Propriétaire (`/api/v1/proprietaire`) : `tableau`, `logements` (+ `envoi`, `prix`, photos, `dates`), `reservations`, `reversements` (+ `:id/releve.pdf`). L'admin a aussi `reversements/:id/releve.pdf`.
- `GET /sitemap.xml`, `GET /medias/…`

Session : cookie `kh_session` pour le site. Une application mobile envoie `"appareil": "mobile"` à la connexion, reçoit un jeton et l'envoie dans `Authorization: Bearer`.

En arrière-plan, l'API enregistre une fois par jour le taux « vendeur » publié sur bcc.cd (elle réessaie chaque heure tant que celui du jour n'est pas publié), et libère chaque minute les dates non payées.

Partage : un séjour confirmé suit le partage figé à la réservation. Si le client annule tard, ce que KolHome garde (payé moins remboursé) est partagé au même taux de commission, et la part du propriétaire lui est versée après la date d'arrivée prévue.

Photos : sur Backblaze B2 si `B2_BUCKET` est défini (avec `B2_ENDPOINT`, `B2_KEY_ID`, `B2_APPLICATION_KEY`), sinon dans `MEDIAS_DIR`. Le bucket reste privé : l'API lit les photos et les sert sous `/medias/…`, gardées un an par les navigateurs. Essai d'un bucket : `B2_ESSAI=1 go test ./services/stockage -run Reel` avec les variables B2_*.

Premier admin : s'il n'existe aucun admin, l'API le crée au démarrage avec `ADMIN_NOM`, `ADMIN_TELEPHONE` et `ADMIN_MOT_DE_PASSE`. Changer ce mot de passe après la première connexion (page « Compte » de l'espace admin).

Connexion Google : désactivée tant que `GOOGLE_CLIENT_ID` est vide. Pour l'activer :
1. sur console.cloud.google.com, créer un projet, puis « API et services » → « Écran de consentement OAuth » (type externe, nom KolHome) ;
2. « Identifiants » → « Créer des identifiants » → « ID client OAuth » → type « Application Web » ;
3. « Origines JavaScript autorisées » : l'adresse du site (ex. `https://kolhome.cd`, et `http://localhost:4000` pour les essais) ; aucune URI de redirection n'est nécessaire ;
4. copier l'ID client (`….apps.googleusercontent.com`) dans `GOOGLE_CLIENT_ID`. Il est public ; aucun secret client n'est utilisé.

Les tests avec base ne tournent que si `TEST_DATABASE_URL` est défini. Utiliser une base vide, jamais celle de développement.

`DEMO=true` crée des annonces d'exemple au démarrage et les montre. L'API refuse de démarrer ainsi en production.

Hors Docker, compiler pour la production avec `CGO_ENABLED=0 go build -tags nodynamic`.

Mise en ligne : voir `../DEPLOIEMENT-RAILWAY.md`.
