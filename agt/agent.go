// ============================================================================
// FICHIER : agt/agent.go
// RÔLE : Définit le contrat commun des agents autonomes (Agent) et le protocole
//        de communication asynchrone par messages du package agt.
// IMPORTS : Uniquement "context" et "sync" (JAMAIS "sma/env" -> évite tout cycle
//           d'import ; chaque agent définit sa propre interface d'accès à E), "sma/strategies"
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
//    - AskNeed      : ParkingManager -> Vehicle (demande de puissance pour atteindre l'objectif de charge)
//
// 3. Struct Message :
//    - Type, From, Value (prix ou puissance en kW)
//    - Reply chan<- Message : canal retour en écriture seule (confidentialité)
//    - Wg *sync.WaitGroup   : barrière de synchronisation avec SimulationMA
// ============================================================================

package agt

import (
	"context"
	"sma/strategies"
	"sync"
)

// Interfaces
type Agent interface {
	Start(ctx context.Context)
}

// Ici on définit le type de messages qui vont être échangés entre le manager et les vehicles.

type MessageType int

const (
	ProposePrice MessageType = iota //ParkingManager --> Vehicle
	PowerRequest                    // Vehicle --> ParkingManager
	NewTick                         // SimulationMA --> Vehicle
	StartMarket                     // SimulationMA --> ParkingManager
	AskNeed                         // ParkingManager --> Vehicle (utile dans le cas de la strat de prix fixe : il faut que le manager sache combien de puissance chaque véhicule veut pour pouvoir la répartir)
)

type Message struct {
	Type  MessageType
	From  int //ID de l'émetteur
	Value float64
	EV    strategies.EVState // réponse d'une voiture : elle déclare combien de puissance elle veut pour atteindre son objectif
	// TO DO : voir si il ne vaut pas mieux mettre ça direct das le dataset et laisser l'accès au manager à ces infos
	Reply chan<- Message  //En ecriture seulement car une voiture ne doit pas pouvoir lire les reponses des autres voitures
	Wg    *sync.WaitGroup // assure synchronisation avec la simulationMA : le manager ne peut pas passer au tick suivant tant que toutes les voitures n'ont pas répondu
}
