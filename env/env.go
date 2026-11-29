// ============================================================================
// FICHIER : env/env.go
// RÔLE : Représente l'Environnement (E) du modèle de Ferber.
//        Centralise l'horloge, les bornes passives (O, définies dans site.go),
//        la flotte de véhicules et l'historique des métriques de manière
//        thread-safe (embarque sync.RWMutex comme AgentPI dans le cours).
// IMPORTS : "sync", "math", "sma/agt", "sma/config".
// ============================================================================
//
// CE QUI EST DÉJÀ CODÉ ICI :
// 1. Struct ArchivedTick : structure de sauvegarde d'un pas de temps pour l'export CSV
//    (Tick, Price, TotalPowerKW, PluggedVehicles).
// 2. Struct Environment : embarque sync.RWMutex et stocke tick, chargers []Charger
//    (objets passifs de site.go), ags []*agt.Vehicle et history []ArchivedTick.
// 3. GetBasePrice() float64 : calcule le tarif plancher à l'heure courante
//    (protégé par RLock/RUnlock, implémente une partie de agt.ManagerEnv).
//
// CE QU'IL RESTE À CODER DANS CE FICHIER :
// 1. Constructeur NewEnvironment(chargers []Charger, vehicles []*agt.Vehicle) *Environment.
// 2. Méthodes de l'interface agt.VehicleEnv (appelées par les goroutines Vehicle) :
//    - CurrentTick() int              : lecture protégée (RLock/RUnlock)
//    - TryPlug(vehicleID int)         : écriture protégée (Lock/Unlock), attribue une borne libre
//    - Unplug(vehicleID, chargerID)   : écriture protégée (Lock/Unlock), libère la borne
// 3. Méthodes d'orchestration (appelées par SimulationMA & ManagerEnv) :
//    - SetTick(t int)
//    - GetPluggedVehicles() []*agt.Vehicle
//    - ApplyPhysics(powerPerVehicle map[int]float64) float64 : recharge les batteries
//      (DeltaSoC sur 10 min) et renvoie la puissance totale consommée (kW).
//    - ArchiveTick(tick int, price, totalPowerKW float64, nPlugged int)
// ============================================================================


package env

import(
	"sync"
	"sma/agt"
	"sma/config"
)

type ArchivedTick struct {
	Tick             int
	Price float64
	TotalPowerKW     float64
	PluggedVehicles  int
}

type Environment struct {
	sync.RWMutex
	tick     int
	chargers []Charger      // O : les bornes de recharge (définies dans site.go)
	ags      []*agt.Vehicle // A : tous les véhicules de la simulation
	history  []ArchivedTick   // Historique des 144 ticks pour l'analyse
}
//Il va falloir définir le tick RLock() / RUnlock() pour laisser les goroutines lire l’heure en même temps

//Il va falloir définir l'object statique borne de la simulation 
// --> sync.RWMutex pour faire en sorte que seul un vehicule en même temps puisse essayer de se plug et unplug en même temps

func (e *Environment) GetBasePrice() float64 {
	e.RLock()
	defer e.RUnlock()
	return config.ComputeBasePrice(e.tick)
}