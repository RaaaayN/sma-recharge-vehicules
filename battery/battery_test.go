package battery

import (
	"math"
	"testing"
)

// dt = durée d'un tick en heure
const dt = 10.0 / 60.0

// almostEqual compare deux nombres à virgule avec une petite marge d'erreur pour les arrondis
func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

// test pour vérifier que la fonction est la même que la courbe Linear2Stage sur l'exemple donné dans l'état de l'art
func TestMaxAcceptedPowerKW(t *testing.T) {
	cas := []struct {
		soc     float64
		attendu float64
	}{
		{0.50, 7.4}, // valeurs de l'état de l'art
		{0.80, 7.4},
		{0.90, 3.7},
		{0.95, 1.85},
		{1.00, 0},
	}
	for _, c := range cas {
		obtenu := MaxAcceptedPowerKW(c.soc, 7.4)
		if !almostEqual(obtenu, c.attendu) {
			t.Errorf("SoC = %.2f : attendu %.2f kW, obtenu %.2f kW", c.soc, c.attendu, obtenu)
		}
	}
}

// on utilise des tests chiffrés qui vérifient que la puissance reçue est bien le minimum des différentes limites.
func TestReceivedPowerKW(t *testing.T) {
	// cas où le coordinateur ne donne que 2 kW : c'est lui qui limite
	if p := ReceivedPowerKW(2, 7.4, 7.4, 0.5, 20, dt); !almostEqual(p, 2) {
		t.Errorf("limite coordinateur : attendu 2 kW, obtenu %.2f kW", p)
	}
	// cas où le chargeur embarqué est de 3,7 kW : c'est le véhicule qui limite
	if p := ReceivedPowerKW(7.4, 7.4, 3.7, 0.5, 20, dt); !almostEqual(p, 3.7) {
		t.Errorf("limite véhicule : attendu 3.7 kW, obtenu %.2f kW", p)
	}
	// cas où il ne manque que 0,5 kWh : sur 10 min, 3 kW suffisent
	if p := ReceivedPowerKW(7.4, 7.4, 7.4, 0.5, 0.5, dt); !almostEqual(p, 3) {
		t.Errorf("limite énergie manquante : attendu 3 kW, obtenu %.2f kW", p)
	}
	// cas où il n'y a rien à charger
	if p := ReceivedPowerKW(7.4, 7.4, 7.4, 0.5, 0, dt); p != 0 {
		t.Errorf("rien à charger : attendu 0 kW, obtenu %.2f kW", p)
	}
}

// test qui vérifie la mise à jour du niveau de charge
func TestUpdateSoC(t *testing.T) {
	// 6 kW pendant 10 min sur 60 kWh
	if soc := UpdateSoC(0.5, 6, dt, 60); !almostEqual(soc, 0.5+1.0/60) {
		t.Errorf("attendu %.4f, obtenu %.4f", 0.5+1.0/60, soc)
	}
	// le SoC ne dépasse jamais 100 %.
	if soc := UpdateSoC(0.99, 50, dt, 10); soc != 1 {
		t.Errorf("le SoC devrait plafonner à 1, obtenu %.4f", soc)
	}
}
