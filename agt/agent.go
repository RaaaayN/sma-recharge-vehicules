// ============================================================================
// FICHIER : agt/agent.go
// RÔLE : Définit les interfaces et le protocole de communication du package agt.
// IMPORTS : Uniquement "context" et "sync" (JAMAIS "sma/env" -> évite le cycle d'import).
// ============================================================================
//
// CE QU'IL FAUT CODER ICI :
// 1. Interface Agent :
//    - Start(ctx context.Context) : lance la goroutine autonome de l'agent.
//
// 2. Interface ParkingEnv (le "filtre" de perception/action du véhicule sur E) :
//    - CurrentTick() int                               : lire l'heure actuelle
//    - TryPlug(vehicleID int) (chargerID int, ok bool) : tenter de prendre une borne libre
//    - Unplug(vehicleID int, chargerID int)            : libérer sa borne
//    (Note : *env.Environment implémentera ces 3 méthodes automatiquement en Go)
//
// 3. Protocole de messages (MessageType & struct Message) :
//    - NewTick      : SimulationMA -> Vehicle (nouveau pas de temps, porte Wg *sync.WaitGroup)
//    - ProposePrice : ParkingManager -> Vehicle (prix candidat, porte Reply chan<- Message)
//    - PowerRequest : Vehicle -> ParkingManager (puissance demandée en kW)
// ============================================================================

package agt

import (
	"context"
	"sync"
)

//Interfaces
type Agent interface {
	Start(ctx context.Context)
}

type ParkingEnv interface {
	CurrentTick() int
	TryPlug(vehicleID int) (chargerID int, ok bool)
	Unplug(vehicleID int, chargerID int)
}

// Ici on définit le type de messages qui vont être échangés entre le manager et les vehicles.

type MessageType int

const (
	ProposePrice MessageType = iota //ParkingManager --> Vehicle
	PowerRequest                    // Vehicle --> ParkingManager
	NewTick							// SimulationMA --> Vehicle
)

type Message struct {
	Type  MessageType
	From  int //ID de l'émetteur
	Value float64
	Reply chan<- Message //En ecriture seulement car une voiture ne doit pas pouvoir lire les reponses des autres voitures
	Wg *sync.WaitGroup // 
}
