//Définit les structures passives du lieu : Charger (avec sa puissance max) et ParkingSite (avec sa puissance max)
//Ici on peut définir tous les objets statiques (apprtenant au O du modèle de Ferber)

package env

import (
	"sma/config"
)

type ChargerKind int

const (
	AC ChargerKind = iota
	DC
)

// Charger
type Charger struct {
	ID         int
	Kind       ChargerKind
	MaxPowerKW float64
	MinPowerKW float64
	Occupant   int // ID du véhicule qui occupe la borne,passe à null si la borne est libre
}

func NewCharger(id int, kind ChargerKind) *Charger {
	return &Charger{
		ID:         id,
		Kind:       kind,
		MaxPowerKW: config.MaxChargerPowerKW,
		MinPowerKW: config.MinChargerPowerKW,
		Occupant:   -1,
	}
}

func NewACChargers(nbChargers int) []Charger {
	chargers := make([]Charger, nbChargers)
	for i := 0; i < nbChargers; i++ {
		chargers[i] = Charger{
			ID:         i,
			Kind:       AC,
			MaxPowerKW: config.MaxChargerPowerKW,
			MinPowerKW: config.MinChargerPowerKW,
			Occupant:   -1,
		}
	}
	return chargers
}
