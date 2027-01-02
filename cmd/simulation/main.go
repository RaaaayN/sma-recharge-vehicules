// ============================================================================
// FICHIER : cmd/simulation/main.go
// RÔLE : Construit le système multi-agents (environnement, bornes,
//
//	véhicules, manager), lance une journée de simulation avec la politique
//	et le scénario choisis en ligne de commande, puis affiche un résumé.
//
// OPTIONS : -policy, -fleet (random|acn), -psite (kW), -n, -seed, -days, -memory, -mix, -liars, -lie, -liewtp, -adapt, -declared (voir README)
// EXEMPLES :
//   go run ./cmd/simulation -policy=edf          (prix fixe + EDF)
//   go run ./cmd/simulation -policy=market       (pricing)
//   go run ./cmd/simulation -policy=hybrid-edf   (pricing, puis EDF au prix max)
//   go run ./cmd/simulation -policy=edf -fleet=acn -psite=25 -n 60 (EDF, flotte ACN, site 25 kW, 60 véhicules)
//   go run ./cmd/simulation -policy=fcfs -fleet=acn -mix=60,25,15 (FCFS, flotte ACN avec 60 % Urgent, 25 % Navetteur, 15 % Flexible)
//   go run ./cmd/simulation -policy=edf -fleet=acn -liars=0.3 -days=5 -memory=corrige (30 % de menteurs, 5 jours, le manager retient qui part en retard)
//   go run ./cmd/simulation -policy=edf -fleet=acn -liars=0.3 -days=60 -adapt (30 % des usagers peuvent mentir : ils disent la vérité le 1er jour, puis décident chaque jour)
//   go run ./cmd/simulation -policy=edf -fleet=acn -declared=acn -days=10 -memory=corrige (10 vraies visites des mêmes usagers d'ACN)

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strings"

	"sma/agt"
	"sma/config"
	"sma/env"
	"sma/simu"
	"sma/stats"
	"sma/strategies"
)

// chooseStrategy renvoie la stratégie de répartition de puissance à prix fixe correspondant au nom donné
func chooseStrategy(name string) (strategies.PowerStrategy, error) {
	minKW := config.MinChargerPowerKW
	tickHours := float64(config.TickMinutes) / 60.0

	switch name {
	case "fcfs": // premier arrivé premier servi
		return strategies.FCFS{MinKW: minKW}, nil
	case "edf": // départ le plus proche d'abord
		return strategies.EDF{MinKW: minKW}, nil
	case "llf": // plus petite laxité d'abord
		return strategies.LLF{TickHours: tickHours, MinKW: minKW}, nil
	case "lowsoc": // batterie la plus vide d'abord
		return strategies.LowestSoCFirst{MinKW: minKW}, nil
	case "equal": // partage équitable
		return strategies.EqualShare{}, nil
	}
	return nil, fmt.Errorf("stratégie inconnue : %q", name)
}

// choosePolicy renvoie la politique de recharge correspondant à l'argument en ligne de commande :
//   - "market" : pricing seul
//   - "hybrid-<strat>" : pricing, puis la stratégie <strat> si le prix max est atteint
//   - "<strat>" : prix fixe + la stratégie <strat>
func choosePolicy(name string) (agt.ChargingPolicy, error) {
	if name == "market" {
		return agt.MarketPolicy{PriceStep: config.PriceStep, MaxPrice: config.MaxPriceMarket}, nil
	}

	// si le nom commence par "hybrid-", on garde la suite (ex : "edf") comme nom de stratégie
	if strategyName, isHybrid := strings.CutPrefix(name, "hybrid-"); isHybrid {
		strategy, err := chooseStrategy(strategyName)
		if err != nil {
			return nil, err
		}
		return agt.HybridPolicy{PriceStep: config.PriceStep, MaxPrice: config.MaxPriceMarket, Strategy: strategy}, nil
	}

	// sinon : prix fixe + stratégie
	strategy, err := chooseStrategy(name)
	if err != nil {
		return nil, err
	}
	return agt.FixedPricePolicy{Price: config.FixedPriceEurKWh, Strategy: strategy}, nil
}

