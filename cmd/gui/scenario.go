// Ce que le GUI sait faire : tirer une flotte, puis jouer une journée sur une flotte donnée.
// Le choix de la politique reprend cmd/simulation/main.go, avec les prix réglables.
package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"sma/agt"
	"sma/config"
	"sma/env"
	"sma/simu"
	"sma/stats"
	"sma/strategies"
)

const (
	ticksPerDay = 24 * 60 / config.TickMinutes
	maxVehicles = 500
	maxChargers = 60
)

// FleetParams : tout ce qui décide du tirage d'une flotte
type FleetParams struct {
	Source   string // "random" ou "acn"
	N        int
	Seed     uint64
	Profiles []simu.Profile  // flotte random : parts et intervalles de chaque profil
	Hyp      simu.Hypotheses // flotte acn : ce que les vraies sessions ne contiennent pas
}

// SimParams : tout ce qui décide d'une journée de simulation
type SimParams struct {
	Policy     string // market, fcfs, edf, llf, lowsoc, equal ou hybrid-<stratégie>
	PSite      float64
	Chargers   int
	FixedPrice float64
	PriceStep  float64
	MaxPrice   float64
	Vehicles   []simu.VehicleSpec
}

// VehicleResult : bilan d'un véhicule à la fin de la journée
type VehicleResult struct {
	stats.Departure
	Score float64
}

// SimResult : la journée complète, rejouée ensuite par le navigateur
type SimResult struct {
	Name           string // nom lisible de la politique
	MinutesPerTick int
	Ticks          []env.TickSnapshot // une photo par tick
	DeliveredKW    []float64          // puissance réellement reçue par les batteries, par tick
	Vehicles       []VehicleResult    // même ordre que SimParams.Vehicles
	Summary        stats.Summary
}

func defaultFleet() FleetParams {
	return FleetParams{
		Source: "random", N: config.NbVehicles, Seed: config.Seed,
		Profiles: simu.Profiles, Hyp: simu.DefaultHypotheses(),
	}
}

func defaultSim() SimParams {
	return SimParams{
		Policy: "market", PSite: config.MaxSitePowerKW, Chargers: config.NbChargers,
		FixedPrice: config.FixedPriceEurKWh, PriceStep: config.PriceStep, MaxPrice: config.MaxPriceMarket,
	}
}

// drawFleet tire les fiches des véhicules. Mêmes paramètres = mêmes véhicules.
func drawFleet(p FleetParams) ([]simu.VehicleSpec, error) {
	if p.N < 1 || p.N > maxVehicles {
		return nil, fmt.Errorf("le nombre de véhicules doit être entre 1 et %d", maxVehicles)
	}

	var specs []simu.VehicleSpec
	switch p.Source {
	case "random":
		if len(p.Profiles) != simu.NbProfiles {
			return nil, fmt.Errorf("il faut %d profils", simu.NbProfiles)
		}
		shares := make([]float64, len(p.Profiles))
		for i, profile := range p.Profiles {
			shares[i] = profile.Share
		}
		total, err := sumShares(shares)
		if err != nil {
			return nil, err
		}
		for i := range p.Profiles {
			p.Profiles[i].Share /= total // 60/25/15 ou 0,6/0,25/0,15 : même résultat
		}
		specs = simu.GenerateSpecs(p.N, p.Seed, p.Profiles)

	case "acn":
		if _, err := sumShares(p.Hyp.Weights[:]); err != nil {
			return nil, err
		}
		if len(p.Hyp.Batteries) == 0 {
			return nil, errors.New("il faut au moins une catégorie de batterie")
		}
		sessions, err := simu.ReadSessions("data/sessions_acn.csv")
		if err != nil {
			return nil, err
		}
		pool, err := simu.NewPool(sessions)
		if err != nil {
			return nil, err
		}
		pool.Hyp = p.Hyp
		specs = pool.Sample(p.N, p.Seed)

	default:
		return nil, fmt.Errorf("source de flotte inconnue : %q", p.Source)
	}

	if err := checkFleet(specs); err != nil {
		return nil, fmt.Errorf("ces réglages donnent une flotte impossible : %w", err)
	}
	return specs, nil
}

func sumShares(shares []float64) (float64, error) {
	total := 0.0
	for _, s := range shares {
		if s < 0 {
			return 0, errors.New("la part d'un profil ne peut pas être négative")
		}
		total += s
	}
	if total <= 0 {
		return 0, errors.New("au moins un profil doit avoir une part positive")
	}
	return total, nil
}

