// définit la flotte de véhicules :
//   - Session    : une VRAIE session de recharge d'ACN-Data (arrivée, durée, énergie)
//   - Pool       : toutes les vraies sessions propres, rangées par profil
//   - Hypotheses : tout ce qu'ACN ne contient pas (batterie, SoC voulu, alpha beta gamma, parts des profils).
//
// en gros : un véhicule de la flotte = une vraie session tirée au hasard (donnée réelle, sans retouche)
//        + des caractéristiques ajoutées par nous (hypothèses, toutes regroupées dans Hypotheses).
//
// 3 profils: on classe chaque séjour avec son urgence mu = énergie / (puissance max × durée),
// c'est la fraction du séjour qu'il faudrait passer à pleine puissance :
//   Urgent    : séjour < 3 h, ou mu >= 0,40
//   Flexible  : séjour >= 3 h et mu < 0,12
//   Navetteur : tout le reste

package simu

import (
	"fmt"

	"sma/config"
)

type ProfileID int

const (
	Urgent    ProfileID = iota // peu de marge : séjour court ou gros besoin
	Navetteur                  // arrive le matin, reste une journée de travail
	Flexible                   // reste longtemps pour peu d'énergie
)

const NbProfiles = 3

var profileNames = [NbProfiles]string{"Urgent", "Navetteur", "Flexible"}

// String donne le nom du profil (pour affichage)
func (p ProfileID) String() string { return profileNames[p] }

const (
	minSessions = 50   // il faut au moins 50 sessions dans un profil pour y tirer une flotte variée
	shortStayH  = 3.0  // séjour plus court : Urgent
	urgentMu    = 0.40 // mu au-dessus : Urgent
	flexibleMu  = 0.12 // mu en dessous : Flexible
)

// Session est une vraie session de recharge d'ACN-Data, en heure locale du site.
type Session struct {
	ArrivalH      float64 // heure d'arrivée (entre 0 et 24)
	StayH         float64 // durée de branchement (h)
	EnergyKWh     float64 // énergie livrée (kWh)
	DeclaredStayH float64 // durée de séjour annoncée par l'usager en se branchant (h), 0 s'il n'a rien saisi
	User          string  // numéro anonyme de l'usager dans ACN, le même à chaque visite (vide s'il n'est pas connu)
}

// classify range une session dans un profil d'après son urgence,
// P étant la puissance maximale d'une borne du parking.
func classify(s Session) ProfileID {
	mu := s.EnergyKWh / (config.MaxChargerPowerKW * s.StayH)
	if s.StayH < shortStayH || mu >= urgentMu {
		return Urgent
	}
	if mu < flexibleMu {
		return Flexible
	}
	return Navetteur
}

// BatteryClass est une catégorie de voiture (pas dans ACN, c'est une hypothèse)
type BatteryClass struct {
	CapacityKWh float64
	MaxPowerKW  float64 // puissance du chargeur embarqué
	Weight      float64 // part de cette catégorie dans la flotte
}

// Hypotheses regroupe tt ce qu'ACN ne contient pas
// hypothèses de scénarios
type Hypotheses struct {
	Weights   [NbProfiles]float64 // part de chaque profil dans la flotte
	Batteries []BatteryClass      // catégories de voitures
	TargetSoC [2]float64          // SoC voulu au départ : [min, max]
	Alpha     [2]float64          // alpha, peur de la panne: [min, max] (batterie presque vide : le conducteur paie plus)
	Beta      [2]float64          // beta, pression du temps : [min, max] (peu de temps pour charger : il paie plus)
	Gamma     [2]float64          // gamma, part du prix max sous laquelle le prix lui paraît "bon marché" : [min, max]
	MinShare  [NbProfiles]float64 // E_min = MinShare × E_cible : part de l'énergie voulue sous laquelle l'usager ne peut pas repartir
}

// DefaultHypotheses renvoie nos hypothèses par défaut : celles qu'on utilise tant qu'on n'en change
// pas une (pour tester un autre scénario, on modifie une valeur de
// pool.Hyp avant de tirer la flotte).
// alpha beta gamma ont les mêmes fourchettes pour tous les profils
// c'est la vraie session (urgence, niveau de batterie) qui fait la différence entre un Urgent et un Flexible.
func DefaultHypotheses() Hypotheses {
	return Hypotheses{
		Weights: [NbProfiles]float64{0.60, 0.20, 0.20}, // centre-ville : surtout des séjours courts (bureaux : 0.25, 0.50, 0.25)
		Batteries: []BatteryClass{
			{CapacityKWh: 40, MaxPowerKW: 7.4, Weight: 0.30}, // citadines
			{CapacityKWh: 52, MaxPowerKW: 7.4, Weight: 0.30}, // compactes
			{CapacityKWh: 60, MaxPowerKW: 11, Weight: 0.25},  // berlines
			{CapacityKWh: 75, MaxPowerKW: 11, Weight: 0.15},  // SUV
		},
		TargetSoC: [2]float64{0.80, 0.90},
		Alpha:     [2]float64{0.5, 1.5},
		Beta:      [2]float64{0.5, 1.5},
		Gamma:     [2]float64{0.3, 0.7},
		MinShare:  [NbProfiles]float64{0.8, 0.6, 0.4}, // Urgent, Navetteur, Flexible
	}
}

// Pool est le paquet de vraies sessions, rangées par profil, avec les hypothèses à ajouter.
type Pool struct {
	Sessions [NbProfiles][]Session
	Hyp      Hypotheses // modifiable avant Sample pour essayer un autre scénario
}

// NewPool range les sessions dans leur profil
func NewPool(sessions []Session) (*Pool, error) {
	p := &Pool{Hyp: DefaultHypotheses()}
	for _, s := range sessions {
		profile := classify(s)
		p.Sessions[profile] = append(p.Sessions[profile], s)
	}
	for profile, group := range p.Sessions {
		if len(group) < minSessions {
			return nil, fmt.Errorf("profil %s : %d sessions seulement, il en faut au moins %d (période trop courte ? fichier incomplet ?) ; sessions par profil : %d Urgent, %d Navetteur, %d Flexible",
				ProfileID(profile), len(group), minSessions, len(p.Sessions[Urgent]), len(p.Sessions[Navetteur]), len(p.Sessions[Flexible]))
		}
	}
	return p, nil
}

// String affiche le nombre de sessions de chaque profil.
func (p *Pool) String() string {
	s := ""
	for profile := 0; profile < NbProfiles; profile++ {
		s += fmt.Sprintf("  %-9s : %5d sessions\n", ProfileID(profile), len(p.Sessions[profile]))
	}
	return s
}
