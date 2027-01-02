package stats

import (
	"math"
	"slices"
	"sma/config"
)

type Departure struct {
	ReceivedKWh, MinKWh, TargetKWh float64
	WaitTicks, StayTicks           int
	Paid, Budget                   float64
	DepartShiftTicks               int
	GaveUp                         bool    // a renoncé à attendre une borne
	WWait, WCost, WDepart          float64 // poids selon le profil (à posteriori du rechargement)
}

type Summary struct {
	TargetRate   float64
	CriticalRate float64
	MeanScore    float64
	P10Score     float64
	Jain         float64
	AbandonRate  float64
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

// ça c'est la fonction qui calcule les statistiques globales sur tous les départs, pour l'export CSV
func Summarize(ds []Departure) Summary {
	// aucun départ : rien à mesurer, et on évite de diviser par zéro
	if len(ds) == 0 {
		return Summary{}
	}

	var reached, critical, gaveUp float64
	var sumScore float64
	var sommeX, sommeX2 float64           // somme et somme des carrés pour l'indice de Jain
	scores := make([]float64, 0, len(ds)) // tous les scores, pour le 10e centile

	for _, d := range ds {
		// la cible est relevée si le trajet demande plus
		target := math.Max(d.TargetKWh, d.MinKWh)

		// est ce que l'on a atteint l'objectif
		if d.ReceivedKWh >= target-0.02 { // tolérance de 20 Wh : un véhicule se débranche dès qu'il lui manque moins de 0,01 kWh
			reached++
		}

		// est ce que l'on a atteint le minimum requis
		if d.ReceivedKWh < d.MinKWh {
			critical++
		}

		if d.GaveUp {
			gaveUp++
		}

		s := Score(d)
		scores = append(scores, s)
		sumScore += s

		x := 1.0
		if target > 0 {
			x = d.ReceivedKWh / target
		}
		sommeX += x
		sommeX2 += x * x
	}

	n := float64(len(ds))

	// tri croissant : les plus mal servis sont au début
	slices.Sort(scores)

	jain := 1.0 // tout le monde à zéro : égalité parfaite
	if sommeX2 > 0 {
		jain = sommeX * sommeX / (n * sommeX2)
	}

	return Summary{
		TargetRate:   reached / n,
		CriticalRate: critical / n,
		MeanScore:    sumScore / n,
		P10Score:     scores[len(scores)/10], // score à 10 % de la liste triée
		Jain:         jain,
		AbandonRate:  gaveUp / n,
	}
}

