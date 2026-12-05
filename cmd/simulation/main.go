// ============================================================================
// FICHIER : cmd/simulation/main.go
// RÔLE : Construit le système multi-agents (environnement, bornes,
//        véhicules, manager), lance une journée de simulation avec la politique
//        choisie en ligne de commande, puis affiche un résumé.
// EXEMPLES :
//   go run ./cmd/simulation -policy=edf
//   go run ./cmd/simulation -policy=market
// ============================================================================

package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"sma/agt"
	"sma/config"
	"sma/env"
	"sma/simu"
	"sma/strategies"
)

// fonction qui permet de choisir une des stratégies de recharge en fonction de l'argument donnée en ligne de commande
func choosePolicy(name string) (agt.ChargingPolicy, error) {
	price := config.FixedPriceEurKWh
	minKW := 1.4
	tickHours := float64(config.TickMinutes) / 60.0

	switch name {
	case "market": // pricing
		return agt.MarketPolicy{PriceStep: config.PriceStep, MaxPrice: config.MaxPriceMarket}, nil
	case "fcfs": // prix fixe + premier arrivé premier servi
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.FCFS{MinKW: minKW}}, nil
	case "edf": // prix fixe + départ le plus proche d'abord
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.EDF{MinKW: minKW}}, nil
	case "llf": // prix fixe + plus petite laxité d'abord
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.LLF{TickHours: tickHours, MinKW: minKW}}, nil
	case "lowsoc": // prix fixe + batterie la plus vide d'abord
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.LowestSoCFirst{MinKW: minKW}}, nil
	case "equal": // prix fixe + partage équitable
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.EqualShare{}}, nil
	}
	return nil, fmt.Errorf("politique inconnue : %q", name)
}

func main() {
	// les flags c'est les paramètres modifiables en ligne de commande
	policyName := flag.String("policy", "market", "market, fcfs, edf, llf, lowsoc ou equal") // market est la stratégie par défaut si aucun argument n'est donné
	flag.Parse()

	policy, err := choosePolicy(*policyName)
	if err != nil {
		fmt.Println(err)
		os.Exit(1) // si pas de stratégie indiquée en argument, soulève une erreur
	}

	chargers := env.NewACChargers(config.NbChargers)                  // on crée le bonnombre de bornes
	e := env.NewEnvironment(chargers)                                 // on crée l'environnement avec les bornes
	vehicles := simu.GenerateFleet(config.NbVehicles, config.Seed, e) // on génère la flotte de véhicules
	e.SetVehicles(vehicles)

	pm := agt.NewParkingManager(0, e, config.NbChargers, policy) // configuration du manager avec le nombre de bornes et la politique choisies

	// lancement de  la simulation
	sim := simu.NewSimulationMA(e, pm, vehicles, chargers)
	ctx, cancel := context.WithCancel(context.Background()) // signal d'arrêt partagé par toutes les goroutines
	defer cancel()                                          // on arrête les goroutines des agents à  la fin du main
	sim.Run(ctx)

	// affichage des résultats de la simulation
	fmt.Printf("Stratégie : %s | P_site = %.0f kW | %d bornes | %d véhicules\n\n", policy.Name(), config.MaxSitePowerKW, config.NbChargers, config.NbVehicles)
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

	// résumé qui précise combien de véhicules ont atteint leur objectif de charge
	reached := 0
	for _, v := range vehicles {
		if v.CurrentSoC >= v.TargetSoC-0.01 { // tolérance de 1 % pour les arrondis
			reached++
		}
	}

	fmt.Printf("Recette du parking : %.2f €\n", totalCost)
	fmt.Printf("Véhicules ayant atteint leur objectif : %d / %d\n", reached, len(vehicles))
}
