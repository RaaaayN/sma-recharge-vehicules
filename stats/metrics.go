package stats

import (
	"math"
	"sma/config")

type Departure struct {
	ReceivedKWh, MinKWh, TargetKWh float64
	WaitTicks, StayTicks           int
	Paid, Budget                   float64
	DepartShiftTicks               int
	WWait, WCost, WDepart          float64 // poids selon le profil (à posteriori du rechargement)
}

type Summary struct {
	TargetRate   float64
	CriticalRate float64
	MeanScore    float64
	P10Score     float64
	Jain         float64
}



func MinEnergy(distanceKm, kWhPerKm, reserveKWh float64) float64 {
	return distanceKm*kWhPerKm + reserveKWh
}




func borner(x float64) float64 {
	return math.Max(0, math.Min(1, x))
}


func EnergyScore(received, min, target float64) float64 {
	if received < min {
		return 0.5 * borner(received/min)
	}
	if target <= min {
		return 1
	}
	return 0.5 + 0.5*borner((received-min)/(target-min))
}




func WaitPenalty(waitTicks, stayTicks int) float64 {
	if stayTicks <= 0 {
		return 0
	}
	return borner(float64(waitTicks) / float64(stayTicks))
}

// TODO: revoir cette pénalité pour qu'elle soit plus réaliste (ex: pénalité de 1 si dépassement de 1h, mais pas de pénalité si dépassement de 5 min)
func CostPenalty(paid, budget float64) float64 {
	if budget <= 0 {
		if paid > 0 {
			return 1
		}
		return 0
	}
	return borner((paid - budget) / budget)
}



func DepartPenalty(shiftTicks int) float64 {
	ticksPerHour := 60.0 / config.TickMinutes
	return borner(float64(shiftTicks) / ticksPerHour)
}




// SCORE: la somme pondérée 
func Score(d Departure) float64 {
	// la cible est relevée si le trajet demande plus
	target := math.Max(d.TargetKWh, d.MinKWh)
	s := EnergyScore(d.ReceivedKWh, d.MinKWh, target) -
		d.WWait*WaitPenalty(d.WaitTicks, d.StayTicks) -
		d.WCost*CostPenalty(d.Paid, d.Budget) -
		d.WDepart*DepartPenalty(d.DepartShiftTicks)
	return math.Max(0, s)
}