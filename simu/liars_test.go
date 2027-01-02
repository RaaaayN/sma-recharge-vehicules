package simu

import (
	"testing"

	"sma/agt"
	"sma/strategies"
)

// testFleet crée n voitures identiques, la seule différence possible vient donc du mensonge
func testFleet(n int) []*agt.Vehicle {
	var vehicles []*agt.Vehicle
	for i := 1; i <= n; i++ {
		// 50 kWh, 7,4 kW, de 30 % à 80 %, arrivée au tick 50, départ au tick 80, sans environnement (nil)
		vehicles = append(vehicles, agt.NewVehicle(i, 50, 7.4, 0.3, 0.8, 50, 80, 1, 1, 0.5, nil))
	}
	return vehicles
}

// Les menteurs changent ce qu'ils annoncent, jamais leur vrai départ ni leur vraie WTP et les honnêtes ne changent rien.
func TestMakeLiars(t *testing.T) {
	vehicles := testFleet(10)
	trueWTP := vehicles[0].ComputeWTPMax(50) // tous les véhicules du test sont identiques
	isLiar := MakeLiars(vehicles, 0.3, 12, 1.5, 1)
	nbLiars := 0
	for i, v := range vehicles {
		declared, wtp := 80, trueWTP
		if isLiar[i] {
			nbLiars++
			declared, wtp = 68, 1.5*trueWTP
		}
		if v.DepartTick != 80 || v.ComputeWTPMax(50) != trueWTP {
			t.Errorf("véhicule %d : le vrai départ ou la vraie WTP a changé", v.ID)
		}
		if got := v.DeclareNeed().DepartureTick; got != declared {
			t.Errorf("véhicule %d : départ annoncé %d, attendu %d", v.ID, got, declared)
		}
		if got := v.DeclaredWTPMax(50); got != wtp {
			t.Errorf("véhicule %d : WTP annoncée %f, attendu %f", v.ID, got, wtp)
		}
	}
	if nbLiars != 3 {
		t.Errorf("%d menteurs, attendu 3", nbLiars)
	}
}

// Avec EDF et la place pour une seule voiture, mentir sur le départ fait passer devant un usager identique.
func TestLiarGoesFirstWithEDF(t *testing.T) {
	honest, liar := testFleet(2)[0], testFleet(2)[1]
	liar.DeclaredDepartTick = 68
	alloc := strategies.EDF{MinKW: 1.4}.Allocate(50, 7.4, []strategies.EVState{honest.DeclareNeed(), liar.DeclareNeed()})
	if alloc[liar.ID] <= alloc[honest.ID] {
		t.Errorf("menteur %.1f kW, honnête %.1f kW : le menteur devrait passer devant", alloc[liar.ID], alloc[honest.ID])
	}
}
