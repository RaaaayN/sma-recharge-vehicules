package agt

import (
	"context"
	"math"
	"sma/config"
)

//Définition de l'etat du vehicule (branché/débranché)

type VehicleState int

const (
	VehicleUnplugged VehicleState = iota //pas pluggé à une borne
	VehiclePlugged                       // pluggé à une borne
)

type Vehicle struct {
	ID int

	//Batterie
	BatteryCapacity    float64
	MaxPowerAcceptedKW float64
	CurrentSoC         float64 //% compris entre 0 et 1
	TargetSoC          float64 //%

	//arrivee et depart
	ArrivalTick int
	DepartTick  int

	//Caractere du proprietaire du vehicule
	alpha float64 //coef de peut de la panne
	beta  float64 //coef de pression du temps
	gamma float64 //% du prix WTPmax a partir duquel il considère que c'est un prix bon marché

	//Etat spatial sur parking
	State             VehicleState
	AssignedChargerID int

	//chanel pour recevoir
	Cin chan Message

	//memoire pour lier les differentes etapes percept->delib->act
	lastMessage    Message
	requestedPower float64
}

// lance routine autonome de l'agent vehcile
func (v *Vehicle) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return // fin de la simu
			case msg := <-v.Cin:
				if msg.Type == ProposePrice {
					v.Percept(msg)
					v.Deliberate()
					v.Act()
				}
			}
		}
	}()
}

// Créer un nouveau vehicule et renvoyer son adresse memoire
func NewVehicle(id int, batCapKWh, maxPowerAccKW, curSoC, targetSoC float64, arrTick, depTick int, alpha, beta, gamma float64) *Vehicle {
	return &Vehicle{

		ID:                 id,
		BatteryCapacity:    batCapKWh,
		MaxPowerAcceptedKW: maxPowAccKW,
		CurrentSoC:         curSoc,
		TargetSoC:          targetSoc,
		ArrivalTick:        arrTick,
		DepartTick:         depTick,
		alpha:              alpha,
		beta:               beta,
		gamma:              gamma,
		State:              VehicleUnplugged,
		AssignedChargerID:  -1,
		Cin:                make(chan Message),
	}
}

//Percept -> Deliberate -> Act

// Percept
func (v *Vehicle) Percept(msg Message) {
	v.lastMessage = msg
}

// Deliberate
func (v *Vehicle) Deliberate() {
	v.requestedPower = v.ComputeRequestedPower(v.lastMessage.Tick, v.lastMessage.Value)
}

// Act
func (v *Vehicle) Act() {
	if v.lastMessage.Reply != nil {
		v.lastMessage.Reply <- Message{
			From:  v.ID,
			Type:  PowerRequest,
			Tick:  v.lastMessage.Tick,
			Value: v.requestedPower,
		}
	}
}

func (v *Vehicle) computeMu(currentTick int) float64 {
	//Temps nécessaire pour finir la charge / temps qu'il reste de disponible

	neededKWh := v.BatteryCapacity * (v.TargetSoC - v.CurrentSoC)

	remainingTime := float64(v.DepartTick-currentTick) * (config.TickMinutes / 60) //en heure car kwh dans la formule de mu
	if remainingTime <= 0 {                                                        //Eviter la division par 0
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

// WTPfull
func (v *Vehicle) ComputeWTPFull(currentTick int) float64 {
	wtpMax := v.ComputeWTPMax(currentTick)

	return math.Max(config.HomeRefPrice, v.gamma*wtpMax)
}

// Puissance demandé par le vehicule par rapport au prix affiché par le parking
func (v *Vehicle) ComputeRequestedPower(currentTick int, displayedPrice float64) float64 {
	wtpMax := v.ComputeWTPMax(currentTick)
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
