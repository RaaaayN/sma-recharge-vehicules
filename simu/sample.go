// Fabrique la flotte de véhicules : Sample tire n vraies sessions et y ajoute les hypothèses
//(même graine = mêmes véhicules), BuildFleet les transforme en agents, WriteCSV et
//FleetSummary écrivent et résument le dataset, PeakDemandKW mesure si la flotte dépasse la puissance du site.

package simu

import (
	"fmt"
	"math"
	"math/rand/v2"

	"sma/agt"
	"sma/config"
)

const (
	ticksPerDay = 24 * 60 / config.TickMinutes // 144 ticks de 10 min dans une journée
	minSoC      = 0.05                         // SoC minimal à l'arrivée
)

// VehicleSpec décrit un véhicule tiré au sort (des données, pas encore un agent).
type VehicleSpec struct {
	ID          int
	Profile     ProfileID
	ArrivalTick int
	DepartTick  int
	PlannedTick int // départ annoncé dans ACN (égal à DepartTick si l'usager n'a rien saisi)
	CapacityKWh float64
	MaxPowerKW  float64
	SoCArrival  float64
	SoCTarget   float64
	Alpha       float64
	Beta        float64
	Gamma       float64

	// pour les métriques de satisfaction
	MinKWh       float64 // E_min : énergie minimale pour repartir
	BudgetEurKWh float64 // prix moyen jugé acceptable (€/kWh)
	WWait        float64 // poids de la pénalité d'attente
	WCost        float64 // poids de la pénalité de coût
	WDepart      float64 // poids de la pénalité de départ décalé
}

// EnergyNeedKWh est l'énergie à recharger entre l'arrivée et la cible
func (s VehicleSpec) EnergyNeedKWh() float64 { return s.CapacityKWh * (s.SoCTarget - s.SoCArrival) }

// pick est une session tirée au sort, avec le profil dans lequel on l'a piochée
type pick struct {
	profile ProfileID
	session Session
}

// Sample tire n véhicules
// chacun a une vraie session (arrivée, durée, énergie) à laquelle on ajoute une batterie, un SoC voulu et alpha beta gamma
// Les 3 profils sont toujours tous présents, dans les proportions des hypothèses
// (avec n = 30 : 8 Urgents, 15 Navetteurs, 7 Flexibles).
func (p *Pool) Sample(n int, seed uint64) []VehicleSpec {
	rng := rand.New(rand.NewPCG(seed, seed))
	h := p.Hyp

	// dans chaque profil, on tire des sessions au hasard, sans remise (jamais deux fois la même session).
	// sauf si on demande plus de véhicules d'un profil qu'il n'a de sessions
	var picks []pick
	for profile, count := range h.countPerProfile(n) {
		sessions := p.Sessions[profile]
		order := rng.Perm(len(sessions)) // les sessions dans un ordre aléatoire : on prend les premières
		for k := 0; k < count; k++ {
			picks = append(picks, pick{ProfileID(profile), sessions[order[k%len(order)]]})
		}
	}
	rng.Shuffle(len(picks), func(i, j int) { picks[i], picks[j] = picks[j], picks[i] })
	return h.complete(picks, rng)
}

