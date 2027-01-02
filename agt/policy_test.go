package agt

import (
	"sma/strategies"
	"testing"
)

const (
	testPSite     = 10.0 // puissance du site réduite pour créer facilement de la congestion
	testPriceStep = 0.005
	testMaxPrice  = 0.65
)

// somme des puissances allouées
func sumAlloc(alloc map[int]float64) float64 {
	total := 0.0
	for _, p := range alloc {
		total += p
	}
	return total
}

// en market si la demande tient dans P_site chacun reçoit sa demande
func TestMarketDemandUnderPSite(t *testing.T) {
	m := MarketPolicy{PriceStep: testPriceStep, MaxPrice: testMaxPrice}
	answers := []strategies.EVState{{ID: 1, MaxPowerKW: 3}, {ID: 2, MaxPowerKW: 4}}
	done, _, alloc := m.Decide(0, 0.20, testPSite, answers)
	if !done {
		t.Fatal("le marché devrait s'arrêter : 7 kW demandés pour 10 kW disponibles")
	}
	if alloc[1] != 3 || alloc[2] != 4 {
		t.Errorf("chaque voiture devrait recevoir sa demande, obtenu %v", alloc)
	}
}

// market : si la demande dépasse P_site, le prix monte d'un pas
func TestMarketRaisesPrice(t *testing.T) {
	m := MarketPolicy{PriceStep: testPriceStep, MaxPrice: testMaxPrice}
	answers := []strategies.EVState{{ID: 1, MaxPowerKW: 7.4}, {ID: 2, MaxPowerKW: 7.4}}
	done, next, _ := m.Decide(0, 0.20, testPSite, answers)
	if done {
		t.Fatal("le marché devrait continuer : 14,8 kW demandés pour 10 kW disponibles")
	}
	if !approx(next, 0.205) {
		t.Errorf("le prix devrait monter d'un pas (0,205), obtenu %.3f", next)
	}
}

// market au prix max : les demandes sont réduites proportionnellement pour respecter P_site pcq oon ne peut plus monter le prix
func TestMarketCutsAtMax(t *testing.T) {
	m := MarketPolicy{PriceStep: testPriceStep, MaxPrice: testMaxPrice}
	answers := []strategies.EVState{{ID: 1, MaxPowerKW: 7.4}, {ID: 2, MaxPowerKW: 7.4}}
	done, _, alloc := m.Decide(0, testMaxPrice, testPSite, answers)
	if !done {
		t.Fatal("au prix max, le marché devrait s'arrêter")
	}
	// 14,8 kW demandés pour 10 kW disponibles -> total ramené à 10 kW, soit 5 kW chacune
	if !approx(sumAlloc(alloc), testPSite) {
		t.Errorf("au prix max, le total devrait être ramené à %.0f kW, obtenu %.2f", testPSite, sumAlloc(alloc))
	}
	if !approx(alloc[1], 5) || !approx(alloc[2], 5) {
		t.Errorf("demandes égales : chacune devrait recevoir 5 kW, obtenu %v", alloc)
	}
}

// prix fixe : un seul tour avec P_site respectée
func TestFixedPriceOneRound(t *testing.T) {
	f := FixedPricePolicy{Price: 0.17, Strategy: strategies.EDF{MinKW: 1.4}}
	answers := []strategies.EVState{
		{ID: 1, DepartureTick: 100, MaxPowerKW: 7.4},
		{ID: 2, DepartureTick: 70, MaxPowerKW: 7.4}, // part en premier
	}
	done, price, alloc := f.Decide(60, 0.17, testPSite, answers)
	if !done || price != 0.17 {
		t.Fatalf("le prix fixe devrait s'arrêter au premier tour à 0,17, obtenu done=%v prix=%.2f", done, price)
	}
	if sumAlloc(alloc) > testPSite+1e-9 {
		t.Errorf("la puissance totale ne devrait pas dépasser %.0f kW, obtenu %.2f", testPSite, sumAlloc(alloc))
	}
	if !approx(alloc[2], 7.4) {
		t.Errorf("EDF : la voiture 2 part en premier, elle devrait recevoir 7,4 kW, obtenu %.2f", alloc[2])
	}
}

// hybride : comme le marché sous le prix max, puis la stratégie tranche au prix max
func TestHybridUsesStrategyAtMax(t *testing.T) {
	h := HybridPolicy{PriceStep: testPriceStep, MaxPrice: testMaxPrice, Strategy: strategies.EDF{MinKW: 1.4}}
	answers := []strategies.EVState{
		{ID: 1, DepartureTick: 100, MaxPowerKW: 7.4},
		{ID: 2, DepartureTick: 70, MaxPowerKW: 7.4}, // part en premier
	}

	// sous le prix max : le prix monte
	done, next, _ := h.Decide(60, 0.20, testPSite, answers)
	if done || !approx(next, 0.205) {
		t.Errorf("sous le prix max, l'hybride devrait monter le prix comme le marché, obtenu done=%v prix=%.3f", done, next)
	}

	// au prix max : EDF
	done, _, alloc := h.Decide(60, testMaxPrice, testPSite, answers)
	if !done {
		t.Fatal("au prix max, l'hybride devrait s'arrêter")
	}
	if sumAlloc(alloc) > testPSite+1e-9 {
		t.Errorf("au prix max, la puissance totale ne devrait pas dépasser %.0f kW, obtenu %.2f", testPSite, sumAlloc(alloc))
	}
	if !approx(alloc[2], 7.4) {
		t.Errorf("EDF : la voiture 2 part en premier, elle devrait recevoir 7,4 kW, obtenu %.2f", alloc[2])
	}
}
