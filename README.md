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