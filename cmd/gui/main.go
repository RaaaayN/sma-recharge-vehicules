// Serveur web du dashboard, alimenté par la vraie simulation.
// À lancer depuis la racine du dépôt : go run ./cmd/gui -policy=hybrid-edf -fleet=acn
// Mêmes options que cmd/simulation : -policy, -fleet, -psite, -n, -seed, -mix.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"sma/agt"
	"sma/config"
	"sma/env"
	"sma/simu"
	"sma/stats"
)

const (
	ticksPerDay = 24 * 60 / config.TickMinutes
)

// realDay joue une journée complète avec la vraie simulation et garde une photo par tick.
func realDay(policyName, fleetName string, n int, seed uint64, mix string, pSite float64) (env.SimConfig, []env.TickSnapshot, stats.Summary, error) {
	policy, err := choosePolicy(policyName)
	if err != nil {
		return env.SimConfig{}, nil, stats.Summary{}, err
	}

	chargers := env.NewACChargers(config.NbChargers)
	e := env.NewEnvironment(chargers)
	vehicles := chooseFleet(fleetName, n, seed, mix, e)
	e.SetVehicles(vehicles)
	pm := agt.NewParkingManager(0, e, config.NbChargers, policy)
	pm.MaxSitePowerKW = pSite

	cfg := env.SimConfig{
		Seed: int64(seed), Strategy: policy.Name(),
		Ticks: ticksPerDay, MinutesPerTick: config.TickMinutes,
	}
	for _, v := range vehicles {
		cfg.Vehicles = append(cfg.Vehicles, env.VehicleConfig{
			ID: v.ID, Arrival: v.ArrivalTick, Departure: v.DepartTick,
			EnergyNeeded: (v.TargetSoC - v.ArrivalSoC) * v.BatteryCapacity,
			MaxPower:     v.MaxPowerAcceptedKW,
		})
	}

	var day []env.TickSnapshot
	sim := simu.NewSimulationMA(e, pm, vehicles, chargers)
	sim.OnTick = func(s env.TickSnapshot) {
		s.PSite = pSite // la photo contient la limite par défaut : on met celle choisie
		day = append(day, s)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // arrête les goroutines des agents
	sim.Run(ctx)

	return cfg, day, stats.Summarize(simu.Departures(vehicles)), nil
}

func main() {
	policyName := flag.String("policy", "market", "market, fcfs, edf, llf, lowsoc, equal ou hybrid-<stratégie>")
	fleetName := flag.String("fleet", "random", "random ou acn")
	pSite := flag.Float64("psite", config.MaxSitePowerKW, "puissance maximale du site (kW)")
	n := flag.Int("n", config.NbVehicles, "nombre de véhicules")
	seed := flag.Uint64("seed", config.Seed, "graine")
	mix := flag.String("mix", "", "flotte acn : parts Urgent,Navetteur,Flexible, ex. 60,25,15")
	flag.Parse()

	cfg, day, summary, err := realDay(*policyName, *fleetName, *n, *seed, *mix, *pSite)
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/", http.FileServer(http.Dir("web")))

	http.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cfg)
	})

	http.HandleFunc("/summary", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(summary)
	})

	http.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming non supporté", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")

		tick := time.NewTicker(200 * time.Millisecond) // une journée en ~30 s
		defer tick.Stop()
		for _, s := range day {
			select {
			case <-r.Context().Done():
				return
			case <-tick.C:
				b, err := json.Marshal(s)
				if err != nil {
					log.Println(err)
					return
				}
				fmt.Fprintf(w, "data: %s\n\n", b)
				fl.Flush()
			}
		}
	})

	log.Println("http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
