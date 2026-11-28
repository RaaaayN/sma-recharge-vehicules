// Implémentation de toutes les stratégies qui utilisent un ordre de priorité : FCFS (1er arrivé 1er servi), EDF (départ le plus proche en priorité), LLF (laxité minimale en priorité) et batterie la plus faible d'abord
// on donne au premier véhicule le maximum possible on passe au suivant avec la puissance restante, etc, jusqu'à épuisement de la puissance dispo

package strategies

import (
	"math"
	"sort"
)

// allocateByPriority répartit pSiteKW entre les véhicules dans l'rodre de priorité

// minKW est la puissance minimale qu'une borne sait délivrer (1,4 kW en AC) :
// on donne d'abord le minimum à chaque véhicule, puis on complète ensuite dans l'ordre de priorité jusqu'à épuisement de la puissance globale dispo
// un véhicule reçoit donc soit 0, soit au moins minKW, jamais une puissance entre les deux

func allocateByPriority(pSiteKW, minKW float64, evs []EVState, before func(a, b EVState) bool) Allocation {
	// on trie une copie pour ne pas modifier la liste reçue en paramètre
	sorted := make([]EVState, len(evs))
	copy(sorted, evs)
	sort.Slice(sorted, func(i, j int) bool { // trie une liste en utilisant la fonction de comparaison qu'on lui donne (fonction before ici)
		a, b := sorted[i], sorted[j]
		if before(a, b) {
			return true
		}
		if before(b, a) {
			return false
		}
		return a.ID < b.ID // en cas d'égalité, départage par ID
	})

	alloc := Allocation{} // map vide pour stocker les puissances attribuées
	remaining := pSiteKW

	// on délivre le minimum garanti par la borne à chaque véhicule
	for _, ev := range sorted {
		m := math.Min(minKW, ev.MaxPowerKW) // un véhicule presque plein peut accepter moins que le minimum
		if m > 0 && remaining >= m {
			alloc[ev.ID] = m
			remaining -= m
		} else {
			alloc[ev.ID] = 0
		}
	}

	// on complète dans l'ordre de priorité avec la puissance restante
	for _, ev := range sorted {
		extra := math.Min(ev.MaxPowerKW-alloc[ev.ID], remaining) // ce que le véhicule peut encore accepter
		if extra <= 0 {
			continue
		}
		// un véhicule qui n'a rien reçu à l'étape 1 ne peut pas recevoir moins que le minimum
		if alloc[ev.ID] == 0 && extra < math.Min(minKW, ev.MaxPowerKW) {
			continue
		}
		alloc[ev.ID] += extra
		remaining -= extra
	}
	return alloc
}

// FCFS : premier arrivé, premier servi (First Come First Served)
type FCFS struct {
	MinKW float64 // puissance minimale qu'une borne sait délivrer (1,4 kW en AC)
}

func (s FCFS) Name() string { return "FCFS (premier arrivé, premier servi)" }

func (s FCFS) Allocate(tick int, pSiteKW float64, evs []EVState) Allocation {
	return allocateByPriority(pSiteKW, s.MinKW, evs, func(a, b EVState) bool {
		return a.ArrivalTick < b.ArrivalTick
	})
}

// EDF : départ le plus proche d'abord (Earliest Deadline First)
type EDF struct {
	MinKW float64 // puissance minimale qu'une borne sait délivrer (1,4 kW en AC)
}

func (s EDF) Name() string { return "EDF (départ le plus proche d'abord)" }

func (s EDF) Allocate(tick int, pSiteKW float64, evs []EVState) Allocation {
	return allocateByPriority(pSiteKW, s.MinKW, evs, func(a, b EVState) bool {
		return a.DepartureTick < b.DepartureTick
	})
}

// LLF : laxité minimale d'abord (Least Laxity First)
// laxité = temps restant avant le départ − temps de charge minimal à puissance max = marge de temps
type LLF struct {
	TickHours float64 // durée d'un tick en heures
	MinKW     float64 // puissance minimale qu'une borne sait délivrer (1,4 kW en AC)
}

func (s LLF) Name() string { return "LLF (laxité minimale d'abord)" }

func (s LLF) Allocate(tick int, pSiteKW float64, evs []EVState) Allocation {
	return allocateByPriority(pSiteKW, s.MinKW, evs, func(a, b EVState) bool {
		return Laxity(a, tick, s.TickHours) < Laxity(b, tick, s.TickHours)
	})
}

// Laxity renvoie la marge de temps du véhicule en heures
// temps restant avant le départ − temps de charge minimal à puissance max
func Laxity(ev EVState, tick int, tickHours float64) float64 {
	remainingHours := float64(ev.DepartureTick-tick) * tickHours
	if ev.MaxPowerKW <= 0 {
		return remainingHours // le véhicule n'accepte plus rien : il n'a pas besoin de temps de charge
	}
	return remainingHours - ev.EnergyNeedKWh/ev.MaxPowerKW
}

// LowestSoCFirst : batterie la plus faible d'abord
type LowestSoCFirst struct {
	MinKW float64 // puissance minimale qu'une borne sait délivrer (1,4 kW en AC)
}

func (s LowestSoCFirst) Name() string { return "Batterie la plus faible d'abord" }

func (s LowestSoCFirst) Allocate(tick int, pSiteKW float64, evs []EVState) Allocation {
	return allocateByPriority(pSiteKW, s.MinKW, evs, func(a, b EVState) bool {
		return a.SoC < b.SoC
	})
}