// chooseFleet renvoie la flotte demandée en ligne de commande : acn (vraies sessions, par défaut) ou random
func chooseFleet(name string, n int, seed uint64, mix string, acnDeparture bool, day, days int, e *env.Environment) []*agt.Vehicle {
	if name == "acn" {
		sessions, err := simu.ReadSessions("data/sessions_acn.csv")
		if err != nil {
			log.Fatal(err) // si le fichier n'existe pas, on ne peut pas tirer la flotte ACN
		}
		if acnDeparture && days > 1 { // avec les vraies heures d'ACN, chaque usager refait ses vraies visites
			specs, err := simu.SampleVisits(sessions, n, day, days, seed)
			if err != nil {
				log.Fatal(err)
			}
			return simu.BuildFleet(specs, true, e)
		}
		pool, err := simu.NewPool(sessions)
		if err != nil {
			log.Fatal(err)
		}
		if mix != "" { // part de chaque profil dans la flotte
			var urgent, navetteur, flexible float64

			// on lit les 3 nombres séparés par des virgules et on les range dans les 3 variables
			_, err := fmt.Sscanf(mix, "%g,%g,%g", &urgent, &navetteur, &flexible)
			if err != nil {
				log.Fatalf("-mix invalide (%v) : il faut 3 nombres, Urgent,Navetteur,Flexible, ex. 60,25,15", err)
			}

			// on remplace les parts par défaut, dans l'ordre des profils
			pool.Hyp.Weights = [simu.NbProfiles]float64{urgent, navetteur, flexible}
		}
		return simu.BuildFleet(pool.Sample(n, seed), acnDeparture, e)
	}
	return simu.GenerateFleet(n, seed, e)
}

// chooseMemory renvoie la mémoire du manager demandée avec -memory
// ne marche qu'avec les stratégies qui regardent l'heure annoncée (donc llf et edf)
func chooseMemory(name string, days int) (*agt.Memory, error) {
	if name == "" {
		return nil, nil
	}
	if name != "corrige" && name != "punit" {
		return nil, fmt.Errorf("mémoire inconnue : %q (corrige ou punit)", name)
	}
	if days < 2 {
		return nil, fmt.Errorf("-memory n'a d'effet qu'à partir du 2e jour : ajoutez par exemple -days=5")
	}
	return agt.NewMemory(name == "punit"), nil
}

// splitLiars sépare les menteurs et les honnêtes
func splitLiars(ds []stats.Departure, isLiar []bool) (liars, honest []stats.Departure) {
	for i, d := range ds {
		if isLiar[i] {
			liars = append(liars, d)
		} else {
			honest = append(honest, d)
		}
	}
	return liars, honest
}

// printGroup affiche la satisfaction, l'échec critique et le prix moyen payé par un groupe de véhicules
func printGroup(name string, ds []stats.Departure) {
	if len(ds) == 0 {
		return
	}
	paid, received := 0.0, 0.0
	for _, d := range ds {
		paid += d.Paid            // tout ce que les voitures ont payé
		received += d.ReceivedKWh // toute l'énergie qu'elles ont reçue
	}
	s := stats.Summarize(ds)
	fmt.Printf("%s, %d véhicules : satisfaction %.2f | échec critique %.0f %% | prix payé %.3f €/kWh\n", name, len(ds), s.MeanScore, s.CriticalRate*100, paid/max(received, 0.001)) // prix moyen par kwH, max évite de diviser par 0 si personne n'a chargé
}

// printDay résume une journée en une ligne (honnêtes : tous ceux qui ont dit la vérité ce jour-là)
func printDay(day int, vehicles []*agt.Vehicle, isLiar []bool) {
	liars, honest := splitLiars(simu.Departures(vehicles), isLiar)
	l, h := stats.Summarize(liars), stats.Summarize(honest)
	fmt.Printf("Jour %d : %d menteurs sur %d", day, len(liars), len(vehicles))
	if len(liars) > 0 { // certains jours, personne ne ment
		fmt.Printf(" | menteurs : satisfaction %.2f, échec critique %.0f %%", l.MeanScore, l.CriticalRate*100)
	}
	fmt.Printf(" | honnêtes : satisfaction %.2f, échec critique %.0f %%\n", h.MeanScore, h.CriticalRate*100)
}

// printVisits résume une journée de vraies visites en une ligne (en retard = parti plus de 30 min après l'heure annoncée)
func printVisits(day int, vehicles []*agt.Vehicle, memory *agt.Memory) {
	isLate := make([]bool, len(vehicles))
	errorTicks := 0.0 // erreurs du manager sur les heures de départ, additionnées
	for i, v := range vehicles {
		isLate[i] = v.DepartTick-v.DeclaredDepartTick > 30/config.TickMinutes
		believed := v.DeclaredDepartTick // sans mémoire, le manager croit l'heure annoncée
		if memory != nil {
			believed = memory.Believe(v.DeclareNeed())
		}
		errorTicks += math.Abs(float64(v.DepartTick - believed))
	}
	ds := simu.Departures(vehicles)
	late, others := splitLiars(ds, isLate)
	fmt.Printf("Jour %d : %d départs en retard sur %d | satisfaction en retard %.2f, autres %.2f | échec critique %.0f %% | le manager se trompe de %.1f h\n",
		day, len(late), len(ds), stats.Summarize(late).MeanScore, stats.Summarize(others).MeanScore, stats.Summarize(ds).CriticalRate*100,
		errorTicks/float64(len(ds))*config.TickMinutes/60)
}

