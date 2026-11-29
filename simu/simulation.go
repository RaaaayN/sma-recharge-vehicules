// ============================================================================
// FICHIER : cmd/simulation/simu.go
// RÔLE : Moteur de simulation (SimulationMA du cours IA04).
//        Ne prend aucune décision à la place des agents : joue uniquement le rôle
//        de métronome temporel et d'enregistreur des métriques (KPIs / CSV).
// IMPORTS : "context", "sync", "math/rand/v2", "sma/agt", "sma/env", "sma/config".
// ============================================================================
//
// CE QU'IL FAUT CODER ICI :
// 1. Struct SimulationMA :
//    - env     *env.Environment
//    - manager *agt.ParkingManager
//    - agts    []*agt.Vehicle
//
// 2. Méthode Run(ctx context.Context) :
//    - Démarre toutes les goroutines agents une seule fois : `for _, v := range simu.agts { v.Start(ctx) }`
//    - Boucle sur les 144 ticks de la journée (`for tick := 0; tick < 144; tick++`) :
//      * PHASE 1 (Horloge) : simu.env.SetTick(tick)
//      * PHASE 2 (Autonomie spatiale) : mélange l'ordre d'envoi (rand.Shuffle),
//        crée un sync.WaitGroup, envoie `NewTick` à tous les véhicules et fait `wg.Wait()`.
//      * PHASE 3 (Marché) : récupère les véhicules branchés et appelle
//        `price, allocs := simu.manager.Negotiate(ctx, tick, basePrice, plugged)`
//      * PHASE 4 (Physique & Logs) : appelle `simu.env.ApplyPhysics(allocs)` et enregistre
//        les résultats du tick (prix, puissance totale, recettes, coûts, pénalités).
// ============================================================================

package simu

import (
	"context"
	"math/rand/v2"
	"sma/agt"
	"sma/config"
	"sma/env"
	"sync"
)

// J'ai repris le modèle de Ferber - CM3 SMA (sachant que A <= O <= E) <= c'est pour dire inclu ou égal (j'ai pas trouvé le symbole)
type SimulationMA struct {
	env     *env.Environment    //E
	manager *agt.ParkingManager //A
	agts    []*agt.Vehicle      //A
	objects []env.Charger       //O
}

func NewSimulationMA(e *env.Environment, pm *agt.ParkingManager, vehicles []*agt.Vehicle, chargers []env.Charger) *SimulationMA {
	return &SimulationMA{
		env:     e,
		manager: pm,
		agts:    vehicles,
		objects: chargers,
	}
}

func (sim *SimulationMA) Run(ctx context.Context) {
	for _, v := range sim.agts {
		v.Start(ctx)
	}

	for tick := 0; tick < int(24*60/config.TickMinutes); tick++ {
		//1 avancer l'horloge de la simu
		sim.env.SetTick(tick)

		//2 envoyer le message NewTick à tous les véhicules (shuffle => ordre aléatoire : slide 25 CM3 SMA ;) )
		sim.SendNewTickToVehicles(ctx)

		//3 Appeler le manageeeeeer pour lancer la négoce
		pluggedVehicles := sim.env.GetPluggedVehicles()
		basePrice := config.ComputeBasePrice(tick)
		price, powerGivenPerVehicle := sim.manager.Negotiate(ctx, basePrice, pluggedVehicles) //powerGivenPerVehicle est une map[vehicleID]powerKW

		//4 Applique la recharge
		totalPowerKW := sim.env.ApplyPhysics(powerGivenPerVehicle)

		//5 save
		sim.log(tick, price, totalPowerKW, len(pluggedVehicles))

	}
}

func (sim *SimulationMA) SendNewTickToVehicles(ctx context.Context) {
	shuffled := make([]*agt.Vehicle, len(sim.agts))
	copy(shuffled, sim.agts)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	var wg sync.WaitGroup

	for _, v := range shuffled {

		wg.Add(1)
		msg := agt.Message{
			Type: agt.NewTick,
			From: -1,
			Wg:   &wg,
		}

		select {
		case <-ctx.Done():
			wg.Done()
			return
		case v.Cin <- msg:
		}

	}

	wg.Wait()

}

func (sim *SimulationMA) log(tick int, price float64, totalPowerKW float64, nPlugged int) {
	sim.env.ArchiveTick(tick, price, totalPowerKW, nPlugged)
}

//il reste à faire une methode print si on veut
