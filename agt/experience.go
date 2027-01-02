// Mémoire d'un usager d'un jour à l'autre
// il retient sa satisfaction les jours où il a menti et les jours où il a dit la vérité, puis choisit ce qui lui a le mieux réussi

package agt

import "math/rand/v2"

const (
	tryRate = 0.1  // un jour sur dix, il se demande s'il va mentir ou non
	minGain = 0.01 // gain de satisfaction à partir duquel mentir vaut la peine
)

// Experience contient ce qu'un usager a retenu des jours précédents
type Experience struct {
	truthSum, lieSum   float64 // somme de ses satisfactions les jours où il dit la vérité, somme de ses satisfactions les jours où il ment
	truthDays, lieDays int     // nombre de jours de chaque sorte
}

// WantsToLie renvoie le choix de l'usager pour aujourd'hui
func (x *Experience) WantsToLie(rng *rand.Rand) bool {
	if x.truthDays == 0 {
		return false // le 1er jour, il dit la vérité
	}
	truth := x.truthSum / float64(x.truthDays) // sa satisfaction moyenne quand il dit la vérité (entre 0 et 1)
	if rng.Float64() < tryRate {
		return rng.Float64() < 1-truth // 1-truth est sa déception. Plus il est déçu, plus il a de chances de mentir
	}
	if x.lieDays == 0 {
		return false // il n'a pas encore essayé de mentir, il dit la vérité
	}
	return x.lieSum/float64(x.lieDays) > truth+minGain
}

// Learn retient la satisfaction obtenue aujourd'hui
func (x *Experience) Learn(lied bool, score float64) {
	if lied {
		x.lieSum += score
		x.lieDays++
	} else {
		x.truthSum += score
		x.truthDays++
	}
}
