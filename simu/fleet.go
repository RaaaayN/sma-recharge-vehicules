// génère la population de véhicules (Urgents, Navetteurs, Flexibles) avec une graine aléatoire fixe pour pouvoir comparer deux scénarios sur exactement les mêmes voitures
// ici il va notamment falloir générer les vehicules avec tirages stochastiques pour le niveau de batterie actuel / souhaité, et les heure de départs/ arrivée --> on a convenu qu'on ferait appel à une IA pour générer le panel

package simu

import (
	"math/rand/v2"
	"sma/agt"
)

// là C'EST JUSTE UNE VERSION SIMPLE POUR TESTER SANS PRENDRE EN COMPTE LES 3 TYPES DE PROFILS DE USERS !

// GenerateFleet crée n véhicules totalement aléatoires. Même graine (seed) = mêmes voitures, pour pouvoir comparer deux stratégies sur exactement la même journée !

func GenerateFleet(n int, seed uint64, e agt.VehicleEnv) []*agt.Vehicle {
	rng := rand.New(rand.NewPCG(seed, seed)) // générateur pseudo-aléatoire avec graine fixe
	vehicles := make([]*agt.Vehicle, 0, n)   // on crée un slice vide de véhicules avec une capacité initiale de n

	for i := 1; i <= n; i++ { // on crée n véhicules avec des catactéristiques aléatoires

		arrival := 42 + rng.IntN(66)        // arrivée entre 7h et 18h
		stay := 6 + rng.IntN(48)            // durée de séjour sur le parking entre 1h et 9h
		departure := min(arrival+stay, 143) // départ prévu avant minuit
		capacity := 40 + 35*rng.Float64()   // batterie des modèles de véhicules : 40 à 75 kWh
		maxPower := 7.4                     // chargeur embarqué : 7,4 ou 11 kW : 1 chance sur 2
		if rng.Float64() < 0.5 {
			maxPower = 11
		}
		soc := 0.1 + 0.5*rng.Float64()    // les véhicules arrivent avec niveau de charge entre 10 et 60 %
		target := 0.8 + 0.1*rng.Float64() // veulent repartir avec 80 à 90 %
		// paramètres de WTP : générés aléatoirement avec des valeurs comprises entre 0,5 et 1,5 pour alpha et beta, et entre 0,3 et 0,7 pour gamma
		alpha := 0.5 + rng.Float64()
		beta := 0.5 + rng.Float64()
		gamma := 0.3 + 0.4*rng.Float64()

		vehicles = append(vehicles, agt.NewVehicle(i, capacity, maxPower, soc, target, arrival, departure, alpha, beta, gamma, e))
	}
	return vehicles
}
