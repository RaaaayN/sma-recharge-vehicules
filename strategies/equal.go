// Partage équitable avec redistribution du surplus
// il est recalculé à chaque tick

// ici, on a PAS besoin de mettre le minimum des bornes à 1,4 kW car dans tous les cas avec 32 kW pour 15 bornes au plus, chaque véhicule reçoit au moins 32 / 15 ≈ 2,1 kW, donc toujours plus que le minimum d'une borne
package strategies

import "math"

// chaque véhicule reçoit la même part de la puissance du site
// si un véhicule ne peut pas prendre toute sa part (chargeur limité, batterie presque pleine), ce qu'il ne prend pas est redistribué équitablement aux autres
type EqualShare struct{}

func (s EqualShare) Name() string { return "Partage équitable" }

func (s EqualShare) Allocate(tick int, pSiteKW float64, evs []EVState) Allocation {
	alloc := Allocation{}

	// on ne garde que les véhicules qui peuvent encore recevoir de la puissance
	active := []EVState{}
	for _, ev := range evs {
		alloc[ev.ID] = 0
		if ev.MaxPowerKW > 0 {
			active = append(active, ev)
		}
	}

	remaining := pSiteKW
	// à chaque tour, on partage ce qui reste entre les véhicules qui ne sont pas encore au maximum
	// la boucle s'arrête quand toute la puissance est distribuée ou que tout le monde est au maximum
	for len(active) > 0 && remaining > 1e-9 {
		share := remaining / float64(len(active)) // part égale de chacun pour ce tour
		stillActive := []EVState{}
		for _, ev := range active {
			room := ev.MaxPowerKW - alloc[ev.ID] // ce que le véhicule peut encore accepter
			give := math.Min(share, room)
			alloc[ev.ID] += give
			remaining -= give
			if alloc[ev.ID] < ev.MaxPowerKW-1e-9 {
				stillActive = append(stillActive, ev) // il peut encore recevoir au prochain tour
			}
		}
		active = stillActive
	}
	return alloc
}
