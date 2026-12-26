// génère la population de véhicules (Urgents, Navetteurs, Flexibles) avec une graine aléatoire fixe pour pouvoir comparer deux scénarios sur exactement les mêmes voitures
// ici il va notamment falloir générer les vehicules avec tirages stochastiques pour le niveau de batterie actuel / souhaité, et les heure de départs/ arrivée --> on a convenu qu'on ferait appel à une IA pour générer le panel

package simu

import (
	"math"
	"math/rand/v2"

	"sma/agt"
	"sma/config" // KWhPerKm (consommation) pour calculer E_min
	"sma/stats"  // MinEnergy : E_min = distance × consommation + réserve
)

// les caractéristiques de chaque véhicule sont maintenant tirées dans les intervalles de son profil (urgent, navetteur, flexible), définis dans profile.go
// les valeurs des profils sont provisoires, à caler sur le dataset ACN

// GenerateFleet crée n véhicules à partir des profils d'usagers. Même graine (seed) = mêmes voitures, pour pouvoir comparer deux stratégies sur exactement la même journée !

func GenerateFleet(n int, seed uint64, e agt.VehicleEnv) []*agt.Vehicle {
	rng := rand.New(rand.NewPCG(seed, seed)) // générateur pseudo-aléatoire avec graine fixe
	vehicles := make([]*agt.Vehicle, 0, n)   // on crée un slice vide de véhicules avec une capacité initiale de n

	for i := 1; i <= n; i++ { // on crée n véhicules avec des catactéristiques aléatoires

		p := pickProfile(rng) // tirage du profil de l'usager selon les parts de chaque profil dans la flotte

		arrival := hourToTick(p.ArrivalHour.draw(rng))    // heure d'arrivée tirée dans l'intervalle du profil, convertie en tick
		stay := max(1, hourToTick(p.StayHours.draw(rng))) // durée de séjour du profil, au moins 1 tick
		departure := min(arrival+stay, 143)               // départ prévu avant minuit
		capacity := 40 + 35*rng.Float64()                 // batterie des modèles de véhicules : 40 à 75 kWh
		maxPower := 7.4                                   // chargeur embarqué : 7,4 ou 11 kW : 1 chance sur 2
		if rng.Float64() < 0.5 {
			maxPower = 11
		}
		soc := p.ArrivalSoC.draw(rng)   // niveau de charge à l'arrivée, selon le profil
		target := p.TargetSoC.draw(rng) // niveau de charge souhaité au départ, selon le profil

		// besoin réel du prochain trajet + réserve (énergie absolue dans la batterie au départ, inconnue du manager)
		need := stats.MinEnergy(p.TripKm.draw(rng), config.KWhPerKm, p.ReserveKWh.draw(rng))
		// E_min = ce qu'il reste à recevoir une fois déduite l'énergie déjà présente à l'arrivée
		minKWh := math.Max(0, need-soc*capacity)

		// on impose E_min ≤ E_cible : si le trajet demande plus que la cible, on relève la cible (sans dépasser 100 %)
		target = math.Max(target, math.Min(1, soc+minKWh/capacity))
		minKWh = math.Min(minKWh, (target-soc)*capacity) // si même à 100 % le trajet n'est pas couvert, E_min est ramené à E_cible

		// paramètres de WTP : tirés dans les intervalles du profil (un urgent accepte de payer plus cher qu'un flexible)
		alpha := p.Alpha.draw(rng)
		beta := p.Beta.draw(rng)
		gamma := p.Gamma.draw(rng)

		v := agt.NewVehicle(i, capacity, maxPower, soc, target, arrival, departure, alpha, beta, gamma, e)

		// infos du profil utilisées par les métriques de satisfaction (stats.Departure)
		v.Profile = p.Name
		v.MinKWh = minKWh
		v.BudgetEurKWh = p.BudgetEurKWh.draw(rng)                                               // prix moyen jugé acceptable (€/kWh)
		
		
		// poids des pénalités déduits des paramètres de prix du véhicule
		t := math.Min(1, beta/1.8) // pression du temps, entre 0 et 1 (1,8 = β maximal des profils)
		v.WWait = 0.6 * t
		v.WCost = 0.8 - gamma // γ faible = sensible au prix
		v.WDepart = 0.5 * t



		vehicles = append(vehicles, v)
	}
	return vehicles
}
