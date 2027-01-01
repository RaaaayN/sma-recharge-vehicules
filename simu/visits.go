// Fait revenir les mêmes usagers d'ACN avec leurs vraies visites :
// le jour 1 la première visite de chacun, le jour 2 la deuxième, etc. (pas forcément à la même date)

package simu

import (
	"fmt"
	"math/rand/v2"
)

// SampleVisits tire n usagers venus au moins days fois et renvoie leur visite numéro day (1 = la première).
func SampleVisits(sessions []Session, n, day, days int, seed uint64) ([]VehicleSpec, error) {
	visits := map[string][]Session{} // les visites de chaque usager, dans l'ordre des dates
	var regulars []string            // les usagers venus au moins days fois
	for _, s := range sessions {
		if s.User == "" {
			continue // si l'usager est inconnu on peut pas le suivre
		}
		visits[s.User] = append(visits[s.User], s)
		if len(visits[s.User]) == days {
			regulars = append(regulars, s.User)
		}
	}
	if len(regulars) < n {
		return nil, fmt.Errorf("seulement %d usagers d'ACN sont venus au moins %d fois : baissez -n ou -days", len(regulars), days)
	}

	rng := rand.New(rand.NewPCG(seed, seed))
	var picks []pick
	for _, k := range rng.Perm(len(regulars))[:n] {
		s := visits[regulars[k]][day-1]
		picks = append(picks, pick{classify(s), s})
	}
	return DefaultHypotheses().complete(picks, rng), nil
}
