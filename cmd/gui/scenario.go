// Choix de la politique et de la flotte pour le GUI.
// Copié de cmd/simulation/main.go (qu'on ne touche pas) pour accepter les mêmes options.
package main

import (
	"fmt"
	"log"
	"strings"

	"sma/agt"
	"sma/config"
	"sma/env"
	"sma/simu"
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

// chooseFleet renvoie la flotte demandée en ligne de commande : acn (vraies sessions) ou random (par défaut)
func chooseFleet(name string, n int, seed uint64, mix string, e *env.Environment) []*agt.Vehicle {
	if name == "acn" {
		sessions, err := simu.ReadSessions("data/sessions_acn.csv")
		if err != nil {
			log.Fatal(err) // si le fichier n'existe pas, on ne peut pas tirer la flotte ACN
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
		return simu.BuildFleet(pool.Sample(n, seed), false, e)
	}
	return simu.GenerateFleet(n, seed, e)
}

