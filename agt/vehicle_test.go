// ============================================================================
// Teste les calculs du véhicule sur des cas calculables à la main
// pour le lancer : go test ./agt/ -v
// ============================================================================

package agt

import (
	"sma/config"
	"testing"
)

// véhicule de test
func newTestVehicle(capacity, maxPowerKW, soc, target float64, arrival, departure int) *Vehicle {
	return NewVehicle(1, capacity, maxPowerKW, soc, target, arrival, departure, 1.0, 1.0, 0.5, nil)
}

// compare deux réels avec une tolérance
func approx(a, b float64) bool {
	d := a - b
	return d < 1e-6 && d > -1e-6
}

// test 1 : la fiche envoyée au manager
func TestDeclareNeed(t *testing.T) {
	// batterie de 50 kWh, de 40 % à 80 % -> besoin de 20 kWh alors que chargeur 11 kW et borne 7,4 kW
	v := newTestVehicle(50, 11, 0.4, 0.8, 48, 100)
	ev := v.DeclareNeed()
	if !approx(ev.EnergyNeedKWh, 20) {
		t.Errorf("besoin attendu : 20 kWh, obtenu %.3f", ev.EnergyNeedKWh)
	}
	if !approx(ev.MaxPowerKW, config.MaxChargerPowerKW) {
		t.Errorf("puissance utile attendue : %.1f kW (limite de la borne), obtenu %.3f", config.MaxChargerPowerKW, ev.MaxPowerKW)
	}
	if ev.DepartureTick != 100 {
		t.Errorf("départ annoncé attendu : 100, obtenu %d", ev.DepartureTick)
	}

	// presque pleine : il manque 0,5 kWh, à charger en un tick de 10 min -> 0,5 / (1/6) = 3 kW
	almostFull := newTestVehicle(50, 11, 0.79, 0.80, 48, 100)
	if p := almostFull.DeclareNeed().MaxPowerKW; !approx(p, 3.0) {
		t.Errorf("presque pleine : 3 kW attendus, obtenu %.3f", p)
	}

	// pleine : plus besoin de rien
	full := newTestVehicle(50, 11, 0.8, 0.8, 48, 100)
	if p := full.DeclareNeed().MaxPowerKW; p != 0 {
		t.Errorf("voiture pleine : 0 kW attendu, obtenu %.3f", p)
	}
}

// test 2 : la demande de puissance selon le prix (base du marché)
func TestComputeRequestedPower(t *testing.T) {
	v := newTestVehicle(50, 11, 0.3, 0.8, 48, 100)

	// prix très bas (sous WTPfull) -> elle charge à fond
	if p := v.ComputeRequestedPower(60, 0.10); !approx(p, config.MaxChargerPowerKW) {
		t.Errorf("prix très bas : %.1f kW attendus, obtenu %.3f", config.MaxChargerPowerKW, p)
	}
	// prix très élevé (au-dessus de WTPmax) -> elle ne charge pas
	if p := v.ComputeRequestedPower(60, 10.0); p != 0 {
		t.Errorf("prix très élevé : 0 kW attendu, obtenu %.3f", p)
	}
}

// test 3 : urgence μ = (temps nécessaire) / (temps restant)
func TestComputeMu(t *testing.T) {
	// besoin de 20 kWh à 10 kW -> 2 h nécessaires ; à t=60, départ à t=84 -> 24 ticks = 4 h restantes -> μ = 0,5
	v := newTestVehicle(50, 10, 0.4, 0.8, 48, 84)
	if mu := v.computeMu(60); !approx(mu, 0.5) {
		t.Errorf("μ attendu : 0,5, obtenu %.3f", mu)
	}
	// plus le départ approche, plus l'urgence est forte
	if v.computeMu(78) <= v.computeMu(60) {
		t.Errorf("μ devrait augmenter quand le départ approche : %.3f à t=78, %.3f à t=60", v.computeMu(78), v.computeMu(60))
	}
}
