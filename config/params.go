package config

// Cste pour vehicle.go
const (
	HomeRefPrice = 0.17 // Tarif de référence à domicile --> Benoit
)

//Cste pour manager.go

const (
	MaxSitePowerKW = 40.0  // puissance max du site ATTENTION A BIEN METTRE UN REEL SI QQN LE MODIFIE (surtout pas un entier la team)
	PriceStep      = 0.005 //pas de prix pour le tâtonnement walrasien
	MaxPriceMarket = 0.65  //Prix maximum autorisé pour le marché --> Benoit
)

// Faire une fonction pour calculer le prix de base du marché --> avec les resultat de l'état de l'art Benoit

func ComputeBasePrice(tick int) float64 {
	//calculer le prix de base du marché en €/kWh selon l'eq de l'état de l'art --> Benoit
	return 0.2
}

// Cstes pour les chargeurs dans site.go
const (
	MaxChargerPowerKW = 7.4 // Puissance max d'une borne AC --> Myriam
	MinChargerPowerKW = 1.4 // Puissance min à laquelle peut charger une voiture ou une borne jsp ce qui est le plus pertinent --> Myriam
)

// Cste pour simulation.go
const (
	TickMinutes = 10 //Durée d'un tick en minutes
)

// Scénario simulé
const (
	NbChargers       = 15   // nombre de bornes AC du parking
	NbVehicles       = 50   // nombre de véhicules sur la journée (parking de centre-ville)
	FixedPriceEurKWh = 0.20 // prix affiché par le parking en mode prix fixe
	Seed             = 42   // graine aléatoire : même graine = mêmes voitures
	KWhPerVehicle    = 0.17 // quantité d'énergie à fournir à chaque véhicule pour atteindre son objectif de charge
	KWhPerKm         = 0.15 // consommation moyenne d'un véhicule électrique en kWh/km
)
