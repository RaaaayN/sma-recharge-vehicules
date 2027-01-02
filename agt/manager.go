// ============================================================================
// FICHIER : agt/manager.go
// RÔLE : Agent autonome coordinateur du marché électrique du parking (Market Maker).
//        Fixe le prix dynamique d'équilibre par tâtonnement walrasien pour
//        maintenir la puissance totale sous MaxSitePowerKW (60 kW) sans accéder
//        aux données privées des véhicules.
// IMPORTS : "context", "sma/config", "sync", "sma/strategies".
// ============================================================================
//
// CE QUI EST CODÉ ICI :
// 1. Interface ManagerEnv (vision partielle de l'environnement E) :
//    - GetPluggedVehicles() []*Vehicle : liste des véhicules actuellement branchés
//    - GetBasePrice() float64          : tarif plancher du parking à l'heure actuelle
//    - CurrentTick() int               : tick courant (utile aux stratégies)
//
// 2. Machine à états interne (parkingManagerAction) :
//    - actionManagerWait  : attend les réponses manquantes des véhicules
//    - actionProposePrice : envoie la question de la politique aux véhicules branchés
//    - actionFinishMarket : publie le résultat et libère SimulationMA
//
// 3. Struct ParkingManager & constructeur NewParkingManager(...) :
//    - Paramètres du site (MaxSitePowerKW, PriceStep, MaxPriceMarket)
//    - Boîte aux lettres bufferisée Cin, résultats publics (FinalPrice, PowerPerVehicle)
//      et mémoire interne du tour d'enchères en cours.
//
// 4. Boucle autonome Start(ctx) & cycle Percept -> Deliberate -> Act :
//    - Réception de StartMarket  : observe les véhicules branchés, le tick et le prix
//      de base, puis demande le premier prix à la politique (FirstPrice).
//    - Réception de PowerRequest : collecte la réponse de chaque voiture branchée.
//      Dès que toutes ont répondu, appelle Policy.Decide :
//        * done = true  -> publie FinalPrice / PowerPerVehicle et appelle marketWg.Done()
//        * done = false -> nouveau tour au prix proposé par la politique
// ============================================================================

package agt

import (
	"context"
	"sma/config"
	"sma/strategies"
	"sync"
)

type ManagerEnv interface {
	GetPluggedVehicles() []*Vehicle
	GetBasePrice() float64
	CurrentTick() int // pour que le manager puisse calculer le prix de base du parking à l'instant t
}

type parkingManagerAction int

const (
	actionManagerWait  parkingManagerAction = iota // Attendre les réponses restantes des véhicules
	actionProposePrice                             // Envoyer un prix candidat aux véhicules branchés
	actionFinishMarket                             // Équilibre atteint : publier le résultat et signaler la fin
)

type ParkingManager struct {
	ID             int
	MaxSitePowerKW float64
	Policy         ChargingPolicy // j'ai retiré MaxPriceMarket et PriceStep pcq ils sont utilisés directement dans MarketPolicy
	Memory         *Memory        // ce que le manager a retenu des jours précédents (nil : il croit toutes les heures annoncées)

	env ManagerEnv
	Cin chan Message

	FinalPrice      float64
	PowerPerVehicle map[int]float64

	//mémoire pour lier les differentes etapes percept->delib->act
	lastMessage     Message
	marketWg        *sync.WaitGroup
	pluggedVehicles []*Vehicle
	tick            int
	currentPrice    float64
	answers         []strategies.EVState
	finalAlloc      map[int]float64
	responsesCount  int
	nextAction      parkingManagerAction
}

func NewParkingManager(id int, env ManagerEnv, nCharger int, policy ChargingPolicy) *ParkingManager {
	return &ParkingManager{
		ID:             id,
		MaxSitePowerKW: config.MaxSitePowerKW,
		Policy:         policy, // on a passé la politique en paramètre pour que le manager puisse l'utiliser
		env:            env,
		Cin:            make(chan Message, nCharger+10), //buffer pour que toutes le voitures puissent répondre en même temps sans bloquer le manager
	}
}

// lance routine autonome de l'agent vehcile
func (pm *ParkingManager) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return // fin de la simu
			case msg := <-pm.Cin:
				pm.Percept(msg)
				pm.Deliberate()
				pm.Act()
			}
		}
	}()
}

//Percept -> Deliberate -> Act

// Percept
func (pm *ParkingManager) Percept(msg Message) {
	pm.lastMessage = msg

	switch msg.Type {
	case StartMarket:
		pm.marketWg = msg.Wg // On récupère le WaitGroup pour signaler à SimulationMA lorsque le marché sera terminé

		pm.answers = nil
		pm.finalAlloc = make(map[int]float64)
		pm.responsesCount = 0
		if pm.env != nil {
			pm.pluggedVehicles = pm.env.GetPluggedVehicles()
			pm.tick = pm.env.CurrentTick()
			pm.currentPrice = pm.Policy.FirstPrice(pm.env.GetBasePrice())
		} else {
			pm.pluggedVehicles = nil
			pm.currentPrice = 0.0
		}

	case PowerRequest:
		ev := msg.EV
		ev.ID = msg.From // on s'assure que l'ID du véhicule est bien celui de l'expéditeur du message
		if pm.Memory != nil {
			ev.DepartureTick = pm.Memory.Believe(ev) // le manager ne croit pas forcément l'heure annoncée
		}
		pm.answers = append(pm.answers, ev)
		pm.responsesCount++
	}

}

// Deliberate
func (pm *ParkingManager) Deliberate() {
	switch pm.lastMessage.Type {
	case StartMarket:
		if len(pm.pluggedVehicles) == 0 {
			pm.nextAction = actionFinishMarket
		} else {
			pm.nextAction = actionProposePrice
		}

	case PowerRequest:

		//On attend que tous aient répondu à l'appel (du général de Gaulle)
		if pm.responsesCount < len(pm.pluggedVehicles) {
			pm.nextAction = actionManagerWait
			return
		}

		// une fois que le manager a reçu toutes les réponses, il appelle la fontion Decide de la politique pour déterminer le prix suivant et l'allocation finale
		done, nextPrice, alloc := pm.Policy.Decide(pm.tick, pm.currentPrice, pm.MaxSitePowerKW, pm.answers)
		if done {
			pm.finalAlloc = alloc
			pm.nextAction = actionFinishMarket // prix d'équilibre trouvé -> fin du marché
		} else {
			pm.currentPrice = nextPrice // prix d'équilibre pas encore trouvé -> on relance un tour d'enchères
			pm.answers = nil            // on vide les réponses pour le prochain tour
			pm.responsesCount = 0
			pm.nextAction = actionProposePrice
		}
	}
}

// Act
func (pm *ParkingManager) Act() {
	switch pm.nextAction {
	case actionManagerWait:
	// on attend de les réponses restantes sur pm.Cin dans la fonction Start()

	case actionProposePrice:
		for _, v := range pm.pluggedVehicles {
			v.Cin <- Message{
				Type:  pm.Policy.Question(), // le manager pose la question aux véhicules branchés
				From:  pm.ID,
				Value: pm.currentPrice,
				Reply: pm.Cin, // les véhicules répondent directement dans la boîte du manager
			}
		}

	case actionFinishMarket:
		pm.FinalPrice = pm.currentPrice
		pm.PowerPerVehicle = pm.finalAlloc
		if pm.marketWg != nil {
			pm.marketWg.Done()
		}
	}
}
