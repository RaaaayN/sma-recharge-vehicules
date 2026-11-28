// ============================================================================
// FICHIER : env/env.go
// RÔLE : Représente l'Environnement (E) et les Objets passifs (O = les 20 bornes)
//        du modèle de Ferber. Gère l'état partagé de manière thread-safe.
// IMPORTS : "sync", "math/rand/v2", "sma/agt", "sma/config".
// ============================================================================
//
// CE QU'IL FAUT CODER ICI :
// 1. Struct Charger (Objet passif O) :
//    - ID int, IsOccupied bool, VehicleID int, MaxPowerKW float64
//
// 2. Struct Environment (embarque sync.RWMutex comme AgentPI dans le cours) :
//    - sync.RWMutex
//    - tick int
//    - chargers []Charger    (les 20 bornes physiques)
//    - ags []*agt.Vehicle    (la liste des agents véhicules présents dans le monde)
//
// 3. Méthodes implémentant l'interface agt.ParkingEnv (appelées par les goroutines Vehicle) :
//    - CurrentTick() int             : protégé par RLock() / RUnlock()
//    - TryPlug(vehicleID int)        : protégé par Lock() / Unlock(), attribue une borne libre
//    - Unplug(vehicleID, chargerID)  : protégé par Lock() / Unlock(), libère la borne
//
// 4. Méthodes d'administration (appelées par SimulationMA entre deux phases) :
//    - SetTick(t int)
//    - GetPluggedVehicles() []*agt.Vehicle
//    - ApplyPhysics(allocations map[int]float64) : recharge les batteries (DeltaSoC)
//      et renvoie la puissance totale consommée (kW) sur le tick.
// ============================================================================

package env


type Environment interface {
	GetArguments() []string
	AddArgument(arg string)
	SetArgument(index int, arg string)
	SetArguments(args []string)
}
//Il va falloir définir le tick RLock() / RUnlock() pour laisser les goroutines lire l’heure en même temps

//Il va falloir définir l'object statique borne de la simulation 
// --> sync.RWMutex pour faire en sorte que seul un vehicule en même temps puisse essayer de se plug et unplug en même temps

