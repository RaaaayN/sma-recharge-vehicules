// ============================================================================
// FICHIER : env/env.go
// RÔLE : Représente l'Environnement (E) du modèle de Ferber.
//        Centralise l'horloge, les bornes passives (O, définies dans site.go),
//        la flotte de véhicules et l'historique des métriques de manière
//        thread-safe (embarque sync.RWMutex comme AgentPI dans le cours).
// IMPORTS : "sync", "math", "sma/agt", "sma/config".
// ============================================================================
//
// CE QUI EST CODÉ ICI :
// 1. Struct ArchivedTick : structure de sauvegarde d'un pas de temps pour l'export CSV
//    (Tick, Price, TotalPowerKW, PluggedVehicles).
// 2. Struct Environment : embarque sync.RWMutex et stocke tick, chargers []Charger
//    (objets passifs de site.go), ags []*agt.Vehicle et history []ArchivedTick.
// 3. GetBasePrice() float64 : calcule le tarif plancher à l'heure courante
//    (protégé par RLock/RUnlock, implémente une partie de agt.ManagerEnv).
// ============================================================================

//Il manque la fonction NewEnvrionment et ApplyCharge()
//On peut aussi faire une fonction pour exporter des métriques dans un fichier CSV.

package env

import (
	"sma/agt"
	"sma/config"
	"sync"
)

type ArchivedTick struct {
	Tick            int
	Price           float64
	TotalPowerKW    float64
	PluggedVehicles int
}

type Environment struct {
	sync.RWMutex
	tick     int
	chargers []Charger      // O : les bornes de recharge (définies dans site.go)
	agts      []*agt.Vehicle // A : tous les véhicules de la simulation
	history  []ArchivedTick // Historique des 144 ticks pour l'analyse
}

//Il va falloir définir le tick RLock() / RUnlock() pour laisser les goroutines lire l’heure en même temps

//Il va falloir définir l'object statique borne de la simulation
// --> sync.RWMutex pour faire en sorte que seul un vehicule en même temps puisse essayer de se plug et unplug en même temps



//Méthode de l'interface VehicleEnv de vehicle.go
func (e *Environment) CurrentTick() int {
	e.RLock()
	defer e.RUnlock()
	return e.tick
}

func (e *Environment) TryPlug(vehicleID int) (int, bool) {
	e.Lock()
	defer e.Unlock()
	for i := range e.chargers {
		if e.chargers[i].Occupant == -1 {
			e.chargers[i].Occupant = vehicleID
			return e.chargers[i].ID, true
		}
	}
	return -1, false
}

func (e *Environment) Unplug(vehicleID, chargerID int) {
	e.Lock()
	defer e.Unlock()

	for i := range e.chargers {
		if e.chargers[i].ID == chargerID && e.chargers[i].Occupant == vehicleID {
			e.chargers[i].Occupant = -1
			return
		}
	}
}

//Méthode de l'interface ManagerEnv demanager.go
func (e *Environment) GetPluggedVehicles() []*agt.Vehicle {
	e.RLock()
	defer e.RUnlock()

	var pluggedVehicles []*agt.Vehicle
	for _, v := range e.agts {
		if v.State == agt.VehiclePlugged {
			pluggedVehicles = append(pluggedVehicles, v)
		}
	}
	return pluggedVehicles
}

func (e *Environment) GetBasePrice() float64 {
	e.RLock()
	defer e.RUnlock()
	return config.ComputeBasePrice(e.tick)
}

//Méthode pour simulation.go

func (e *Environment) SetTick (t int) {
	e.Lock()
	defer e.Unlock()
	e.tick = t
}

//Appliquer la recharge des batteries sur un tick
func (e *Environment) ApplyCharge(powerPerVehicle map[int]float64) float64 {
	return 0.0 // --> À faire part Agathe avec tes résultats de l'état de l'art due lres équations de recharge des véhicules
}


func (e *Environment) ArchiveTick (tick int, price, totalPowerKW float64, nPlugged int) {
	e.Lock()
	defer e.Unlock()

	tickToBeArchived := ArchivedTick{
		Tick : tick,
		Price : price,
		TotalPowerKW : totalPowerKW,
		PluggedVehicles : nPlugged,
	}

	e.history = append(e.history, tickToBeArchived)
}