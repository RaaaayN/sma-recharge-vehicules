# Dataset de véhicules

Chaque véhicule de la simulation est une vraie session de recharge d'ACN-Data (heure d'arrivée, durée du séjour, et énergie livrée), complétée par nos hypothèses pour ce que les données ne contiennent pas (batterie, niveau de charge voulu, α, β, γ).

## 1. Vue d'ensemble
La flotte est construite en trois temps à partir d'un export JSON d'ACN-Data. D'abord, on nettoie les données avec `simu/fit.go` et on les enregistre dans `data/sessions_acn.csv`. Ensuite, `simu/model.go` classe chaque session en 3 profils. Enfin, `simu/sample.go` tire n sessions, les complète avec nos hypothèses et écrit la flotte dans `data/flotte_acn.csv`. C'est `BuildFleet` qui transforme ensuite ces lignes en agents véhicules.

## 2. Générer la flotte

```bash
go run ./cmd/fit -acn ../acndata_caltech_2019.json   # 1re fois : nettoie l'export et crée data/sessions_acn.csv
go run ./cmd/fit                                     # ensuite : relit data/sessions_acn.csv
go run ./cmd/fit -n 30 -seed 7                       # autre taille ou autre graine
```

Par défaut : 50 véhicules, graine 42, résultat dans `data/flotte_acn.csv`. La même graine donne les mêmes véhicules.

Pour lancer la simulation sur cette flotte (depuis la racine du dépôt) :

```bash
go run ./cmd/simulation -policy=edf   # flotte ACN, scénario centre-ville
```
(voir le README pour les différentes options)

La simulation ne lit pas `flotte_acn.csv` : elle refait le tirage et le garde en mémoire à partir de `data/sessions_acn.csv` avec la même graine, donc ce sont les mêmes véhicules.

## 3. Source

