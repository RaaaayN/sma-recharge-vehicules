
package simu

import (
	"math/rand/v2"
	"sma/config"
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


func (r Range) draw(rng *rand.Rand) float64 {
	return r.Min + (r.Max-r.Min)*rng.Float64()
}





/*
Agathe: ici tu pourras définir les profils de véhicules (Urgent, Navetteur, Flexible) avec leurs caractéristiques et leurs parts dans la flotte.
Benoit: c'est ici que les variables seront générées pour générer les profils.

Les fonctions marchent, pour le moment ça sert un peu d'interface pour faire tourner des simulations, 
mais il faudra travailler à générer les profils de manière réaliste.


*/

var Profiles = []Profile{
	{
		Name: "urgent", Share: 0.2,
		ArrivalHour: Range{7, 19}, StayHours: Range{0.5, 2},
		ArrivalSoC: Range{0.05, 0.25}, TargetSoC: Range{0.6, 0.8},
		TripKm: Range{40, 120}, ReserveKWh: Range{3, 6},
		BudgetEurKWh: Range{0.40, 0.60},
		WWait: Range{0.4, 0.6}, WCost: Range{0.05, 0.15}, WDepart: Range{0.3, 0.5},
		Alpha: Range{1.2, 1.8}, Beta: Range{1.2, 1.8}, Gamma: Range{0.5, 0.7},
	},
	{
		Name: "navetteur", Share: 0.5,
		ArrivalHour: Range{7, 9.5}, StayHours: Range{7, 10},
		ArrivalSoC: Range{0.2, 0.5}, TargetSoC: Range{0.8, 0.9},
		TripKm: Range{20, 60}, ReserveKWh: Range{2, 4},
		BudgetEurKWh: Range{0.20, 0.30},
		WWait: Range{0.1, 0.2}, WCost: Range{0.2, 0.3}, WDepart: Range{0.3, 0.5},
		Alpha: Range{0.8, 1.2}, Beta: Range{0.5, 1.0}, Gamma: Range{0.4, 0.6},
	},
	{
		Name: "flexible", Share: 0.3,
		ArrivalHour: Range{9, 17}, StayHours: Range{3, 8},
		ArrivalSoC: Range{0.3, 0.7}, TargetSoC: Range{0.7, 0.9},
		TripKm: Range{10, 40}, ReserveKWh: Range{1, 3},
		BudgetEurKWh: Range{0.15, 0.22},
		WWait: Range{0.05, 0.1}, WCost: Range{0.4, 0.6}, WDepart: Range{0, 0.1},
		Alpha: Range{0.5, 0.9}, Beta: Range{0.3, 0.7}, Gamma: Range{0.2, 0.4},
	},
}




// tire un profil selon les parts (profiles est dans le même ordre que ProfileID)
func pickProfile(rng *rand.Rand, profiles []Profile) ProfileID {
	x := rng.Float64()
	for i, p := range profiles {
		if x < p.Share {
			return ProfileID(i)
		}
		x -= p.Share
	}
	return ProfileID(len(profiles) - 1) // arrondis
}

func hourToTick(h float64) int {
	return int(h * 60 / config.TickMinutes)
}
