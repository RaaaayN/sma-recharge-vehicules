// ============================================================================
// FICHIER : simu/simulation_test.go
// lance une journée complète avec chaque politique des règles physiques qui doivent toujours être vraies
// lancer go test ./simu/ -v
// ============================================================================

package simu

import (
	"context"
	"math"
	"sma/agt"
	"sma/config"
	"sma/env"
	"sma/strategies"
	"testing"
)

// runDay lance une journée complète avec la politique donnée (même scénario que le main pour le moment)
func runDay(policy agt.ChargingPolicy) (*env.Environment, []*agt.Vehicle) {
	chargers := env.NewACChargers(config.NbChargers)
	e := env.NewEnvironment(chargers)
	vehicles := GenerateFleet(config.NbVehicles, config.Seed, e)
	e.SetVehicles(vehicles)
	pm := agt.NewParkingManager(0, e, config.NbChargers, policy)
	sim := NewSimulationMA(e, pm, vehicles, chargers)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sim.Run(ctx)
	return e, vehicles
}

// allPolicies renvoie toutes les politiques à tester
func allPolicies() []agt.ChargingPolicy {
	price := config.FixedPriceEurKWh
	minKW := config.MinChargerPowerKW
	tickHours := float64(config.TickMinutes) / 60.0
	edf := strategies.EDF{MinKW: minKW}
	return []agt.ChargingPolicy{
		agt.MarketPolicy{PriceStep: config.PriceStep, MaxPrice: config.MaxPriceMarket},
		agt.FixedPricePolicy{Price: price, Strategy: strategies.FCFS{MinKW: minKW}},
		agt.FixedPricePolicy{Price: price, Strategy: edf},
		agt.FixedPricePolicy{Price: price, Strategy: strategies.LLF{TickHours: tickHours, MinKW: minKW}},
		agt.FixedPricePolicy{Price: price, Strategy: strategies.LowestSoCFirst{MinKW: minKW}},
		agt.FixedPricePolicy{Price: price, Strategy: strategies.EqualShare{}},
		agt.HybridPolicy{PriceStep: config.PriceStep, MaxPrice: config.MaxPriceMarket, Strategy: edf},
	}
}

// test : à aucun tick, quelle que soit la politique, la puissance délivrée ne dépasse P_site
func TestPSiteNeverExceeded(t *testing.T) {
	for _, policy := range allPolicies() {
		e, _ := runDay(policy)
		for _, h := range e.History() {
			if h.TotalPowerKW > config.MaxSitePowerKW+1e-6 { // petite tolérance pour les arrondis
				t.Errorf("%s : au tick %d, puissance %.2f kW > P_site %.0f kW", policy.Name(), h.Tick, h.TotalPowerKW, config.MaxSitePowerKW)
			}
		}
	}
}

// test qui vérifie que l'énergie délivrée par le parking sur la journée est égale à l'énergie entrée dans les batteries
func TestEnergyConservation(t *testing.T) {
	tickHours := float64(config.TickMinutes) / 60.0
	for _, policy := range allPolicies() {
		e, vehicles := runDay(policy)

		// énergie délivrée : somme sur les ticks
		delivered := 0.0
		for _, h := range e.History() {
			delivered += h.TotalPowerKW * tickHours
		}

		// énergie stockée : somme sur les véhicules
		stored := 0.0
		for _, v := range vehicles {
			stored += (v.CurrentSoC - v.ArrivalSoC) * v.BatteryCapacity
		}

		if math.Abs(delivered-stored) > 1e-6 {
			t.Errorf("%s : énergie délivrée %.4f kWh mais énergie stockée dans les batteries %.4f kWh", policy.Name(), delivered, stored)
		}
	}
}