[ACN-Data](https://ev.caltech.edu/dataset) : sessions de recharge publiques du parking de Caltech. Export utilisé : du 02/09/2019 au 22/11/2019, assez de semaines pour être représentatif, et avant 2020 pour éviter les effets du Covid. L'export brut n'est pas versionné dans notre Github, seulement les sessions nettoyées.

On utilise 5 champs par session : `connectionTime`, `disconnectTime`, `kWhDelivered`, `userID` (numéro anonyme de l'usager, le même à chaque visite) et `requestedDeparture` (dans `userInputs`), l'heure de départ que l'usager a annoncée.

## 4. Nettoyage (`simu/fit.go`)

Les heures d'ACN sont en UTC : on les convertit en heure de Californie, car ce qui compte est l'heure à laquelle les gens arrivent sur place. On écarte ensuite les sessions :

| Écartée si… | Pourquoi |
|---|---|
| horodatage illisible | donnée inutilisable |
| séjour de moins de 15 min ou de plus de 24 h | essais ou oublis |
| moins de 1 kWh livré | pas de vraie recharge |
| samedi ou dimanche | on simule un jour de semaine |
| départ un autre jour que l'arrivée | la simulation dure une journée |

Il reste **1 752 sessions**, écrites dans `data/sessions_acn.csv` (arrivée, séjour, énergie, séjour prévu, usager). Si l'usager n'a rien saisi, le séjour prévu vaut 0 et le numéro d'usager est vide.

## 5. Les trois profils (`simu/model.go`)

On classe chaque session selon son **urgence μ** : la part du séjour qu'il faudrait passer à pleine puissance (7,4 kW) pour recevoir l'énergie livrée. μ = 0,40 veut dire charger à fond pendant 40 % du séjour. μ proche de 0 veut dire que la voiture reste bien plus longtemps que nécessaire.

| Profil | Règle (dans cet ordre) | Sessions |
|---|---|---|
| Urgent | séjour de moins de 3 h, ou μ ≥ 0,40 | 647 |
| Flexible | sinon, μ < 0,12 | 455 |
| Navetteur | tout le reste | 650 |

- 3 h sépare les visites courtes des journées de travail car dans ACN, les séjours les plus fréquents durent entre 1 et 2 h ou entre 8 et 9 h.
- μ = 0,40 : quand les 15 bornes sont prises, partager également les 40 kW du parking donne 2,7 kW par voiture. Une voiture avec μ = 0,40 a besoin de 0,40 x 7,4 soit 3 kW en moyenne : ça ne suffit pas, elle doit être prioritaire.
- μ = 0,12 : la voiture passe moins de 1/8 de son séjour à charger (par exemple moins d'1 h sur 8 h). Elle a donc beaucoup de marge et peut attendre.

## 6. Tirage de la flotte (`simu/sample.go`)

1. Nombre de véhicules par profil selon les parts des hypothèses. Pour 50 véhicules : 30 Urgents, 10 Navetteurs, 10 Flexibles.
2. Sessions tirées au hasard dans chaque profil, sans remise : deux véhicules ne viennent jamais de la même session.
3. Créneau : arrivée et départ de la session, arrondis au pas de 10 min. La journée s'arrête à minuit. Le départ prévu est calculé de la même façon à partir du séjour prévu. Sans saisie, il est égal au vrai départ.
4. SoC voulu tiré entre 80 et 90 %, puis une batterie assez grande pour avoir reçu l'énergie de la session sans descendre sous 5 %.
5. SoC d'arrivée déduit : SoC voulu − énergie / capacité.
6. α, β, γ tirés dans leurs intervalles.

`BuildFleet` transforme ensuite chaque ligne en agent `Vehicle`.

**Suivre les mêmes usagers plusieurs jours (`simu/visits.go`).** Avec `-declared=acn` et `-days`, on rejoue les vraies visites d'habitués d'ACN : le jour 1 est la première visite de chacun, le jour 2 la deuxième, etc. Chacun garde les mêmes préférences et la même batterie. On se limite à 10 jours.

## 7. Hypothèses

D'ACN, on utilise l'arrivée, le départ (annoncé et réel), l'énergie et le numéro d'usager. Le reste est choisi par nous, sans être ajusté pour favoriser une stratégie. Tout est dans `simu/model.go` : pour un autre scénario, on modifie `pool.Hyp` avant de tirer la flotte.

| Valeur | Pourquoi |
|---|---|
| Seuils des profils : 3 h, μ = 0,40 et 0,12 | voir section 5 |
| Parts des profils : 60 / 20 / 20 % | parking de centre-ville, surtout des séjours courts. Pour un parking de bureaux : `-n 30 -mix=25,50,25` |
| Batteries : 40, 52, 60, 75 kWh (30, 30, 25, 15 %), chargeur 7,4 ou 11 kW | citadines, compactes, berlines, SUV |
| SoC voulu : 80 à 90 % | on charge rarement à 100 % au quotidien |
| α et β : 0,5 à 1,5 ; γ : 0,3 à 0,7 | le prix maximum accepté reste entre le prix à domicile (0,17 €/kWh) et environ le double |
| E_min : 80 % (Urgent), 60 % (Navetteur), 40 % (Flexible) de l'énergie voulue | minimum acceptable pour repartir |
| Budget et poids de satisfaction | Urgent : budget 0,40-0,60 €/kWh, attente très pénalisée. Flexible : 0,15-0,22 €/kWh, coût très pénalisé. Navetteur entre les deux. Mêmes valeurs que la flotte aléatoire (`simu/profile.go`)  |

## 8. Résultat (50 véhicules, graine 42)

| Profil | n | Arrivée moy. | Séjour moy. | Besoin moy. | SoC à l'arrivée |
|---|---|---|---|---|---|
| Urgent | 30 | 12,5 h | 2,7 h | 12,6 kWh | 63 % |
| Navetteur | 10 | 10,7 h | 6,2 h | 9,9 kWh | 66 % |
| Flexible | 10 | 10,5 h | 7,5 h | 2,9 kWh | 79 % |

La flotte dépasse-t-elle la puissance du site ? `PeakDemandKW` calcule la demande si chaque voiture chargeait à fond. Elle monte à 103 kW, au-dessus du plafond de 40 kW pendant 340 min : les stratégies ont bien un pic à se partager.

Colonnes de `data/flotte_acn.csv` : `id`, `profil`, arrivée et départ (en ticks et en heures), `capacite_kwh`, `puissance_max_kw`, `soc_arrivee`, `soc_cible`, `energie_kwh`, `alpha`, `beta`, `gamma`, puis pour les métriques de satisfaction : `emin_kwh` (E_min), `budget_eur_kwh` (prix jugé acceptable), `w_attente`, `w_cout`, `w_depart` (poids des pénalités), et enfin `depart_prevu_tick` et `depart_prevu_h` (départ annoncé dans ACN).

## 9. Références

- Lee, Li et Low, « ACN-Data: Analysis and Applications of an Open EV Charging Dataset », ACM e-Energy 2019.
- Lee, Johansson et Low, « ACN-Sim: An Open-Source Simulator for Data-Driven Electric Vehicle Charging Research », arXiv:2012.02809 (modèle de charge repris dans `battery/`).