// runDay simule une journée entière, de minuit à minuit
func runDay(e *env.Environment, chargers []env.Charger, vehicles []*agt.Vehicle, policy agt.ChargingPolicy, memory *agt.Memory, pSite float64) {
	e.SetVehicles(vehicles)

	pm := agt.NewParkingManager(0, e, config.NbChargers, policy) // configuration du manager avec le nombre de bornes et la politique choisies
	pm.MaxSitePowerKW = pSite                                    // plafond choisi en ligne de commande
	pm.Memory = memory                                           // ce qu'il a retenu des jours précédents

	// lancement de la simulation
	sim := simu.NewSimulationMA(e, pm, vehicles, chargers)
	ctx, cancel := context.WithCancel(context.Background()) // signal d'arrêt partagé par toutes les goroutines
	defer cancel()                                          // on arrête les goroutines des agents à la fin de la journée
	sim.Run(ctx)
}

// le manager retient les retards et chaque usager retient ce que son choix lui a rapporté
func learnDay(vehicles []*agt.Vehicle, isLiar []bool, memory *agt.Memory, experiences []agt.Experience) {
	if memory != nil {
		// le manager connaît maintenant la vraieheure de départ et il retient le retard
		for _, v := range vehicles {
			memory.Learn(v.ID, v.DeclaredDepartTick, v.DepartTick) // numéro, heure annoncée, vraie heure
		}
	}

	for i, d := range simu.Departures(vehicles) {
		experiences[i].Learn(isLiar[i], stats.Score(d))
	}
}

// printResults affiche le détail d'une journée : tableau heure par heure, recette et satisfaction
func printResults(e *env.Environment, vehicles []*agt.Vehicle, policy agt.ChargingPolicy, pSite float64) {
	fmt.Printf("Stratégie : %s | P_site = %.0f kW | %d bornes | %d véhicules\n\n", policy.Name(), pSite, config.NbChargers, len(vehicles))
	fmt.Println("Heure  Prix (€/kWh)  Puissance (kW)  Branchés")

	tickHours := float64(config.TickMinutes) / 60.0
	ticksPerHour := 60 / config.TickMinutes
	totalKWh := 0.0  // énergie totale délivrée aux véhicules
	totalCost := 0.0 // recette du parking
	for _, h := range e.History() {
		totalKWh += h.TotalPowerKW * tickHours
		totalCost += h.TotalPowerKW * tickHours * h.Price
		if h.Tick%ticksPerHour == 0 { // on affiche que le premier tick de chaque heure
			fmt.Printf("%02dh00  %12.3f  %14.1f  %8d\n", h.Tick/ticksPerHour, h.Price, h.TotalPowerKW, h.PluggedVehicles)
		}
	}

	fmt.Printf("Recette du parking : %.2f €\n", totalCost)

	// métriques de satisfaction
	s := stats.Summarize(simu.Departures(vehicles))
	fmt.Printf("\nObjectif atteint : %.0f %%\n", s.TargetRate*100)
	fmt.Printf("Échec critique (sous le minimum) : %.0f %%\n", s.CriticalRate*100)
	fmt.Printf("Satisfaction moyenne : %.2f | 10e centile : %.2f\n", s.MeanScore, s.P10Score)
	fmt.Printf("Indice de Jain : %.2f\n", s.Jain)
	fmt.Printf("Abandons : %.0f %%\n", s.AbandonRate*100)
}

