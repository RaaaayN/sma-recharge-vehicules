package main

import (
	"testing"

	"sma/simu"
)

// toutes les politiques doivent jouer une journée entière, et la dernière photo doit coller au bilan
func TestSimulate(t *testing.T) {
	fleet, err := drawFleet(defaultFleet())
	if err != nil {
		t.Fatal(err)
	}
	policies := []string{"market"}
	for _, s := range []string{"fcfs", "edf", "llf", "lowsoc", "equal"} {
		policies = append(policies, s, "hybrid-"+s)
	}
	for _, name := range policies {
		p := defaultSim()
		p.Policy, p.Vehicles = name, fleet
		res, err := simulate(p)
		if err != nil {
			t.Fatalf("%s : %v", name, err)
		}
		if len(res.Ticks) != ticksPerDay || len(res.DeliveredKW) != ticksPerDay {
			t.Errorf("%s : %d ticks au lieu de %d", name, len(res.Ticks), ticksPerDay)
		}
		for i, v := range res.Ticks[ticksPerDay-1].Vehicles {
			if res.Vehicles[i].GaveUp != (v.State == "a abandonné") {
				t.Errorf("%s : véhicule %d, abandon différent dans la photo et dans le bilan", name, v.ID)
			}
			if v.ReceivedKWh != res.Vehicles[i].ReceivedKWh {
				t.Errorf("%s : le véhicule %d n'a pas la même énergie dans la photo et dans le bilan", name, v.ID)
			}
			if v.State != "parti" && v.State != "a abandonné" {
				t.Errorf("%s : véhicule %d encore %q à minuit", name, v.ID, v.State)
			}
		}
	}
}

// une voiture pleine rend sa borne : elle est "chargé", pas "en attente"
func TestFullVehicleIsNotWaiting(t *testing.T) {
	p := defaultSim()
	p.Policy = "edf"
	p.Vehicles = []simu.VehicleSpec{{ID: 1, ArrivalTick: 0, DepartTick: 100, CapacityKWh: 50, MaxPowerKW: 11, SoCArrival: 0.7, SoCTarget: 0.8}}
	res, err := simulate(p)
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Ticks[99].Vehicles[0]; v.State != "chargé" || v.ChargerID != -1 {
		t.Errorf("attendu chargé et débranché, obtenu %q sur la borne %d", v.State, v.ChargerID)
	}
}

func TestInvalidInput(t *testing.T) {
	good := simu.VehicleSpec{ID: 1, ArrivalTick: 10, DepartTick: 50, CapacityKWh: 50, MaxPowerKW: 11, SoCArrival: 0.2, SoCTarget: 0.8}
	late, overfull := good, good
	late.DepartTick = 5
	overfull.SoCTarget = 1.2

	for name, change := range map[string]func(*SimParams){
		"pas de prix nul":      func(p *SimParams) { p.PriceStep = 0 },
		"aucune borne":         func(p *SimParams) { p.Chargers = 0 },
		"politique inconnue":   func(p *SimParams) { p.Policy = "hybrid-market" },
		"flotte vide":          func(p *SimParams) { p.Vehicles = nil },
		"numéro en double":     func(p *SimParams) { p.Vehicles = []simu.VehicleSpec{good, good} },
		"départ avant arrivée": func(p *SimParams) { p.Vehicles = []simu.VehicleSpec{late} },
		"charge voulue > 100":  func(p *SimParams) { p.Vehicles = []simu.VehicleSpec{overfull} },
	} {
		p := defaultSim()
		p.Vehicles = []simu.VehicleSpec{good}
		change(&p)
		if _, err := simulate(p); err == nil {
			t.Errorf("%s : aurait dû être refusé", name)
		}
	}

	f := defaultFleet()
	f.Source = "acn"
	f.Hyp.Weights = [simu.NbProfiles]float64{}
	if _, err := drawFleet(f); err == nil {
		t.Error("parts toutes nulles : aurait dû être refusé")
	}
}
