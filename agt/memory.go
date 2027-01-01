// Mémoire du manager d'un jour à l'autre : pour chaque voiture, il retient de combien elle part d'habitude après l'heure annoncée
// soit il corrige (il ajoute ce retard à l'heure annoncée), soit il punit (si le retard > 30min, la voiture passe après les autres)

package agt

import (
	"math"

	"sma/config"
	"sma/strategies"
)

const (
	midnightTick  = 24 * 60 / config.TickMinutes // fin de la journée
	toleranceTick = 30 / config.TickMinutes      // retard habituel accepté sans punition
)

// Memory contient ce que le manager a retenu des jours précédents
type Memory struct {
	Punish bool            // si true, il punit, si false il corrige
	delay  map[int]float64 // retard habituel de chaque voiture en ticks (négatif si elle part en avance)
}

func NewMemory(punish bool) *Memory {
	return &Memory{Punish: punish, delay: make(map[int]float64)}
}

// Believe renvoie l'heure de départ que le manager croit, à partir de celle que la voiture annonce
func (m *Memory) Believe(ev strategies.EVState) int {
	delay := m.delay[ev.ID] // 0 si la voiture n'est jamais venue : le manager la croit

	if m.Punish {
		if delay > toleranceTick {
			return midnightTick // comme si elle restait jusqu'à minuit (du coup EDF et LLF la servent après les autres voitures)
		}
		return ev.DepartureTick
	}
	return ev.DepartureTick + int(math.Round(delay))
}

// Learn retient le retard du jour qui est égal à l' heure de sortie comparée à l'heure annoncée
func (m *Memory) Learn(id, declaredTick, departTick int) {
	delay := float64(departTick - declaredTick)
	if known, ok := m.delay[id]; ok {
		delay = (known + delay) / 2 // moyenne avec ce qu'il savait : les dernières visites comptent plus
	}
	m.delay[id] = delay
}
