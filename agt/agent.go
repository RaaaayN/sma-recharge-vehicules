// ============================================================================
// FICHIER : agt/agent.go
// RÔLE : Définit le contrat commun des agents autonomes (Agent) et le protocole
//        de communication asynchrone par messages du package agt.
// IMPORTS : Uniquement "context" et "sync" (JAMAIS "sma/env" -> évite tout cycle
//           d'import ; chaque agent définit sa propre interface d'accès à E).
// ============================================================================
//
// CE QUI EST CODÉ ICI :
// 1. Interface Agent :
//    - Start(ctx context.Context) : lance la goroutine autonome de l'agent.
//
// 2. Enum MessageType (les signaux échangés sur les channels) :
//    - ProposePrice : ParkingManager -> Vehicle (prix candidat en €/kWh HT)
//    - PowerRequest : Vehicle -> ParkingManager (puissance demandée en kW)
//    - NewTick      : SimulationMA -> Vehicle (nouveau pas de temps)
//    - StartMarket  : SimulationMA -> ParkingManager (top départ des enchères)
//
// 3. Struct Message :
//    - Type, From, Value (prix ou puissance en kW)
//    - Reply chan<- Message : canal retour en écriture seule (confidentialité)
//    - Wg *sync.WaitGroup   : barrière de synchronisation avec SimulationMA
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

// Ici on définit le type de messages qui vont être échangés entre le manager et les vehicles.

type MessageType int

const (
	ProposePrice MessageType = iota //ParkingManager --> Vehicle
	PowerRequest                    // Vehicle --> ParkingManager
	NewTick							// SimulationMA --> Vehicle
	StartMarket						// SimulationMA --> ParkingManager
)

type Message struct {
	Type  MessageType
	From  int //ID de l'émetteur
	Value float64
	Reply chan<- Message //En ecriture seulement car une voiture ne doit pas pouvoir lire les reponses des autres voitures
	Wg *sync.WaitGroup // 
}
