
package simu

import (
	"math/rand/v2"
)

type Range struct{ Min, Max float64 }



type Profile struct {
	Name  string
	Share float64 // part du profil dans la flotte (la somme des parts vaut 1)

	ArrivalHour Range // heure d'arrivée
	StayHours   Range // durée de séjour

	ArrivalSoC Range
	TargetSoC  Range

	TripKm     Range // distance du prochain trajet
	ReserveKWh Range // réserve de sécurité (anxiété d'autonomie)

	BudgetEurKWh Range

	WWait, WCost, WDepart Range // poids de satisfaction
	Alpha, Beta, Gamma    Range // paramètres de prix du véhicule
}