// complete transforme des sessions en véhicules, en y ajoutant nos hypothèses
func (h Hypotheses) complete(picks []pick, rng *rand.Rand) []VehicleSpec {
	n := len(picks)

	// on complète chaque session avec les hypothèses
	specs := make([]VehicleSpec, 0, n)
	for i, pk := range picks {
		s := pk.session

		// créneau : celui de la vraie session, arrondi au pas de 10 minutes
		arrival := min(int(s.ArrivalH*60/config.TickMinutes), ticksPerDay-2)
		stay := max(1, int(math.Round(s.StayH*60/config.TickMinutes)))
		depart := min(arrival+stay, ticksPerDay-1) // la simulation s'arrête à minuit

		// départ annoncé, entre l'arrivée et minuit
		planned := depart
		if s.DeclaredStayH > 0 {
			planned = min(arrival+max(1, int(math.Round(s.DeclaredStayH*60/config.TickMinutes))), ticksPerDay-1)
		}

		// voiture : SoC voulu, puis une batterie assez grande pour avoir reçu l'énergie de la session
		target := uniform(h.TargetSoC, rng.Float64())
		battery, energy := h.chooseBattery(s.EnergyKWh, target, rng)

		specs = append(specs, VehicleSpec{
			ID:          i + 1,
			Profile:     pk.profile,
			ArrivalTick: arrival,
			DepartTick:  depart,
			PlannedTick: planned,
			CapacityKWh: battery.CapacityKWh,
			MaxPowerKW:  battery.MaxPowerKW,
			SoCArrival:  target - energy/battery.CapacityKWh, // le seul chiffre déduit: ce qu'il restait avant de charger
			SoCTarget:   target,
			Alpha:       uniform(h.Alpha, rng.Float64()),
			Beta:        uniform(h.Beta, rng.Float64()),
			Gamma:       uniform(h.Gamma, rng.Float64()),
		})

		// E_min, budget et poids de satisfaction, tirés dans le tableau Profiles
		spec := &specs[len(specs)-1]  // on modifie le dernier élément du slice
		prefs := Profiles[pk.profile] // même ordre que ProfileID : urgent, navetteur, flexible
		spec.MinKWh = h.MinShare[pk.profile] * spec.EnergyNeedKWh()
		spec.BudgetEurKWh = prefs.BudgetEurKWh.draw(rng)
		spec.WWait = prefs.WWait.draw(rng)
		spec.WCost = prefs.WCost.draw(rng)
		spec.WDepart = prefs.WDepart.draw(rng)
	}
	return specs
}

// countPerProfile répartit n véhicules entre les profils selon leurs poids. On arrondit vers le bas,
// puis les véhicules restants vont aux profils qui avaient la plus grosse partie décimale :
// le total fait toujours exactement n.
func (h Hypotheses) countPerProfile(n int) [NbProfiles]int {
	totalWeight := 0.0
	for _, w := range h.Weights {
		totalWeight += w
	}
	var counts [NbProfiles]int
	var exact [NbProfiles]float64
	assigned := 0
	for p, w := range h.Weights {
		exact[p] = float64(n) * w / totalWeight
		counts[p] = int(exact[p])
		assigned += counts[p]
	}
	for assigned < n {
		best := 0
		for p := range counts {
			if exact[p]-float64(counts[p]) > exact[best]-float64(counts[best]) {
				best = p
			}
		}
		counts[best]++
		assigned++
	}
	return counts
}

// chooseBattery tire une catégorie de batterie parmi celles qui sont assez grandes pour avoir reçu
// cette énergie sans descendre sous minSoC.
// Si aucune ne convient (avec les hypothèses par défaut : session de plus de 56 à 64 kWh selon le SoC
// voulu, très rare), on prend la plus grande et on plafonne l'énergie à ce qu'elle peut recevoir.
// Renvoie la batterie et l'énergie retenue.
func (h Hypotheses) chooseBattery(energyKWh, target float64, rng *rand.Rand) (BatteryClass, float64) {
	var fitting []BatteryClass
	biggest := h.Batteries[0]
	for _, b := range h.Batteries {
		if b.CapacityKWh*(target-minSoC) >= energyKWh {
			fitting = append(fitting, b)
		}
		if b.CapacityKWh > biggest.CapacityKWh {
			biggest = b
		}
	}
	if len(fitting) == 0 {
		return biggest, biggest.CapacityKWh * (target - minSoC)
	}
	return pickWeighted(fitting, rng), energyKWh
}

// pickWeighted tire une catégorie de batterie selon les poids des catégories.
func pickWeighted(classes []BatteryClass, rng *rand.Rand) BatteryClass {
	total := 0.0
	for _, b := range classes {
		total += b.Weight
	}
	x := rng.Float64() * total
	for _, b := range classes {
		x -= b.Weight
		if x < 0 {
			return b
		}
	}
	return classes[len(classes)-1]
}

// uniform renvoie la valeur située à la fraction u (entre 0 et 1) de l'intervalle [min, max].
func uniform(bounds [2]float64, u float64) float64 { return bounds[0] + (bounds[1]-bounds[0])*u }

