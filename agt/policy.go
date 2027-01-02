// ============================================================================
// FICHIER : agt/policy.go
// RÔLE : Définit les politiques de recharge interchangeables (design pattern Strategy).
//        Le ParkingManager garde la mécanique (messages, goroutines) et délègue
//        à la politique choisie : le prix de départ, la question posée aux voitures
//        et la décision finale.
// IMPORTS : "math", "sma/strategies".
// ============================================================================
//
// CE QUI EST CODÉ ICI :
// 1. Interface ChargingPolicy
// 2. MarketPolicy     : tâtonnement walrasien (logique déplacée ici)
// 3. FixedPricePolicy : prix fixe + une stratégie de répartition (FCFS, EDF, LLF...)
// 4. HybridPolicy     : marché, puis une stratégie de répartition si le prix max est atteint
// ============================================================================

package agt

import (
	"math"
	"sma/strategies"
)

type ChargingPolicy interface {
	Name() string                         // nom de la politique (pour l'affichage pour savoir quelle stratégie est appelée)
	Question() MessageType                // type de question posée aux véhicules (ProposePrice pour méthode pricing ou AskNeed pour répartition de puissance)
	FirstPrice(basePrice float64) float64 // prix initial proposé aux véhicules au premier tour
	// Appelé quand toutes les voitures ont répondu
	Decide(tick int, price, pSiteKW float64, answers []strategies.EVState) (done bool, nextPrice float64, alloc map[int]float64) // done = false -> on refait un tour de marché
}

// stratégie du pricing :  on monte le prix tant que la demande totale dépasse la puissance maxi du site
// les voitures répondent selon leur WTP
type MarketPolicy struct {
	PriceStep float64 // pas de variation du prix à chaque tour de marché
	MaxPrice  float64 // prix max au-delà duquel on arrête le marché
}

func (m MarketPolicy) Name() string {
	return "Pricing (tâtonnement walrasien)"
}

func (m MarketPolicy) Question() MessageType {
	return ProposePrice
}

func (m MarketPolicy) FirstPrice(base float64) float64 {
	return base
}

func (m MarketPolicy) Decide(tick int, price, pSiteKW float64, answers []strategies.EVState) (done bool, nextPrice float64, alloc map[int]float64) {
	total := 0.0
	alloc = make(map[int]float64)
	// calcul de la demande totale et allocation à chaque voiture dans la map alloc
	for _, a := range answers {
		total += a.MaxPowerKW
		alloc[a.ID] = a.MaxPowerKW
	}

	// cas où la demande tient dans la puissance du site : chacun reçoit ce qu'il demande
	if total <= pSiteKW {
		return true, price, alloc
	}

	// cas où le prix max est atteint mais la demande dépasse encore P_site : on réduit toutes les demandes du même pourcentage pour respecter la puissance du site
	if price >= m.MaxPrice {
		ratio := pSiteKW / total
		for id := range alloc {
			alloc[id] *= ratio
		}
		return true, price, alloc
	}

	// sinon on continue le marché en augmentant le prix d'un step
	return false, math.Min(m.MaxPrice, price+m.PriceStep), nil
}

// startégie du prix fixe : on fixe un prix et on demande aux voitures combien de puissance elles veulent pour atteindre leur objectif de charge
// le manager alloue ensuite la puissance disponible selon une des stratégie de répartition de puissance (FCFS, EDF, LLF...)
type FixedPricePolicy struct {
	Price    float64                  // prix fixe proposé aux véhicules
	Strategy strategies.PowerStrategy // faut choisir une des strats
}

func (f FixedPricePolicy) Name() string {
	return "Prix fixe + " + f.Strategy.Name()
}

func (f FixedPricePolicy) Question() MessageType {
	return AskNeed
}

func (f FixedPricePolicy) FirstPrice(base float64) float64 {
	return f.Price
}

func (f FixedPricePolicy) Decide(tick int, price, pSiteKW float64, answers []strategies.EVState) (done bool, nextPrice float64, alloc map[int]float64) {
	return true, price, f.Strategy.Allocate(tick, pSiteKW, answers) // on alloue la puissance selon la stratégie choisie
}

// stratégie hybride : on commence par un marché walrasien, puis si le prix max est atteint on applique une stratégie de répartition de puissance
type HybridPolicy struct {
	PriceStep float64 // mêmes variables que pour le marché walrasien
	MaxPrice  float64
	Strategy  strategies.PowerStrategy // utilisée seulement au prix max
}

func (h HybridPolicy) Name() string {
	return "Hybride : marché, puis " + h.Strategy.Name() + " au prix max"
}

func (h HybridPolicy) Question() MessageType {
	return ProposePrice
}

func (h HybridPolicy) FirstPrice(base float64) float64 {
	return base
}

func (h HybridPolicy) Decide(tick int, price, pSiteKW float64, answers []strategies.EVState) (bool, float64, map[int]float64) {
	// demande totale au prix proposé
	total := 0.0
	for _, a := range answers {
		total += a.MaxPowerKW
	}

	// cas 1 : la demande tient sous P_site -> chacun reçoit ce qu'il demande (comme le marché)
	if total <= pSiteKW {
		alloc := make(map[int]float64)
		for _, a := range answers {
			alloc[a.ID] = a.MaxPowerKW
		}
		return true, price, alloc
	}

	// cas 2 : prix max atteint mais demande encore trop forte -> la stratégie tranche
	if price >= h.MaxPrice {
		return true, price, h.Strategy.Allocate(tick, pSiteKW, answers)
	}

	// cas 3 : le prix peut encore monter -> nouveau tour de marché
	return false, math.Min(h.MaxPrice, price+h.PriceStep), nil
}
