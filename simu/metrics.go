package simu

import (
	"sma/agt"
	"sma/stats"
)

// Departures convertit l'état final des véhicules en entrées pour les métriques de satisfaction.
// À appeler une fois la journée simulée.


func Departures(vehicles []*agt.Vehicle) []stats.Departure {
	ds := make([]stats.Departure, 0, len(vehicles))
	for _, v := range vehicles {
		target := (v.TargetSoC - v.ArrivalSoC) * v.BatteryCapacity
		stay := v.DepartTick - v.ArrivalTick
		wait := stay // jamais chargé : il a attendu tout son séjour
		if v.FirstChargeTick >= 0 {
			wait = v.FirstChargeTick - v.ArrivalTick
		} else if v.GaveUp {
			wait = v.GaveUpTick - v.ArrivalTick // il n'attend plus après avoir renoncé
		}
		ds = append(ds, stats.Departure{
			ReceivedKWh: v.ReceivedKWh,
			TargetKWh:   target,
			MinKWh:      v.MinKWh,
			WaitTicks:   wait,
			StayTicks:   stay,
			Paid:        v.PaidEur,
			Budget:      v.BudgetEurKWh * target,
			WWait:       v.WWait,
			WCost:       v.WCost,
			WDepart:     v.WDepart,
			GaveUp:      v.GaveUp,
		})
	}
	return ds
}