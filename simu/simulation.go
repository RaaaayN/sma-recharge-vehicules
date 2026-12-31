// ============================================================================
// FICHIER : cmd/simu/simulation.go
// RÔLE : Moteur de simulation (SimulationMA du cours IA04, modèle de Ferber
//        <E, O, A, R>). Ne prend aucune décision à la place des agents : joue
//        uniquement le rôle de métronome temporel et d'enregistreur des métriques.
// IMPORTS : "context", "math/rand/v2", "sync", "sma/agt", "sma/config", "sma/env".
// ============================================================================
//
// CE QUI EST CODÉ ICI :
// 1. Struct SimulationMA & constructeur NewSimulationMA(...) :
//    - Rassemble l'environnement (env *env.Environment), les agents actifs
//      (manager *agt.ParkingManager et agts []*agt.Vehicle) et les objets
//      passifs (objects []env.Charger).
//
// 2. Méthode Run(ctx context.Context) :
//    - Démarre toutes les goroutines agents une seule fois (manager.Start et v.Start).
//    - Boucle sur les 144 ticks de la journée en 5 phases :
//      * PHASE 1 (Horloge)             : sim.env.SetTick(tick)
//      * PHASE 2 (Autonomie spatiale)  : sim.SendNewTickToVehicles(ctx)
//      * PHASE 3 (Marché décentralisé) : sim.LaunchMarket(ctx)
//      * PHASE 4 (Physique)            : sim.env.ApplyPhysics(sim.manager.PowerPerVehicle)
//      * PHASE 5 (Archivage)           : sim.log(...)
//
// 3. SendNewTickToVehicles(ctx) :
//    - Mélange aléatoirement l'ordre des véhicules (rand.Shuffle, anti-biais d'ordre)
//      et envoie NewTick dans chaque v.Cin avec un sync.WaitGroup.
//
// 4. LaunchMarket(ctx) :
//    - Envoie le signal StartMarket dans manager.Cin et attend la convergence du
//      tâtonnement walrasien via un sync.WaitGroup.
//
// 5. log(...) :
//    - Enregistre les métriques du tick dans l'environnement (ArchiveTick).
//    (Optionnel : ajouter une méthode privée print() pour l'affichage terminal).
// ============================================================================

package simu

import (
	"context"
	"sma/agt"
	"sma/config"
	"sma/env"
	"sort"
	"sync"
)

// J'ai repris le modèle de Ferber - CM3 SMA (sachant que A <= O <= E) <= c'est pour dire inclu ou égal (j'ai pas trouvé le symbole)
type SimulationMA struct {
	env     *env.Environment    //E
	manager *agt.ParkingManager //A
	agts    []*agt.Vehicle      //A
	objects []env.Charger       //O

	OnTick func(env.TickSnapshot) // la fonction à appeler à chaque tick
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
	sim.manager.Start(ctx)
	for _, v := range sim.agts {
		v.Start(ctx)
	}

	for tick := 0; tick < int(24*60/config.TickMinutes); tick++ {
		//1 avancer l'horloge de la simu
		sim.env.SetTick(tick)

		//2 envoyer le message NewTick à tous les véhicules (shuffle => ordre aléatoire : slide 25 CM3 SMA ;) )
		sim.SendNewTickToVehicles(ctx)

		//3 Appeler le manageeeeeer pour lancer la négoce
		sim.LaunchMarket(ctx) //powerGivenPerVehicle est une map[vehicleID]powerKW

		//4 Applique la recharge
		totalPowerKW := sim.env.ApplyCharge(sim.manager.PowerPerVehicle, sim.manager.FinalPrice)

		//5 save
		sim.log(tick, sim.manager.FinalPrice, totalPowerKW, len(sim.manager.PowerPerVehicle))

		if sim.OnTick != nil {
			sim.OnTick(sim.env.Snapshot(sim.manager.PowerPerVehicle, sim.manager.FinalPrice))
		}
	}
}

// ordre de distribution de l'électircité à chaque tick : d'abord les véhicules branchés, ensuite les véhicules en attente du + anciennement arrivé au + récent et selon id en cas d'égalité
func (sim *SimulationMA) SendNewTickToVehicles(ctx context.Context) {
	// copie de la liste pour ne pas modifier l'ordre de sim.agts
	ordered := make([]*agt.Vehicle, len(sim.agts))
	copy(ordered, sim.agts)

	// renvoie true si le véhicule a doit passer avant le véhicule b
	sort.SliceStable(ordered, func(i, j int) bool {
		a, b := ordered[i], ordered[j]
		aPlugged := a.State == agt.VehiclePlugged
		bPlugged := b.State == agt.VehiclePlugged
		if aPlugged != bPlugged {
			return aPlugged // les branchés passent en premier
		}
		if a.ArrivalTick != b.ArrivalTick {
			return a.ArrivalTick < b.ArrivalTick // puis le plus ancien arrivé
		}
		return a.ID < b.ID // égalité : le plus petit identifiant
	})

	for _, v := range ordered {
		var wg sync.WaitGroup
		wg.Add(1)
		msg := agt.Message{Type: agt.NewTick, From: -1, Wg: &wg}
		select {
		case <-ctx.Done():
			return
		case v.Cin <- msg:
		}
		wg.Wait() // Wait pour attendre que ce véhicule ait fini avant de passer au suivant
	}
}

func (sim *SimulationMA) LaunchMarket(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Add(1)

	msg := agt.Message{
		Type: agt.StartMarket,
		From: -1,
		Wg:   &wg,
	}

	select {
	case <-ctx.Done():
		wg.Done()
		return

	case sim.manager.Cin <- msg:
	}

	wg.Wait()

}

func (sim *SimulationMA) log(tick int, price float64, totalPowerKW float64, nPlugged int) {
	sim.env.ArchiveTick(tick, price, totalPowerKW, nPlugged)
}

//il reste à faire une methode print si on veut
