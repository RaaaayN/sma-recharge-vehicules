// ============================================================================
// FICHIER : agt/vehicle.go
// RÔLE : Agent autonome représentant un Véhicule Électrique et son conducteur.
//        Tourne dans sa propre goroutine (Start) selon le cycle :
//        Percept -> Deliberate -> Act.
// IMPORTS : "context", "math", "sma/config", "sma/strategies", "sma/battery".
// ============================================================================
//
// CE QUI EST CODÉ ICI :
// 1. Interface VehicleEnv (accès restreint à l'environnement E, zéro triche) :
//    - CurrentTick() int                               : lire l'heure actuelle
//    - TryPlug(vehicleID int) (chargerID int, ok bool) : tenter de prendre une borne libre
//    - Unplug(vehicleID int, chargerID int)            : libérer sa borne
//
// 2. États et actions internes :
//    - VehicleState  : VehicleUnplugged / VehiclePlugged
//    - vehicleAction : actionNull, actionPlug, actionUnplug, actionRequestPower
//
// 3. Struct Vehicle & constructeur NewVehicle(...) :
//    - Batterie (BatteryCapacity, MaxPowerAcceptedKW, CurrentSoC, TargetSoC)
//    - Créneau de stationnement (ArrivalTick, DepartTick)
//    - Profil comportemental privé (alpha, beta, gamma)
//    - État spatial (State, AssignedChargerID), interface env et canal Cin
//
// 4. Boucle autonome Start(ctx) & cycle Percept -> Deliberate -> Act :
//    - Réception de NewTick      : lit le tick dans env, décide de se brancher
//      (TryPlug) ou de se débrancher (Unplug) si départ/batterie pleine, puis Wg.Done().
//    - Réception de ProposePrice : calcule la puissance souhaitée au prix proposé
//      et renvoie PowerRequest sur msg.Reply.
//    - Réception de ProposePrice : (mode marché) calcule la puissance souhaitée au prix
//      proposé selon sa WTP et renvoie PowerRequest sur msg.Reply.
//    - Réception de AskNeed      : (mode prix fixe) déclare son besoin via DeclareNeed()
//      sans regarder sa WTP, et renvoie PowerRequest sur msg.Reply.
//
// 5. Modèle économique et modulation de puissance (norme IEC 61851) :
//    - computeMu(currentTick)      : indice d'urgence temporelle
//    - ComputeWTPMax(currentTick)  : prix plafond au-delà duquel il coupe (0 kW)
//    - ComputeWTPFull(currentTick) : prix plancher en dessous duquel il charge à fond
//    - ComputeRequestedPower(...)  : courbe linéaire dégressive entre WTPFull et
//      WTPMax, avec coupure sous le plancher MinChargerPowerKW (1,4 kW).
//    - DeclareNeed()               : fiche envoyée au manager en mode prix fixe (EVState)
// ============================================================================

package agt

import (
	"context"
	"math"
	"sma/battery"
	"sma/config"
	"sma/strategies"
)

type VehicleEnv interface {
	CurrentTick() int
	TryPlug(vehicleID int) (chargerID int, ok bool)
	Unplug(vehicleID int, chargerID int)
}

//Définition de l'etat du vehicule (branché/débranché)

type VehicleState int

const (
	VehicleUnplugged VehicleState = iota //pas pluggé à une borne
	VehiclePlugged                       // pluggé à une borne
)

type vehicleAction int

const (
	actionNull vehicleAction = iota
	actionPlug
	actionUnplug
	actionRequestPower
)

type Vehicle struct {
	ID int

	//Batterie
	BatteryCapacity    float64
	MaxPowerAcceptedKW float64
	CurrentSoC         float64 //% compris entre 0 et 1
	TargetSoC          float64 //%

	// Rayan : pour brancher aux métriques
	ArrivalSoC      float64 // SoC à l'arrivée (CurrentSoC change pendant la charge)
	ReceivedKWh     float64 // énergie reçue depuis l'arrivée
	PaidEur         float64 // montant payé
	FirstChargeTick int     // -1 tant que le véhicule n'a jamais chargé

	GaveUp bool // a renoncé à attendre une borne

	// Rayan :profil de l'usager (rempli par simu.GenerateFleet)
	Profile               string
	MinKWh                float64 // E_min : énergie pour le prochain trajet + réserve
	BudgetEurKWh          float64 // prix moyen jugé acceptable
	WWait, WCost, WDepart float64 // poids des pénalités de satisfaction

	//arrivee et depart
	ArrivalTick        int
	DepartTick         int // départ réel, le véhicule se débranche à ce tick
	DeclaredDepartTick int // départ annoncé au manager (égal à DepartTick si l'usager est honnête)

	//Caractere du proprietaire du vehicule
	alpha  float64 //coef de peut de la panne
	beta   float64 //coef de pression du temps
	gamma  float64 //% du prix WTPmax a partir duquel il considère que c'est un prix bon marché
	WTPLie float64 // facteur appliqué au prix max quand il répond au manager : 1 = honnête, 1,5 = fait croire qu'il accepte 50 % de plus

	//Etat spatial sur parking
	State             VehicleState
	AssignedChargerID int
	env               VehicleEnv //Pour percept --> et act sur l'environnement. On donne le minimum d'information que doit avoir l'agent vehicule

	//chanel pour recevoir
	Cin chan Message

	// mémoire pour lier les différentes étapes percept->delib->act
	lastMessage    Message
	perceivedTick  int
	nextAction     vehicleAction
	requestedPower float64
	answer         strategies.EVState
}

