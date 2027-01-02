go mod init sma


## Lancer la simulation

Depuis la racine du dépôt :

```bash
go run ./cmd/simulation -policy=edf                          # centre-ville (par défaut)
go run ./cmd/simulation -policy=edf -n 30 -mix=25,50,25      # parking de bureaux
```

| Option | Valeurs | Par défaut |
|---|---|---|
| `-policy` | `market`, `fcfs`, `edf`, `llf`, `lowsoc`, `equal` | `market` |
| `-fleet` | `acn` (vraies sessions ACN-Data) ou `random` (flotte aléatoire) | `acn` |
| `-psite` | puissance maximale du site, en kW | 40 |
| `-n` | nombre de véhicules sur la journée | 50 |
| `-seed` | graine (même graine = mêmes véhicules) | 42 |
| `-days` | nombre de jours simulés. Les mêmes usagers reviennent chaque jour, avec les mêmes menteurs | 1 |
| `-memory` | avec `-days` : le manager retient de combien chaque voiture part après l'heure annoncée. `corrige` : il ajoute ce retard à l'heure qu'elle annonce, ou `punit` : elle passe après les autres. Marche seulement avec `edf` et `llf` | non |
| `-mix` | flotte `acn` : parts Urgent,Navetteur,Flexible, ex. `60,25,15` | `60,20,20` |
| `-liars` | part des usagers qui mentent au manager (0 à 1), sur ce que disent `-lie` et `-liewtp` | 0 |
| `-lie` | avance du départ annoncé par les menteurs, en heures (0 = ils disent la vérité) | 2 |
| `-liewtp` | WTP annoncée par les menteurs = vraie WTP x ce facteur (1 = ils disent la vérité, 1.5 = ils font croire que leur prix max est 50% plus haut que le vrai) | 1 |
| `-adapt` | avec `-days` et `-liars` : le 1er jour, tout le monde dit la vérité ; ensuite, les menteurs essaient de mentir de temps en temps, et continuent si ça leur donne une meilleure satisfaction. Les autres usagers disent toujours la vérité | non |
| `-declared` | départ annoncé par les honnêtes : `vrai`, ou `acn` (celui saisi par les usagers dans ACN-Data, seulement avec `-fleet=acn`). Avec `acn` et `-days`, les mêmes usagers refont leurs vraies visites d'ACN, dans l'ordre (`-mix` ne compte plus) | `vrai` |


La flotte ACN est tirée à chaque lancement à partir de `data/sessions_acn.csv`, il n'y a rien à générer avant. Pour exporter une flotte en CSV ou repartir d'un nouvel export ACN, voir `docs/dataset.md`.

### Exemple des menteurs
Avec des profils type parking centre-ville (beaucoup d'urgent) avec 30 % de menteurs, puis la même journée quand ils disent la vérité
```bash
go run ./cmd/simulation -policy=edf -fleet=acn -n 50 -mix=60,20,20 -liars=0.3
go run ./cmd/simulation -policy=edf -fleet=acn -n 50 -mix=60,20,20 -liars=0.3 -lie=0
# sur 5 jours avec un manager qui mémorise les retards et les corrige
go run ./cmd/simulation -policy=edf -fleet=acn -n 50 -mix=60,20,20 -liars=0.3 -days=5 -memory=corrige
```