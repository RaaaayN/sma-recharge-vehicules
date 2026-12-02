package config


//Cste pour vehicle.go
const (

	HomeRefPrice      = 0.17 // Tarif de référence à domicile --> Benoit
)

//Cste pour manager.go

const(
	MaxSitePowerKW = 60 //Myriam je crois que tu avais dit 60 ?
	PriceStep = 0.005 //pas de prix pour le tâtonnement walrasien
	MaxPriceMarket    = 0.65 //Prix maximum autorisé pour le marché --> Benoit
)
// Faire une fonction pour calculer le prix de base du marché --> avec les resultat de l'état de l'art Benoit

func ComputeBasePrice(tick int) float64 {
	//calculer le prix de base du marché en €/kWh selon l'eq de l'état de l'art --> Benoit
	return 0.2 
}

//Cstes pour les chargeurs dans site.go
const(
	MaxChargerPowerKW = 7.4  // Puissance max d'une borne AC --> Myriam
	MinChargerPowerKW = 1.4  // Puissance min à laquelle peut charger une voiture ou une borne jsp ce qui est le plus pertinent --> Myriam
)


//Cste pour simulation.go
const(
	TickMinutes = 10 //Durée d'un tick en minutes
)