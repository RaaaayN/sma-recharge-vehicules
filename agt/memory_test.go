package agt

import (
	"testing"

	"sma/strategies"
)

// Un usager part à 100 mais annonce 88 (2 h plus tôt) : le manager le croit le premier jour mais pas les suivants
func TestMemoryLiar(t *testing.T) {
	liar := strategies.EVState{ID: 1, DepartureTick: 88}
	for _, test := range []struct {
		punish bool
		want   int
	}{
		{false, 100},         // corrige : il retrouve le vrai départ
		{true, midnightTick}, // punit : il le fait passer en dernier
	} {
		m := NewMemory(test.punish)
		if got := m.Believe(liar); got != 88 {
			t.Errorf("punit=%v, première visite : départ cru %d, attendu 88", test.punish, got)
		}
		m.Learn(1, 88, 100)
		if got := m.Believe(liar); got != test.want {
			t.Errorf("punit=%v, deuxième visite : départ cru %d, attendu %d", test.punish, got, test.want)
		}
		if got := m.Believe(strategies.EVState{ID: 2, DepartureTick: 88}); got != 88 {
			t.Errorf("punit=%v : le mensonge de la voiture 1 ne doit rien changer pour la voiture 2 (départ cru %d)", test.punish, got)
		}
	}
}

// S'il redevient honnête, la confiance revient peu à peu et le retard retenu est divisé par 2 à chaque visite
func TestMemoryForgives(t *testing.T) {
	m := NewMemory(false)
	m.Learn(1, 88, 100)
	for _, want := range []int{106, 103} {
		m.Learn(1, 100, 100)
		if got := m.Believe(strategies.EVState{ID: 1, DepartureTick: 100}); got != want {
			t.Errorf("départ cru %d, attendu %d", got, want)
		}
	}
}

// Teste que le manager remplace bien l'heure annoncée par celle qu'il croit quand la voiture lui répond
func TestManagerUsesMemory(t *testing.T) {
	pm := NewParkingManager(0, nil, 1, nil)
	pm.Memory = NewMemory(false)
	pm.Memory.Learn(1, 88, 100)
	pm.Percept(Message{Type: PowerRequest, From: 1, EV: strategies.EVState{DepartureTick: 88}})
	if got := pm.answers[0].DepartureTick; got != 100 {
		t.Errorf("départ retenu par le manager %d, attendu 100", got)
	}
}
