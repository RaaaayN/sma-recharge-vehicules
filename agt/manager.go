// ============================================================================
// FICHIER : agt/manager.go
// RÔLE : Agent autonome coordinateur du marché électrique du parking (Market Maker).
//        Fixe le prix dynamique d'équilibre par tâtonnement walrasien pour
//        maintenir la puissance totale sous MaxSitePowerKW (60 kW) sans accéder
//        aux données privées des véhicules.
// IMPORTS : "context", "math", "sma/config", "sync".
// ============================================================================
//
// CE QUI EST CODÉ ICI :
// 1. Interface ManagerEnv (vision partielle de l'environnement E) :
//    - GetPluggedVehicles() []*Vehicle : liste des véhicules actuellement branchés
//    - GetBasePrice() float64          : tarif plancher du parking à l'heure actuelle
//
// 2. Machine à états interne (parkingManagerAction) :
//    - actionManagerWait  : attend les réponses manquantes des véhicules
//    - actionProposePrice : diffuse un prix candidat aux véhicules branchés
//    - actionFinishMarket : valide l'équilibre final et libère SimulationMA
//
// 3. Struct ParkingManager & constructeur NewParkingManager(...) :
//    - Paramètres du site (MaxSitePowerKW, PriceStep, MaxPriceMarket)
//    - Boîte aux lettres bufferisée Cin, résultats publics (FinalPrice, PowerPerVehicle)
//      et mémoire interne du tour d'enchères en cours.
//
// 4. Boucle autonome Start(ctx) & cycle Percept -> Deliberate -> Act :
//    - Réception de StartMarket  : observe les véhicules branchés et le prix de base
//      via ManagerEnv, puis envoie le premier prix (ProposePrice avec Reply: pm.Cin).
//    - Réception de PowerRequest : collecte les demandes de chaque voiture branchée.
//      Dès que toutes ont répondu, vérifie si la somme <= 60 kW (ou plafond atteint).
//      Si oui -> publie FinalPrice / PowerPerVehicle et appelle marketWg.Done().
//      Sinon (congestion) -> augmente le prix de PriceStep et relance un tour.
// ============================================================================


package agt

import (
	"context"
	"math"
	"sma/config"
	"sync"
)

type ManagerEnv interface {
	GetPluggedVehicles() []*Vehicle
	GetBasePrice() float64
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
	PriceStep      float64
	MaxPriceMarket float64

	env ManagerEnv
	Cin chan Message

	FinalPrice      float64
	PowerPerVehicle map[int]float64

	//memoire pour lier les differentes etapes percept->delib->act
	lastMessage          Message
	marketWg             *sync.WaitGroup
	pluggedVehicles      []*Vehicle
	currentPrice         float64
	powerAskedPerVehicle map[int]float64
	responsesCount       int
	nextAction           parkingManagerAction
}

func NewParkingManager(id int, env ManagerEnv, nCharger int) *ParkingManager {
	return &ParkingManager{
		ID:             id,
		MaxSitePowerKW: config.MaxSitePowerKW,
		PriceStep:      config.PriceStep,
		MaxPriceMarket: config.MaxPriceMarket,
		env:            env,
		Cin:            make(chan Message, nCharger+10), //Buffer pour que toutes le voitures puissent répondre en même temps sans bloquer le manager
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

		pm.powerAskedPerVehicle = make(map[int]float64)
		pm.responsesCount = 0
		if pm.env != nil {
			pm.pluggedVehicles = pm.env.GetPluggedVehicles()
			pm.currentPrice = pm.env.GetBasePrice()
		} else {
			pm.pluggedVehicles = nil
			pm.currentPrice = 0.0
		}

	case PowerRequest:
		pm.powerAskedPerVehicle[msg.From] = msg.Value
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

		totalRequestedKW := 0.0
		for _, kw := range pm.powerAskedPerVehicle {
			totalRequestedKW += kw
		}

		//Est-ce que la puissance est respecté ou bien les vehicules sont trop gourmands
		if totalRequestedKW <= pm.MaxSitePowerKW || pm.currentPrice >= pm.MaxPriceMarket { //Là on a encore un peu à bosser sur la modélisation du prix capé... --> En groupe
			pm.nextAction = actionFinishMarket

		} else {
			//On monte le prix d'un palier et on commence un nouveau tour d'enchères
			pm.currentPrice = math.Min(pm.MaxPriceMarket, pm.currentPrice+pm.PriceStep)
			pm.powerAskedPerVehicle = make(map[int]float64)
			pm.responsesCount = 0
			pm.nextAction = actionProposePrice
		}
	}
}

// Act
func (pm *ParkingManager) Act() {
	switch pm.nextAction {
	case actionManagerWait:
	//On attend de les réponses restantes sur pm.Cin dans la fonction Start()

	case actionProposePrice:
		for _, v := range pm.pluggedVehicles {
			v.Cin <- Message{
				Type:  ProposePrice,
				From:  pm.ID,
				Value: pm.currentPrice,
				Reply: pm.Cin, // Les véhicules répondent directement dans la boîte du manager
			}
		}

	case actionFinishMarket:
		pm.FinalPrice = pm.currentPrice
		pm.PowerPerVehicle = pm.powerAskedPerVehicle
		if pm.marketWg != nil {
			pm.marketWg.Done()
		}
	}
}
