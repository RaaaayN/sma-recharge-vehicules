// Le package battery modélise la charge d'une batterie de véhicule électrique
// TO DO plus tard : pour l'instant on ne travaille qu'avec des charges en AC où la puissance reçue ets limitée par le chergeur du véhicule

// modèle Linear2Stage du simulateur ACN-Sim
//  - tant que la batterie est sous un seuil (80 %), elle accepte toute la puissance que permet le chargeur du véhicule
//  - au-delà du seuil, la puissance acceptée baisse en ligne droite jusqu'à 0 quand la batterie est pleine pour la préserver et éviter les surchauffes

package battery

import "math"

const Threshold = 0.8

// renvoie la puissance maximale que le véhicule accepte, selon son niveau de charge SoC (entre 0 et 1) et la puissance max de son chargeur
func MaxAcceptedPowerKW(soc, chargerKW float64) float64 {
	if soc >= 1 {
		return 0
	}
	if soc <= Threshold {
		return chargerKW // accepte toute la puissance du chargeur
	}
	// baisse linéaire entre le seuil 80 % et 100 %
	return chargerKW * (1 - soc) / (1 - Threshold)
}

// renvoie la puissance réellement reçue par le véhicule = minimum entre la puissance attribuée par le coordinateur, la puissance max de la borne, la puissance max acceptée par le véhicule et la puissance qui suffit à combler l'énergie manquante (pour ne pas charger + que ce que la voiture demande sur la durée d'un tick)
func ReceivedPowerKW(allocKW, stationKW, chargerKW, soc, energyNeedKWh, dtHours float64) float64 {
	if energyNeedKWh <= 0 || dtHours <= 0 {
		return 0
	}
	p := math.Min(allocKW, stationKW)
	p = math.Min(p, MaxAcceptedPowerKW(soc, chargerKW))
	p = math.Min(p, energyNeedKWh/dtHours)
	return math.Max(p, 0)
}

// renvoie le nouveau niveau de charge après avoir reçu powerKW (charge sur 1 tick) pendant dtHours heures
func UpdateSoC(soc, powerKW, dtHours, capacityKWh float64) float64 {
	if capacityKWh <= 0 { // capacityKWh est la capacité max de charge de la batterie
		return soc
	}
	newSoC := soc + powerKW*dtHours/capacityKWh
	return math.Min(newSoC, 1)
}
