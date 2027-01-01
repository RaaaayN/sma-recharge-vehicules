go mod init sma


## Lancer la simulation

Depuis la racine du dépôt :

```bash
go run ./cmd/simulation -policy=edf -fleet=acn
```

| Option | Valeurs | Par défaut |
|---|---|---|
| `-policy` | `market`, `fcfs`, `edf`, `llf`, `lowsoc`, `equal` | `market` |
| `-fleet` | `acn` (vraies sessions ACN-Data) ou `random` (flotte aléatoire) | `random` |
| `-psite` | puissance maximale du site, en kW | 40 |
| `-n` | nombre de véhicules sur la journée | 30 |
| `-seed` | graine (même graine = mêmes véhicules) | 42 |
| `-mix` | flotte `acn` : parts Urgent,Navetteur,Flexible, ex. `60,25,15` | `25,50,25` |

La flotte ACN est tirée à chaque lancement à partir de `data/sessions_acn.csv`, il n'y a rien à générer avant. Pour exporter une flotte en CSV ou repartir d'un nouvel export ACN, voir `docs/dataset.md`.

## Lancer l'interface graphique

Depuis la racine du dépôt :

```bash
go run ./cmd/gui
```

(ou `make gui`), puis ouvrir http://localhost:8080. Aucune simulation ne démarre toute seule : tout se choisit dans la page. `-port=8090` change le port.

| Onglet | Ce qu'on y fait |
|---|---|
| Scénario | choisir la politique, le site et les prix ; générer une flotte (aléatoire ou ACN) ; modifier, ajouter ou retirer des véhicules à la main ; enregistrer et rouvrir un scénario |
| Parking | rejouer la journée (pause, vitesse, retour en arrière) avec les chiffres en direct et la fiche de chaque véhicule |
| Statistiques | bilan de la journée, par profil et par véhicule |
| Comparaison | les 11 politiques jouées sur la même flotte |

Le plan et les calculs sont séparés : `cmd/gui` joue la journée avec la vraie simulation et renvoie une photo par tick, `web/` ne fait que l'afficher.
