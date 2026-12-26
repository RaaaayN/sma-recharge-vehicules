// Choisit les usagers qui mentent sur leur heure de départ
// ils annoncent au manager un départ plus tôt que le vrai

package simu

import (
	"math"
	"math/rand/v2"

	"sma/agt"
)

// MakeLiars tire au hasard une part des véhicules entre 0 et 1 qui vont mentir
// ils annoncent départ advanceTicks plus tôt que le vrai,et renvoie pour chaque véhicule s'il ment.
// Même graine = mêmes menteurs
func MakeLiars(vehicles []*agt.Vehicle, share float64, advanceTicks int, seed uint64) []bool {
	rng := rand.New(rand.NewPCG(seed, 7)) // générateur à part pr pas changer le tirage de la flotte
	nbLiars := int(math.Round(share * float64(len(vehicles))))
	isLiar := make([]bool, len(vehicles))
	for _, i := range rng.Perm(len(vehicles))[:nbLiars] {
		v := vehicles[i]
		isLiar[i] = true
		v.DeclaredDepartTick = max(v.ArrivalTick+1, v.DepartTick-advanceTicks) // le départ annoncé reste après l'arrivée
	}
	return isLiar
}
