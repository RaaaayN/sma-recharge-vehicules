/*
Pour avancer sur le GUI, faut créer le type snapshot qui va contenir toutes les infos qu'on veut afficher, et un type allocation qui va contenir les allocations de puissance pour chaque véhicule.


*/

package env

// TickSnapshot : ce que le serveur envoie au dashboard à chaque pas de temps.
type TickSnapshot struct {
	T              int
	PSite          float64 // limite du site (kW)
	TotalAllocated float64 // kW
	Price          float64 // €/kWh
	Vehicles       []VehicleSnapshot
}

type VehicleSnapshot struct {
	ID           int
	State        string
	Soc          float64 // entre 0 et 1
	TargetSoc    float64
	ChargerID    int // -1 si non branché
	AllocatedKW  float64
	EnergyNeeded float64 // kWh restants
	ReceivedKWh  float64 // énergie reçue depuis l'arrivée
	PaidEur      float64 // montant payé depuis l'arrivée
}