// checkFleet refuse les fiches qui n'ont pas de sens (la flotte est modifiable à la main dans le GUI).
// Les conditions sont écrites avec ! pour refuser aussi les NaN.
func checkFleet(specs []simu.VehicleSpec) error {
	if len(specs) == 0 {
		return errors.New("la flotte est vide")
	}
	if len(specs) > maxVehicles {
		return fmt.Errorf("pas plus de %d véhicules", maxVehicles)
	}
	seen := map[int]bool{}
	for _, s := range specs {
		switch {
		case seen[s.ID]:
			return fmt.Errorf("deux véhicules portent le numéro %d", s.ID)
		case s.Profile < 0 || s.Profile >= simu.NbProfiles:
			return fmt.Errorf("véhicule %d : profil inconnu", s.ID)
		case s.ArrivalTick < 0 || s.DepartTick <= s.ArrivalTick || s.DepartTick >= ticksPerDay:
			return fmt.Errorf("véhicule %d : il doit arriver avant de partir, dans la même journée", s.ID)
		case !(s.CapacityKWh > 0) || !(s.MaxPowerKW > 0):
			return fmt.Errorf("véhicule %d : la batterie et la puissance doivent être positives", s.ID)
		case !(s.SoCArrival >= 0 && s.SoCArrival <= s.SoCTarget && s.SoCTarget <= 1):
			return fmt.Errorf("véhicule %d : il faut 0 %% ≤ charge à l'arrivée ≤ charge voulue ≤ 100 %%", s.ID)
		case !(s.Alpha >= 0 && s.Beta >= 0 && s.Gamma >= 0 && s.Gamma <= 1):
			return fmt.Errorf("véhicule %d : α et β doivent être positifs, γ entre 0 et 1", s.ID)
		case !(s.MinKWh >= 0 && s.BudgetEurKWh >= 0 && s.WWait >= 0 && s.WCost >= 0 && s.WDepart >= 0):
			return fmt.Errorf("véhicule %d : énergie minimale, budget et poids ne peuvent pas être négatifs", s.ID)
		}
		seen[s.ID] = true
	}
	return nil
}

// simulate joue une journée complète avec la vraie simulation et garde une photo par tick.
func simulate(p SimParams) (*SimResult, error) {
	switch {
	case !(p.PSite > 0):
		return nil, errors.New("la puissance du site doit être positive")
	case p.Chargers < 1 || p.Chargers > maxChargers:
		return nil, fmt.Errorf("le nombre de bornes doit être entre 1 et %d", maxChargers)
	case !(p.FixedPrice >= 0):
		return nil, errors.New("le prix fixe ne peut pas être négatif")
	case !(p.PriceStep >= 0.001): // un pas nul ferait tourner le marché sans fin
		return nil, errors.New("le pas de prix doit être d'au moins 0,001 €/kWh")
	case !(p.MaxPrice > 0 && p.MaxPrice <= 5):
		return nil, errors.New("le prix maximum doit être entre 0 et 5 €/kWh")
	}
	if err := checkFleet(p.Vehicles); err != nil {
		return nil, err
	}
	policy, err := choosePolicy(p)
	if err != nil {
		return nil, err
	}

	chargers := env.NewACChargers(p.Chargers)
	e := env.NewEnvironment(chargers)
	vehicles := simu.BuildFleet(p.Vehicles, e)
	e.SetVehicles(vehicles)
	pm := agt.NewParkingManager(0, e, p.Chargers, policy)
	pm.MaxSitePowerKW = p.PSite

	res := &SimResult{Name: policy.Name(), MinutesPerTick: config.TickMinutes}
	sim := simu.NewSimulationMA(e, pm, vehicles, chargers)
	sim.OnTick = func(s env.TickSnapshot) {
		s.PSite = p.PSite // la photo contient la limite par défaut : on met celle choisie
		res.Ticks = append(res.Ticks, s)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // arrête les goroutines des agents
	sim.Run(ctx)

	for _, h := range e.History() {
		res.DeliveredKW = append(res.DeliveredKW, h.TotalPowerKW)
	}
	departures := simu.Departures(vehicles)
	for _, d := range departures {
		res.Vehicles = append(res.Vehicles, VehicleResult{d, stats.Score(d)})
	}
	res.Summary = stats.Summarize(departures)
	return res, nil
}

// chooseStrategy renvoie la stratégie de répartition de puissance correspondant au nom donné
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

// choosePolicy renvoie la politique de recharge :
//   - "market" : pricing seul
//   - "hybrid-<strat>" : pricing, puis la stratégie <strat> si le prix max est atteint
//   - "<strat>" : prix fixe + la stratégie <strat>
func choosePolicy(p SimParams) (agt.ChargingPolicy, error) {
	if p.Policy == "market" {
		return agt.MarketPolicy{PriceStep: p.PriceStep, MaxPrice: p.MaxPrice}, nil
	}
	name, isHybrid := strings.CutPrefix(p.Policy, "hybrid-")
	strategy, err := chooseStrategy(name)
	if err != nil {
		return nil, err
	}
	if isHybrid {
		return agt.HybridPolicy{PriceStep: p.PriceStep, MaxPrice: p.MaxPrice, Strategy: strategy}, nil
	}
	return agt.FixedPricePolicy{Price: p.FixedPrice, Strategy: strategy}, nil
}
