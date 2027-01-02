// Choisit les usagers qui mentent au coordinateur
// Deux mensonges possibles :
//-sur l'heure de départ. Ils annoncent un départ plus tôt que le vrai
//- sur la WTP : ils répondent aux prix du marché comme si leur prix maximum était plus haut (ou plus bas) que le vrai.

package simu

import (
	"math"
	"math/rand/v2"

	"sma/agt"
)

// lie fait mentir un usager sur son départ et sur sa WTP
func lie(v *agt.Vehicle, advanceTicks int, wtpLie float64) {
	v.DeclaredDepartTick = max(v.ArrivalTick+1, v.DepartTick-advanceTicks) // le départ annoncé reste après l'arrivée
	v.WTPLie = wtpLie
}

// DrawLiars tire au hasard les usagers qui peuvent mentir
// share est la part de menteurs
// renvoie leurs numéros. Même graine = mêmes usagers
func DrawLiars(n int, share float64, seed uint64) []int {
	rng := rand.New(rand.NewPCG(seed, 7)) // générateur à part pr pas changer le tirage de la flotte
	nbLiars := int(math.Round(share * float64(n)))
	return rng.Perm(n)[:nbLiars]
}

// MakeLiars tire au hasard une part des véhicules entre 0 et 1 qui vont mentir
// sur leur départ annoncé (advanceTicks plus tôt) et sur leur WTP (facteur wtpLie)
// renvoie pour chaque véhicule s'il ment.
// Même graine = mêmes menteurs
func MakeLiars(vehicles []*agt.Vehicle, share float64, advanceTicks int, wtpLie float64, seed uint64) []bool {
	isLiar := make([]bool, len(vehicles))
	for _, i := range DrawLiars(len(vehicles), share, seed) {
		isLiar[i] = true // on le marque comme menteur
		lie(vehicles[i], advanceTicks, wtpLie)
	}
	return isLiar
}

// laisse les usagers qui peuvent mentir décider s'ils mentent aujourd'hui d'après leurs jours précédents
// les autres disent toujours la vérité
// renvoie pour chaque véhicule s'il ment
func ChooseLiars(vehicles []*agt.Vehicle, canLie []int, past []agt.Experience, advanceTicks int, wtpLie float64, rng *rand.Rand) []bool {
	isLiar := make([]bool, len(vehicles))
	for _, i := range canLie {
		if past[i].WantsToLie(rng) {
			isLiar[i] = true
			lie(vehicles[i], advanceTicks, wtpLie)
		}
	}
	return isLiar
}
