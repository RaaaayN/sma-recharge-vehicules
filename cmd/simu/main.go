// Serveur web du dashboard, alimenté par des données factices.
// À remplacer par la vraie simulation quand elle tournera.
// À lancer depuis la racine du dépôt : go run ./cmd/simu
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"time"

	"sma/config"
	"sma/env"
)

const (
	nVehicles   = 15
	ticksPerDay = 24 * 60 / config.TickMinutes
	capacityKWh = 50.0
	targetSoc   = 0.8
)

func fakeDay(seed uint64) (env.SimConfig, []env.TickSnapshot) {
	r := rand.New(rand.NewPCG(seed, 0))
	cfg := env.SimConfig{
		Seed: int64(seed), Strategy: "Données factices",
		Ticks: ticksPerDay, MinutesPerTick: config.TickMinutes,
	}

	soc := make([]float64, nVehicles)
	for i := range soc {
		soc[i] = 0.2 + 0.3*r.Float64()
		arrival := 42 + r.IntN(18) // entre 7h et 10h
		cfg.Vehicles = append(cfg.Vehicles, env.VehicleConfig{
			ID: i, Arrival: arrival, Departure: arrival + 30 + r.IntN(30),
			EnergyNeeded: (targetSoc - soc[i]) * capacityKWh,
			MaxPower:     config.MaxChargerPowerKW,
		})
	}

	const dtHours = float64(config.TickMinutes) / 60
	var day []env.TickSnapshot
	for t := range ticksPerDay {
		s := env.TickSnapshot{T: t, PSite: config.MaxSitePowerKW, Price: config.ComputeBasePrice(t)}
		demand := 0.0
		for i, v := range cfg.Vehicles {
			vs := env.VehicleSnapshot{ID: v.ID, State: "absent", Soc: soc[i], TargetSoc: targetSoc, ChargerID: -1}
			switch {
			case t >= v.Departure:
				vs.State = "parti"
			case t >= v.Arrival:
				vs.State, vs.ChargerID = "chargé", i
				if need := (targetSoc - soc[i]) * capacityKWh; need > 0.01 {
					vs.State = "en charge"
					vs.AllocatedKW = min(v.MaxPower, need/dtHours)
					demand += vs.AllocatedKW
				}
			}
			s.Vehicles = append(s.Vehicles, vs)
		}

		// Au-delà de la limite : partage proportionnel et prix qui monte (imitation du marché).
		ratio := 1.0
		if demand > s.PSite {
			ratio = s.PSite / demand
			s.Price = min(config.MaxPriceMarket, s.Price+(demand-s.PSite)*config.PriceStep)
		}
		for i := range s.Vehicles {
			vs := &s.Vehicles[i]
			vs.AllocatedKW *= ratio
			soc[i] += vs.AllocatedKW * dtHours / capacityKWh
			vs.Soc = soc[i]
			vs.EnergyNeeded = max(0, (targetSoc-soc[i])*capacityKWh)
			s.TotalAllocated += vs.AllocatedKW
		}
		day = append(day, s)
	}
	return cfg, day
}

func main() {
	cfg, day := fakeDay(1)

	http.Handle("/", http.FileServer(http.Dir("web")))

	http.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cfg)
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