// Créer un nouveau vehicule et renvoyer son adresse memoire
func NewVehicle(id int, batCapKWh, maxPowerAccKW, curSoC, targetSoC float64, arrTick, depTick int, alpha, beta, gamma float64, env VehicleEnv) *Vehicle {
	return &Vehicle{

		ID:                 id,
		BatteryCapacity:    batCapKWh,
		MaxPowerAcceptedKW: maxPowerAccKW,
		CurrentSoC:         curSoC,
		TargetSoC:          targetSoC,
		ArrivalTick:        arrTick,
		DepartTick:         depTick,
		DeclaredDepartTick: depTick, // par défaut c'est le vrai départ
		alpha:              alpha,
		beta:               beta,
		gamma:              gamma,
		WTPLie:             1, // par défaut, l'usager répond selon son vrai prix max
		State:              VehicleUnplugged,
		AssignedChargerID:  -1,
		env:                env,
		Cin:                make(chan Message),
		ArrivalSoC:         curSoC,
		FirstChargeTick:    -1,    //ne jamais chargé au départ
		GaveUp:             false, // a renoncé à attendre une borne
	}
}

// lance routine autonome de l'agent vehcile
func (v *Vehicle) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return // fin de la simu
			case msg := <-v.Cin:
				v.Percept(msg)
				v.Deliberate()
				v.Act()
			}
		}
	}()
}

//Percept -> Deliberate -> Act

// Percept
func (v *Vehicle) Percept(msg Message) {
	v.lastMessage = msg
	if msg.Type == NewTick && v.env != nil {
		v.perceivedTick = v.env.CurrentTick()
	}
}

// Deliberate
func (v *Vehicle) Deliberate() {
	switch v.lastMessage.Type {
	case NewTick:
		neededKWh := v.BatteryCapacity * (v.TargetSoC - v.CurrentSoC)

		// jamais branché et patience dépassée : il renonce à la charge
		if v.State == VehicleUnplugged && v.FirstChargeTick < 0 && v.perceivedTick < v.DepartTick && v.perceivedTick-v.ArrivalTick > v.patience() {
			v.GaveUp = true
		}

		if v.State == VehiclePlugged && (v.perceivedTick >= v.DepartTick || neededKWh <= 0.01) {
			v.nextAction = actionUnplug
		} else if v.State == VehicleUnplugged && v.perceivedTick >= v.ArrivalTick && v.perceivedTick < v.DepartTick && neededKWh > 0.01 && !v.GaveUp {
			v.nextAction = actionPlug
		} else {
			v.nextAction = actionNull
		}

	case ProposePrice:
		v.requestedPower = v.ComputeRequestedPower(v.perceivedTick, v.lastMessage.Value)
		// la voiture envoie sa fiche complète parce qu'on va en avoir besoin pour la stratégie hybride
		v.answer = v.DeclareNeed()
		v.answer.MaxPowerKW = v.requestedPower // puissance demandée mise à jour dans la fiche
		v.nextAction = actionRequestPower

	case AskNeed:
		v.answer = v.DeclareNeed() // à prix fixe : la voiture déclare son besoin en puissance (sans regarder sa WTP)
		v.nextAction = actionRequestPower
	}
}

// Act
func (v *Vehicle) Act() {
	switch v.nextAction {

	case actionPlug:

		if v.env != nil {
			chargerID, plugged := v.env.TryPlug(v.ID)

			//On n'est pas sur que le vehicule ait pu se brancher. On le vérifie et si c'est good on met à jour l'état du vehicule
			if plugged {
				v.State = VehiclePlugged
				v.AssignedChargerID = chargerID
			}
		}

		if v.lastMessage.Wg != nil {
			v.lastMessage.Wg.Done()
		}

	case actionUnplug:
		if v.env != nil {
			v.env.Unplug(v.ID, v.AssignedChargerID)
		}

		v.State = VehicleUnplugged
		v.AssignedChargerID = -1
		if v.lastMessage.Wg != nil {
			v.lastMessage.Wg.Done()
		}

	case actionNull:
		if v.lastMessage.Wg != nil {
			v.lastMessage.Wg.Done()
		}

	case actionRequestPower:
		if v.lastMessage.Reply != nil {
			v.lastMessage.Reply <- Message{
				From:  v.ID,
				Type:  PowerRequest,
				Value: v.requestedPower,
				EV:    v.answer,
			}
		}
	}
}


