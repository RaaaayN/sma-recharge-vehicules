# Recharge de véhicules électriques dans un parking

Projet IA04 (UTC) de Rayan Barreddine, Benoît de Miscault, Agathe Rabasse et Myriam Remila.

## Le projet

Un parking de centre-ville a 15 bornes de recharge, mais pas assez de puissance pour qu'elles fonctionnent toutes à fond en même temps. Il faut donc partager la puissance entre les voitures branchées, qui n'ont ni les mêmes besoins ni la même heure de départ.

Notre question : **quelle stratégie de répartition permet de recharger au mieux les véhicules avant leur départ, sans dépasser la puissance du site ?**

Pour y répondre, nous avons écrit en Go une simulation multi-agents qui joue une journée entière, par pas de 10 minutes. Il y a deux types d'agents, et chacun tourne dans sa propre goroutine :

- **Les véhicules** représentent chacun une voiture et son conducteur. Ils arrivent, cherchent une borne libre, disent au manager de quelle puissance ils ont besoin, puis repartent. Si l'attente est trop longue, ils abandonnent.
- **Le manager du parking** interroge les véhicules branchés à chaque pas de temps, puis fixe le prix et la puissance de chacun selon la stratégie choisie.

Les agents communiquent uniquement par messages, avec des channels. Le manager ne connaît que ce que les véhicules lui disent, et certains usagers peuvent mentir, par exemple en annonçant un départ plus tôt que prévu pour passer devant les autres.

Les véhicules sont construits à partir de vraies sessions de recharge (ACN-Data, parking de Caltech), complétées par nos hypothèses (expliqué dans [docs/dataset.md](docs/dataset.md)).

## Lancer la simulation
Depuis sma-recharge-vehicules :
```bash
go run ./cmd/simulation -policy=edf
```

Cette commande simule une journée avec 50 véhicules. Elle affiche le prix, la puissance utilisée et le nombre de voitures branchées heure par heure, puis le bilan : part des véhicules qui ont atteint leur objectif de charge, part de ceux qui repartent sous leur minimum (échec critique), satisfaction moyenne et abandons.

## Interface


<!-- 
![Capture d'écran de la simulation](docs/capture.png)
-->
*ajouter lien vers capture *

## Les stratégies

On en choisit une avec `-policy`.

| Valeur | Ce que fait le manager |
|---|---|
| `fcfs` | sert d'abord le premier arrivé |
| `edf` | sert d'abord celui qui part le plus tôt |
| `llf` | sert d'abord celui qui a le moins de marge avant son départ |
| `lowsoc` | sert d'abord la batterie la plus vide |
| `equal` | partage la puissance de façon équitable |
| `market` | monte le prix jusqu'à ce que la demande tienne dans la puissance du site |
| `hybrid-edf`, `hybrid-fcfs`… | comme `market`, puis applique la stratégie indiquée si le prix maximum est atteint |

Avec les cinq premières, le prix est fixe (0,20 €/kWh). Pour `fcfs`, `edf`, `llf` et `lowsoc`, chaque voiture branchée reçoit d'abord le minimum d'une borne (1,4 kW), puis le reste est donné dans l'ordre de priorité.

## Les options

| Option | Rôle | Par défaut |
|---|---|---|
| `-policy` | stratégie du manager (voir au-dessus) | `market` |
| `-n` | nombre de véhicules sur la journée | 50 |
| `-psite` | puissance maximale du site, en kW | 40 |
| `-seed` | graine du hasard : la même graine donne les mêmes véhicules | 42 |
| `-fleet` | `acn` (vraies sessions) ou `random` (véhicules inventés) | `acn` |
| `-mix` | parts d'usagers Urgents, Navetteurs et Flexibles, avec la flotte `acn` | `60,20,20` |
| `-days` | nombre de jours : les mêmes usagers reviennent chaque jour | 1 |


On peut aussi lancer la simulation depuis l'interface graphique, et y choisir la stratégie, la puissance du site et le nombre de véhicules.


Et pour étudier les menteurs :

| Option | Rôle | Par défaut |
|---|---|---|
| `-liars` | part des usagers qui mentent, de 0 à 1 | 0 |
| `-lie` | de combien d'heures ils avancent leur départ annoncé | 2 |
| `-liewtp` | par combien ils multiplient le prix maximum qu'ils disent accepter (utile avec `market` et `hybrid-…`) | 1 |
| `-memory` | avec `-days`, le manager retient les retards : `corrige` décale l'heure annoncée, `punit` fait passer l'usager après les autres. Seulement utile avec `edf` et `llf` | aucune |
| `-adapt` | avec `-days` et `-liars`, tout le monde est honnête le premier jour, puis les menteurs essaient de mentir et continuent si ça leur réussit | non |
| `-declared` | départ annoncé par les usagers honnêtes : `vrai`, ou `acn` pour celui saisi dans ACN-Data. Avec `acn` et `-days`, ils refont leurs vraies visites (par exemple `-days=10`) | `vrai` |


## Organisation du code

```
├── agt/           les agents : véhicules et manager, messages, politiques de prix, mémoire
├── strategies/    les stratégies de répartition de la puissance (EDF, LLF, FCFS…)
├── env/           l'environnement : horloge, parking et bornes
├── battery/       la charge de la batterie
├── simu/          la création de la flotte, les menteurs et le déroulement d'une journée
├── stats/         les mesures : satisfaction, échec critique, équité
├── config/        les paramètres (puissance du site, nombre de bornes…)
├── cmd/
│   ├── simulation/    lance la simulation dans le terminal
│   ├── gui/           lance l'interface graphique
│   └── fit/           prépare les données ACN
├── web/           les pages de l'interface
├── data/          les sessions ACN nettoyées et un exemple de flotte
└── docs/          l'explication du dataset et la note d'intention
```

## Utilisation de l'IA