func main() {
	// les flags c'est les paramètres modifiables en ligne de commande
	policyName := flag.String("policy", "market", "market, fcfs, edf, llf, lowsoc, equal, ou hybrid-<stratégie> (ex : hybrid-edf)") // market est la stratégie par défaut si aucun argument n'est donné
	fleetName := flag.String("fleet", "acn", "random (flotte aléatoire) ou acn (vraies sessions ACN-Data)")
	pSite := flag.Float64("psite", config.MaxSitePowerKW, "puissance maximale du site (kW)")
	n := flag.Int("n", config.NbVehicles, "nombre de véhicules sur la journée")
	seed := flag.Uint64("seed", config.Seed, "graine : même graine = mêmes véhicules")
	days := flag.Int("days", 1, "nombre de jours : les mêmes usagers reviennent chaque jour, avec les mêmes menteurs")
	memoryName := flag.String("memory", "", "avec -days, si une voiture part d'habitude après l'heure annoncée : corrige (le manager décale cette heure) ou punit (elle passe après les autres)")
	mix := flag.String("mix", "", "flotte acn : parts des profils Urgent,Navetteur,Flexible, ex. 60,25,15 (par défaut 60,20,20)")
	liarShare := flag.Float64("liars", 0, "part des usagers qui mentent au manager (0 à 1) avec -lie et -liewtp")
	lieHours := flag.Float64("lie", 2, "avance du départ annoncé par les menteurs, en heures (0 : ils disent la vérité)")
	lieWTP := flag.Float64("liewtp", 1, "les menteurs répondent au marché comme si leur prix max était multiplié par ce facteur (1 : ils disent la vérité)")
	adapt := flag.Bool("adapt", false, "avec -days et -liars : le 1er jour, tout le monde dit la vérité. Ensuite, les menteurs essaient de mentir de temps en temps, et continuent si ça leur réussit")
	declared := flag.String("declared", "vrai", "départ annoncé par les usagers honnêtes : vrai (leur vrai départ) ou acn (celui saisi dans ACN-Data ; avec -days, ils refont leurs vraies visites)")

	flag.Parse()

	if *declared != "vrai" && (*declared != "acn" || *fleetName != "acn") {
		fmt.Println("-declared : vrai, ou acn avec -fleet=acn")
		os.Exit(1) // si l'argument -declared est acn mais que la flotte n'est pas acn, soulève une erreur
	}

	policy, err := choosePolicy(*policyName)
	if err != nil {
		fmt.Println(err)
		os.Exit(1) // si pas de stratégie indiquée en argument, soulève une erreur
	}

	if *days < 1 {
		log.Fatal("-days : au moins 1")
	}
	memory, err := chooseMemory(*memoryName, *days)
	if err != nil {
		log.Fatal(err)
	}

	if *adapt && (*days < 2 || *liarShare == 0) {
		log.Fatal("-adapt a besoin de menteurs et de plusieurs jours. Par exemple -liars=0.3 -days=60")
	}
	canLie := simu.DrawLiars(*n, *liarShare, *seed)      // avec -adapt, seuls ces usagers peuvent mentir
	experiences := make([]agt.Experience, *n)            // ce que chaque usager a retenu des jours précédents
	rng := rand.New(rand.NewPCG(*seed, 8))               // hasard dans les choix des usagers
	lieTicks := int(*lieHours * 60 / config.TickMinutes) // avance annoncée par les menteurs

	// à la fin de la boucle ces variables contiendront le dernier jour
	var e *env.Environment
	var vehicles []*agt.Vehicle
	var isLiar []bool

	// chaque jour, les mêmes usagers reviennent (même graine, mêmes menteurs) et on garde la mémoire du manager et des usagers
	for day := 1; day <= *days; day++ {
		chargers := env.NewACChargers(config.NbChargers)                                       // on crée le bon nombre de bornes
		e = env.NewEnvironment(chargers)                                                       // on crée l'environnement avec les bornes
		vehicles = chooseFleet(*fleetName, *n, *seed, *mix, *declared == "acn", day, *days, e) // on génère la flotte de véhicules
		if *adapt {
			isLiar = simu.ChooseLiars(vehicles, canLie, experiences, lieTicks, *lieWTP, rng) // chacun décide
		} else {
			isLiar = simu.MakeLiars(vehicles, *liarShare, lieTicks, *lieWTP, *seed) // on tire au hasard les menteurs (départ annoncé et WTP)
		}
		runDay(e, chargers, vehicles, policy, memory, *pSite)

		if *days > 1 && *declared == "acn" {
			printVisits(day, vehicles, memory)
		} else if *days > 1 {
			printDay(day, vehicles, isLiar)
		}
		learnDay(vehicles, isLiar, memory, experiences)
	}

	// affichage des résultats de la simulation
	if *days > 1 {
		fmt.Printf("\nDétail du jour %d\n", *days)
	}
	printResults(e, vehicles, policy, *pSite)

	// comparaison entre les menteurs et les honnêtes
	if *liarShare > 0 {
		liars, honest := splitLiars(simu.Departures(vehicles), isLiar)
		fmt.Println()
		printGroup(fmt.Sprintf("Menteurs (départ annoncé %.1f h plus tôt, WTP x %.1f)", *lieHours, *lieWTP), liars)
		printGroup("Honnêtes", honest)
	}
}