// patience : nombre de ticks que l'usager accepte d'attendre une borne.
// Marge = séjour - temps pour recevoir E_min ; plus il est pressé (beta), moins il en tolère.
// formule supposée, non calée sur des données réelles
func (v *Vehicle) patience() int {
	urgency := math.Min(1, v.beta/1.8) // 1,8 = beta maximal des profils
	kwhPerTick := math.Min(v.MaxPowerAcceptedKW, config.MaxChargerPowerKW) * config.TickMinutes / 60.0
	margin := float64(v.DepartTick-v.ArrivalTick) - math.Ceil(v.MinKWh/kwhPerTick)
	return max(1, int(math.Round((1-urgency)*margin)))
}

func (v *Vehicle) computeMu(currentTick int) float64 {
	//Temps nécessaire pour finir la charge / temps qu'il reste de disponible

	neededKWh := v.BatteryCapacity * (v.TargetSoC - v.CurrentSoC)

	remainingTime := float64(v.DepartTick-currentTick) * (config.TickMinutes / 60.0) //en heure car kwh dans la formule de mu
	if remainingTime <= 0 {                                                          //Eviter la division par 0
		return 0.0
	}

	return (neededKWh / v.MaxPowerAcceptedKW) / remainingTime
}

// WTPmax
func (v *Vehicle) ComputeWTPMax(currentTick int) float64 {
	neededKWh := v.BatteryCapacity * (v.TargetSoC - v.CurrentSoC)
	if neededKWh <= 0.01 || currentTick >= v.DepartTick {
		return 0.0
	}

	mu := v.computeMu(currentTick)

	return config.HomeRefPrice * (1 + v.alpha*math.Pow(1-v.CurrentSoC, 2) + v.beta*mu)
}

// WTPmax que l'usager fait croire au manager par ses réponses (égale à la vraie s'il est honnête)
func (v *Vehicle) DeclaredWTPMax(currentTick int) float64 {
	return v.WTPLie * v.ComputeWTPMax(currentTick)
}

// WTPfull
func (v *Vehicle) ComputeWTPFull(currentTick int) float64 {
	wtpMax := v.DeclaredWTPMax(currentTick)

	return math.Max(config.HomeRefPrice, v.gamma*wtpMax)
}

// Puissance demandé par le vehicule par rapport au prix affiché par le parking
func (v *Vehicle) ComputeRequestedPower(currentTick int, displayedPrice float64) float64 {
	wtpMax := v.DeclaredWTPMax(currentTick)
	wtpFull := v.ComputeWTPFull(currentTick)

	if wtpMax <= 0.0 || displayedPrice >= wtpMax {
		return 0.0
	}

	if displayedPrice <= wtpFull {
		return math.Min(v.MaxPowerAcceptedKW, config.MaxChargerPowerKW)
	}

	requestedPower := math.Min(v.MaxPowerAcceptedKW, config.MaxChargerPowerKW*(wtpMax-displayedPrice)/(wtpMax-wtpFull))

	if requestedPower < config.MinChargerPowerKW {
		return 0.0
	}

	return requestedPower
}

// renvoie le profil d'un véhicule à l'instant t (tick)
// fait office de réponse à la question AskNeed, équivaut aux infos que l'utilisateur devrai saisir sur une borne dans la vraie vie
func (v *Vehicle) DeclareNeed() strategies.EVState {
	dtHours := float64(config.TickMinutes) / 60.0
	need := math.Max(0, (v.TargetSoC-v.CurrentSoC)*v.BatteryCapacity)                     // objectif de charge
	chargerKW := math.Min(v.MaxPowerAcceptedKW, config.MaxChargerPowerKW)                 // puissance maximale que la borne peut délivrer
	useful := math.Min(battery.MaxAcceptedPowerKW(v.CurrentSoC, chargerKW), need/dtHours) // puissance nécessaire pour finir la charge dans le temps restant

	return strategies.EVState{
		ID:            v.ID,
		ArrivalTick:   v.ArrivalTick,
		DepartureTick: v.DeclaredDepartTick, // le manager ne connaît que le départ annoncé
		EnergyNeedKWh: need,
		MaxPowerKW:    useful,
		SoC:           v.CurrentSoC,
	}
}
