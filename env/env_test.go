// ============================================================================
// teste l'attribution des bornes et l'application de la recharge
// pour lancer go test ./env/ -v
// ============================================================================

package env

import (
	"math"
	"sma/agt"
	"testing"
)

// compare deux réels avec une tolérance
func approx(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

// test qui vérifie qu'on ne peut pas brancher plus de voitures qu'il n'y a de bornes
func TestTryPlug(t *testing.T) {
	e := NewEnvironment(NewACChargers(2)) // parking de 2 bornes

	c1, ok1 := e.TryPlug(1)
	_, ok2 := e.TryPlug(2)
	if !ok1 || !ok2 {
		t.Fatal("les 2 premières voitures devraient trouver une borne")
	}
	if _, ok3 := e.TryPlug(3); ok3 {
		t.Error("la 3e voiture ne devrait pas trouver de borne (2 bornes seulement)")
	}

	e.Unplug(1, c1) // la voiture 1 part
	if _, ok := e.TryPlug(3); !ok {
		t.Error("après le départ de la voiture 1, la voiture 3 devrait pouvoir se brancher")
	}
}

// test pour checker que une voiture branchée reçoit exactement l'énergie prévue, une voiture débranchée rien
func TestApplyCharge(t *testing.T) {
	// deux voitures identiques (50 kWh, 50 % -> 90 %), une seule est branchée
	plugged := agt.NewVehicle(1, 50, 11, 0.5, 0.9, 0, 100, 1, 1, 0.5, nil)
	plugged.State = agt.VehiclePlugged
	unplugged := agt.NewVehicle(2, 50, 11, 0.5, 0.9, 0, 100, 1, 1, 0.5, nil)

	e := NewEnvironment(NewACChargers(2))
	e.SetVehicles([]*agt.Vehicle{plugged, unplugged})

	// les deux reçoivent une allocation de 7,4 kW, au prix de 0,30 €/kWh
	total := e.ApplyCharge(map[int]float64{1: 7.4, 2: 7.4}, 0.30)

	energy := 7.4 / 6.0 // 7,4 kW pendant 10 min (1/6 h) ≈ 1,233 kWh
	if !approx(total, 7.4) {
		t.Errorf("puissance totale attendue : 7,4 kW, obtenu %.3f", total)
	}
	if !approx(plugged.ReceivedKWh, energy) {
		t.Errorf("énergie reçue attendue : %.3f kWh, obtenu %.3f", energy, plugged.ReceivedKWh)
	}
	if !approx(plugged.CurrentSoC, 0.5+energy/50) {
		t.Errorf("SoC attendu : %.4f, obtenu %.4f", 0.5+energy/50, plugged.CurrentSoC)
	}
	if !approx(plugged.PaidEur, energy*0.30) {
		t.Errorf("montant payé attendu : %.3f €, obtenu %.3f", energy*0.30, plugged.PaidEur)
	}
	if unplugged.ReceivedKWh != 0 || unplugged.CurrentSoC != 0.5 {
		t.Errorf("une voiture débranchée ne devrait rien recevoir (reçu %.3f kWh, SoC %.3f)", unplugged.ReceivedKWh, unplugged.CurrentSoC)
	}
}