// BuildFleet transforme les fiches en agents véhicules, prêts à être lancés dans la simulation.
// Avec acnDeparture, les usagers annoncent le départ saisi dans ACN
func BuildFleet(specs []VehicleSpec, acnDeparture bool, e agt.VehicleEnv) []*agt.Vehicle {
	vehicles := make([]*agt.Vehicle, len(specs))
	for i, s := range specs {
		vehicles[i] = agt.NewVehicle(s.ID, s.CapacityKWh, s.MaxPowerKW, s.SoCArrival, s.SoCTarget,
			s.ArrivalTick, s.DepartTick, s.Alpha, s.Beta, s.Gamma, e)
		if acnDeparture {
			vehicles[i].DeclaredDepartTick = s.PlannedTick
		}
		vehicles[i].Profile = s.Profile.String()
		vehicles[i].MinKWh = s.MinKWh
		vehicles[i].BudgetEurKWh = s.BudgetEurKWh
		vehicles[i].WWait, vehicles[i].WCost, vehicles[i].WDepart = s.WWait, s.WCost, s.WDepart
	}
	return vehicles
}

// WriteCSV écrit le dataset de véhicules (une ligne par véhicule).
func WriteCSV(path string, specs []VehicleSpec) error {
	text := "id,profil,arrivee_tick,depart_tick,arrivee_h,depart_h,capacite_kwh,puissance_max_kw,soc_arrivee,soc_cible,energie_kwh,alpha,beta,gamma,emin_kwh,budget_eur_kwh,w_attente,w_cout,w_depart,depart_prevu_tick,depart_prevu_h\n"
	for _, s := range specs {
		text += fmt.Sprintf("%d,%s,%d,%d,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%d,%.3f\n",
			s.ID, s.Profile, s.ArrivalTick, s.DepartTick, tickToHour(s.ArrivalTick), tickToHour(s.DepartTick),
			s.CapacityKWh, s.MaxPowerKW, s.SoCArrival, s.SoCTarget, s.EnergyNeedKWh(), s.Alpha, s.Beta, s.Gamma,
			s.MinKWh, s.BudgetEurKWh, s.WWait, s.WCost, s.WDepart, s.PlannedTick, tickToHour(s.PlannedTick))
	}
	return writeFile(path, text)
}

// FleetSummary affiche, par profil, les moyennes de la flotte tirée.
func FleetSummary(specs []VehicleSpec) string {
	text := fmt.Sprintf("%-10s %4s %10s %10s %10s %12s\n", "profil", "n", "arrivée(h)", "séjour(h)", "besoin kWh", "SoC arrivée")
	for p := 0; p < NbProfiles; p++ {
		n := 0
		var arrival, stay, energy, soc float64
		for _, s := range specs {
			if s.Profile == ProfileID(p) {
				n++
				arrival += tickToHour(s.ArrivalTick)
				stay += tickToHour(s.DepartTick - s.ArrivalTick)
				energy += s.EnergyNeedKWh()
				soc += s.SoCArrival
			}
		}
		if n == 0 {
			text += fmt.Sprintf("%-10s %4d\n", ProfileID(p), 0)
			continue
		}
		k := float64(n)
		text += fmt.Sprintf("%-10s %4d %10.1f %10.1f %10.1f %11.0f%%\n", ProfileID(p), n, arrival/k, stay/k, energy/k, 100*soc/k)
	}
	return text
}

// PeakDemandKW renvoie le pic de puissance que la flotte demanderait si personne n'était limité
// (chaque véhicule présent charge à fond tant qu'il lui manque de l'énergie), et le nombre de ticks
// pendant lesquels cette demande dépasse la puissance du site.
func PeakDemandKW(specs []VehicleSpec) (peakKW float64, ticksOver int) {
	dtHours := float64(config.TickMinutes) / 60
	missing := make([]float64, len(specs))
	for i, s := range specs {
		missing[i] = s.EnergyNeedKWh()
	}
	for tick := 0; tick < ticksPerDay; tick++ {
		demand := 0.0
		for i, s := range specs {
			if tick >= s.ArrivalTick && tick < s.DepartTick && missing[i] > 1e-9 {
				power := min(s.MaxPowerKW, config.MaxChargerPowerKW, missing[i]/dtHours)
				missing[i] -= power * dtHours
				demand += power
			}
		}
		peakKW = max(peakKW, demand)
		if demand > config.MaxSitePowerKW {
			ticksOver++
		}
	}
	return peakKW, ticksOver
}

// tickToHour convertit un numéro de tick en heures.
func tickToHour(tick int) float64 { return float64(tick) * config.TickMinutes / 60 }
