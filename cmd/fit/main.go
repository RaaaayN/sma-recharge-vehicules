// Génération du dataset :
// prend les vraies sessions de recharge de ACN-Data puis tire une flotte de véhicules en y ajoutant nos hypothèses (la batterie, le SoC voulu et les alpha beta gamma)

// pour le lancer :
//   go run ./cmd/fit -acn ../acndata_caltech_2019.json   (la 1re fois : crée data/sessions_acn.csv)
//   go run ./cmd/fit                                     (ensuite : relit data/sessions_acn.csv)

package main

import (
	"flag"
	"fmt"
	"log"

	"sma/config"
	"sma/simu"
)

func main() {
	// paramètres de la ligne de commande
	acn := flag.String("acn", "", "export JSON d'ACN-Data (à donner la première fois pour créer le fichier de sessions)")
	sessionsPath := flag.String("sessions", "data/sessions_acn.csv", "fichier des sessions propres")
	csv := flag.String("csv", "data/flotte_acn.csv", "où enregistrer la flotte")
	n := flag.Int("n", config.NbVehicles, "nombre de véhicules à tirer")
	seed := flag.Uint64("seed", config.Seed, "graine : même graine = mêmes véhicules")
	flag.Parse()

	// première fois seulement : on lit l'export d'ACN et on écrit les sessions propres dans un fichier
	if *acn != "" {
		sessions, report, err := simu.LoadACN(*acn)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(report.String())
		if err := simu.WriteSessions(*sessionsPath, sessions); err != nil {
			log.Fatal(err)
		}
		fmt.Println("sessions écrites dans", *sessionsPath)
	}

	// on lit le fichier des sessions propres
	sessions, err := simu.ReadSessions(*sessionsPath)
	if err != nil {
		log.Fatalf("%v\n(pour créer ou recréer ce fichier : go run ./cmd/fit -acn ../fichier_acn.json)", err)
	}

	// on range les sessions par profil
	pool, err := simu.NewPool(sessions)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(pool.String())

	// on tire la flotte : n vraies sessions + nos hypothèses
	fleet := pool.Sample(*n, *seed)
	fmt.Printf("\nflotte tirée : %d véhicules, graine %d\n%s", len(fleet), *seed, simu.FleetSummary(fleet))
	peak, ticksOver := simu.PeakDemandKW(fleet)
	fmt.Printf("pic de demande si personne n'est limité : %.0f kW (le site est plafonné à %.0f kW ; au-dessus pendant %d min)\n",
		peak, config.MaxSitePowerKW, ticksOver*config.TickMinutes)

	// on enregistre la flotte
	if err := simu.WriteCSV(*csv, fleet); err != nil {
		log.Fatal(err)
	}
	fmt.Println("dataset écrit dans", *csv)
}
