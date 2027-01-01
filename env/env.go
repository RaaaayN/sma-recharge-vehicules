// ============================================================================
// FICHIER : env/env.go
// RÔLE : Représente l'Environnement (E) du modèle de Ferber.
//        Centralise l'horloge, les bornes passives (O, définies dans site.go),
//        la flotte de véhicules et l'historique des métriques de manière
//        thread-safe (embarque sync.RWMutex comme AgentPI dans le cours).
// IMPORTS : "sync", "math", "sma/agt", "sma/config", "sma/battery".
// ============================================================================
//
// CE QUI EST CODÉ ICI :
// 1. Struct ArchivedTick : structure de sauvegarde d'un pas de temps pour l'export CSV
//    (Tick, Price, TotalPowerKW, PluggedVehicles).
// 2. Struct Environment : embarque sync.RWMutex et stocke tick, chargers []Charger
//    (objets passifs de site.go), ags []*agt.Vehicle et history []ArchivedTick.
// 3. GetBasePrice() float64 : calcule le tarif plancher à l'heure courante
//    (protégé par RLock/RUnlock, implémente une partie de agt.ManagerEnv).
// 4. ApplyCharge(powerPerVehicle map[int]float64) : applique la recharge des batteries sur un tick
//    (protégé par Lock/Unlock, retourne la puissance totale délivrée).
// 5. NewEnvironment(chargers []Charger) *Environment : constructeur d'environnement
//     avec les bornes de recharge.
// 6. History() []ArchivedTick : retourne une copie de l'historique des ticks
//     archivés (protégé par RLock/RUnlock).
// ============================================================================

package env

import (
	"sma/agt"
	"sma/battery"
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
	agts     []*agt.Vehicle // A : tous les véhicules de la simulation
	history  []ArchivedTick // Historique des 144 ticks pour l'analyse
}

//Il va falloir définir le tick RLock() / RUnlock() pour laisser les goroutines lire l’heure en même temps

//Il va falloir définir l'object statique borne de la simulation
// --> sync.RWMutex pour faire en sorte que seul un vehicule en même temps puisse essayer de se plug et unplug en même temps

// Méthode de l'interface VehicleEnv de vehicle.go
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

// Méthode de l'interface ManagerEnv demanager.go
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

func (e *Environment) SetTick(t int) {
	e.Lock()
	defer e.Unlock()
	e.tick = t
}

// Appliquer la recharge des batteries sur un tick
func (e *Environment) ApplyCharge(powerPerVehicle map[int]float64, price float64) float64 {
	e.Lock()                                 // verrou pour protéger l'accès aux véhicules et à leurs batteries
	defer e.Unlock()                         // déverrouillage à la fin de la fonction
	dt := float64(config.TickMinutes) / 60.0 // durée d'un tick en heures
	total := 0.0
	for _, v := range e.agts { // pour chaque véhicule
		alloc, ok := powerPerVehicle[v.ID]
		if !ok || v.State != agt.VehiclePlugged { // si le véhicule n'est pas branché ou n'a pas reçu d'allocation, on passe au suivant
			continue
		}
		need := (v.TargetSoC - v.CurrentSoC) * v.BatteryCapacity // besoin en kWh pour atteindre le SoC cible
		// puissance réellement reçue : min(allocation, borne, voiture, courbe batterie, besoin)
		p := battery.ReceivedPowerKW(alloc, config.MaxChargerPowerKW, v.MaxPowerAcceptedKW, v.CurrentSoC, need, dt)
		v.CurrentSoC = battery.UpdateSoC(v.CurrentSoC, p, dt, v.BatteryCapacity) // mise à jour du SoC
		if p > 0 {
			v.ReceivedKWh += p * dt
			v.PaidEur += p * dt * price
			if v.FirstChargeTick < 0 {
				v.FirstChargeTick = e.tick
			}
		}
		total += p
	}
	return total
}

func (e *Environment) ArchiveTick(tick int, price, totalPowerKW float64, nPlugged int) {
	e.Lock()
	defer e.Unlock()

	tickToBeArchived := ArchivedTick{
		Tick:            tick,
		Price:           price,
		TotalPowerKW:    totalPowerKW,
		PluggedVehicles: nPlugged,
	}

	e.history = append(e.history, tickToBeArchived)
}

// fonctions utilitaires pour la création de l'environnement

// création de l'environnement avec les bornes de recharge
func NewEnvironment(chargers []Charger) *Environment {
	return &Environment{chargers: chargers}
}

// on ajoute les véhicules à l'environnement (on peut pas tout créer d'un coup car les véhicules ont besoin de l'environnement pour se brancher)
func (e *Environment) SetVehicles(vehicles []*agt.Vehicle) {
	e.Lock() // verrou pour protéger l'accès à la liste des véhicules (pas de lecture possible pendant l'ajout d'un véhicule)
	defer e.Unlock()
	e.agts = vehicles
}

// méthode qui permet de récupérer l'historique des ticks archivés pour l'affichage
func (e *Environment) History() []ArchivedTick {
	e.RLock() // pas de nouveau ticks qui arrivent pendant la lecture de l'historique
	defer e.RUnlock()
	return append([]ArchivedTick(nil), e.history...) // retourne une copie de l'historique pour éviter que le vrai soit modifié
	// les ... permettent de décomposer le slice en éléments individuels pour les copier dans un nouveau slice
}



// RAYAN
// c'est en gros l'état du site à la fin du tick courant, ça va me servir pour le GUI.
func (e *Environment) Snapshot(power map[int]float64, price float64) TickSnapshot {
	e.RLock()
	defer e.RUnlock()

	s := TickSnapshot{T: e.tick, PSite: config.MaxSitePowerKW, Price: price}
	for _, v := range e.agts {
		vs := VehicleSnapshot{
			ID:           v.ID,
			Soc:          v.CurrentSoC,
			TargetSoc:    v.TargetSoC,
			ChargerID:    v.AssignedChargerID,
			EnergyNeeded: max(0, (v.TargetSoC-v.CurrentSoC)*v.BatteryCapacity),
			ReceivedKWh:  v.ReceivedKWh,
			PaidEur:      v.PaidEur,
		}
		switch {
		case e.tick < v.ArrivalTick:
			vs.State = "absent"
		case v.GaveUp:
			vs.State = "a abandonné" // il a renoncé à attendre une borne
		case e.tick >= v.DepartTick:
			vs.State = "parti"
		case v.State != agt.VehiclePlugged && vs.EnergyNeeded <= 0.01:
			vs.State = "chargé" // il a rendu sa borne une fois plein : il n'attend plus rien
		case v.State != agt.VehiclePlugged:
			vs.State = "en attente"
		default:
			vs.AllocatedKW = power[v.ID]
			switch {
			case vs.EnergyNeeded <= 0.01:
				vs.State = "chargé"
			case vs.AllocatedKW > 0:
				vs.State = "en charge"
			default:
				vs.State = "branché"
			}
		}
		s.TotalAllocated += vs.AllocatedKW
		s.Vehicles = append(s.Vehicles, vs)
	}
	return s
}