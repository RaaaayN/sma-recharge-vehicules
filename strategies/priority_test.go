package strategies

import (
	"math"
	"testing"
)

// tick en heures
const tickHours = 10.0 / 60.0

// on suppose qu'il est 10h (et ça correspond donc au tick 60), c'est totalement arbitraire
const now = 60

// puissance du parking dans l'état de l'art de ACN-Data : 10 kW
const pSite = 10.0

// puissance minimale d'une borne AC
const minKW = 1.4

// exemple de référence (on cherche à obtenir les mêmes résultats avec nos fonctions stratégies)
func exampleABC() []EVState {
	return []EVState{
		{ID: 1, ArrivalTick: 48, DepartureTick: 108, EnergyNeedKWh: 15, MaxPowerKW: 7.4, SoC: 0.6}, // A
		{ID: 2, ArrivalTick: 54, DepartureTick: 66, EnergyNeedKWh: 6, MaxPowerKW: 7.4, SoC: 0.3},   // B
		{ID: 3, ArrivalTick: 57, DepartureTick: 63, EnergyNeedKWh: 1, MaxPowerKW: 7.4, SoC: 0.9},   // C
	}
}

// compare nos résultats avec ceux qui sont attendus et vérifie que la puissance du site n'est jamais dépassée
func checkAllocation(t *testing.T, alloc Allocation, expectedA, expectedB, expectedC float64) {
	t.Helper()
	expected := map[int]float64{1: expectedA, 2: expectedB, 3: expectedC}
	names := map[int]string{1: "A", 2: "B", 3: "C"}
	for id, want := range expected {
		if math.Abs(alloc[id]-want) > 1e-9 {
			t.Errorf("véhicule %s : attendu %.2f kW, obtenu %.2f kW", names[id], want, alloc[id])
		}
	}
	if alloc.Total() > pSite+1e-9 {
		t.Errorf("puissance du site dépassée : %.2f kW > %.2f kW", alloc.Total(), pSite)
	}
}

// dans un premier temps, on teste les stratégies brutes, sans minimum de puissance qui est distribué avant de compléter les véhicules dans l'ordre de priorité

func TestFCFS(t *testing.T) {
	checkAllocation(t, FCFS{}.Allocate(now, pSite, exampleABC()), 7.4, 2.6, 0)
}

func TestEDF(t *testing.T) {
	checkAllocation(t, EDF{}.Allocate(now, pSite, exampleABC()), 0, 2.6, 7.4)
}

func TestLLF(t *testing.T) {
	checkAllocation(t, LLF{TickHours: tickHours}.Allocate(now, pSite, exampleABC()), 0, 7.4, 2.6)
}

func TestLowestSoCFirst(t *testing.T) {
	checkAllocation(t, LowestSoCFirst{}.Allocate(now, pSite, exampleABC()), 2.6, 7.4, 0)
}

func TestLaxity(t *testing.T) {
	b := exampleABC()[1]
	if lax := Laxity(b, now, tickHours); math.Abs(lax-(1-6/7.4)) > 1e-9 {
		t.Errorf("laxité de B : attendu %.3f h, obtenu %.3f h", 1-6/7.4, lax)
	}
}

// ensuite, on teste les stratégies avec le minimum de puissance qui est distribué avant de compléter les véhicules dans l'ordre de priorité

func TestFCFSWithMinimum(t *testing.T) {
	// 1,4 kW chacun (reste 5,8 kW) puis on complète dans l'ordre FCFS A, B, C : A reçoit 5,8 kW supplémentaires
	checkAllocation(t, FCFS{MinKW: minKW}.Allocate(now, pSite, exampleABC()), 7.2, 1.4, 1.4)
}

func TestLLFWithMinimum(t *testing.T) {
	// 1,4 kW chacun (reste 5,8 kW) puis on complète dans l'ordre LLF B, C, A : B reçoit 5,8 kW supplémentaires
	checkAllocation(t, LLF{TickHours: tickHours, MinKW: minKW}.Allocate(now, pSite, exampleABC()), 1.4, 7.2, 1.4)
}

func TestNeverBelowMinimum(t *testing.T) {
	// on vérifie que la puissance reçue par un véhicule n'est jamais inférieure au minimum d'une borne (1,4 kW) si le véhicule reçoit quelque chose
	alloc := FCFS{MinKW: minKW}.Allocate(now, 3, exampleABC())
	for id, p := range alloc {
		if p > 1e-9 && p < minKW-1e-9 {
			t.Errorf("véhicule %d : %.2f kW, entre 0 et le minimum de %.1f kW", id, p, minKW)
		}
	}
	if alloc.Total() > 3+1e-9 {
		t.Errorf("puissance du site dépassée : %.2f kW > 3 kW", alloc.Total())
	}
}

// strat de partage équitable

func TestEqualShare(t *testing.T) {
	// 10 kW pour 3 véhicules : 3,33 kW chacun
	checkAllocation(t, EqualShare{}.Allocate(now, pSite, exampleABC()), 10.0/3, 10.0/3, 10.0/3)
}

func TestEqualShareRedistribution(t *testing.T) {
	// A ne peut prendre que 2 kW : les 1,33 kW qu'il laisse sont redonnés à B et C
	evs := exampleABC()
	evs[0].MaxPowerKW = 2
	checkAllocation(t, EqualShare{}.Allocate(now, pSite, evs), 2, 4, 4)
}

func TestEqualShareEnoughPower(t *testing.T) {
	// 30 kW pour 3 véhicules : chacun reçoit son maximum (7,4 kW)
	alloc := EqualShare{}.Allocate(now, 30, exampleABC())
	for id, p := range alloc {
		if math.Abs(p-7.4) > 1e-9 {
			t.Errorf("véhicule %d : attendu 7.4 kW, obtenu %.2f kW", id, p)
		}
	}
}
