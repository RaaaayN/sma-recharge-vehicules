// regroupe les stratégies de répartition de la puissance entre les véhicules branchés sur le parking
package strategies

// contient ce qu'une stratégie a besoin de savoir sur un véhicule
// TODO : le manager doit remplir la strucutre à partir de Vehicle
type EVState struct {
	ID            int
	ArrivalTick   int
	DepartureTick int     // tick de départ annoncé par l'usager
	EnergyNeedKWh float64 // énergie qui manque pour atteindre l'objectif de charge
	MaxPowerKW    float64 // puissance max acceptée : min(borne, chargeur, batterie)
	SoC           float64 // State of Charge
}

// associe à chaque véhicule la puissance qui lui est attribuée
type Allocation map[int]float64 // une map (comme un dictionnaire) avec clé = ID du véhicule et valeur = puissance attribuée

// interface commune à toutes les stratégies de répartition
type PowerStrategy interface {
	Name() string // renvoie le nom de la stratégie (pour affichage dans les logs)

	// répartit la puissance disponible pSiteKW entre les véhicules branchés
	Allocate(tick int, pSiteKW float64, evs []EVState) Allocation
}

// renvoie la somme des puissances attribuées
func (a Allocation) Total() float64 {
	total := 0.0
	for _, p := range a { // on parcourt les valeurs de puissance dans la map
		total += p
	}
	return total
}
