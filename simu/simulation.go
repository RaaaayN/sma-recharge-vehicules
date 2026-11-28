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

import(
	"sma/env"
	"sma/agt"
	"context"
)

//J'ai repris le modèle de Ferber - CM3 SMA (sachant que A <= O <= E) <= c'est pour dire inclu ou égal (j'ai pas trouvé le symbole)
type SimulationMA struct {
	env     *env.Environment 	//E
	manager *agt.ParkingManager //A
	agts    []*agt.Vehicle      //A
	objects []env.Charger		//O       
}

func NewSimulationMA(e *env.Environment, pm *agt.ParkingManager, vehicles []*agt.Vehicle, chargers []env.Charger) *SimulationMA {
	return &SimulationMA{
		env:     e,
		manager: pm,
		agts:    vehicles,
		objects: chargers,
	}
}

func (simu *SimulationMA) Run(ctx context.Context) {
	for _, v := range simu.agts {
		v.Start(ctx)
	}

	for tick := 0; tick < 24*60/config.TickMinutes; tick++ {
		//1 avancer l'horloge de la simu
		sim.env.SetTick(tick)

		//2 envoyer le message NewTick à tous les véhicules (shuffle => ordre aléatoire : slide 25 CM3 SMA ;) )
		sim.SendNewTickToVehicles(ctx, tick)

		//3 Appeler le manageeeeeer pour lancer la négoce 
		pluggedVehicles := sim.env.GetPluggedVehicles()
		

		//4 Applique la recharge 

}

