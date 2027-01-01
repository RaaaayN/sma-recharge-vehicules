// Interface web de la simulation.
// À lancer depuis la racine du dépôt : go run ./cmd/gui   (ou : make gui)
// Aucune simulation ne tourne au démarrage : tout se choisit dans le navigateur.
//
//	GET  /api/defaults : réglages par défaut (config, profils, hypothèses)
//	POST /api/fleet    : FleetParams -> fiches des véhicules
//	POST /api/simulate : SimParams   -> journée complète et statistiques
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
)

const maxBody = 4 << 20 // 4 Mo, largement assez pour 500 véhicules

// post lit le JSON reçu, appelle f et renvoie son résultat, ou son erreur pour l'afficher dans la page
func post[In, Out any](f func(In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in In
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&in); err != nil {
			http.Error(w, "requête illisible : "+err.Error(), http.StatusBadRequest)
			return
		}
		out, err := f(in)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, out)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println(err)
	}
}

func main() {
	port := flag.String("port", "8080", "port du serveur")
	flag.Parse()

	http.Handle("GET /", http.FileServer(http.Dir("web")))
	http.HandleFunc("GET /api/defaults", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"Fleet": defaultFleet(), "Sim": defaultSim()})
	})
	http.HandleFunc("POST /api/fleet", post(drawFleet))
	http.HandleFunc("POST /api/simulate", post(simulate))

	log.Println("Interface prête : http://localhost:" + *port)
	log.Fatal(http.ListenAndServe("localhost:"+*port, nil))
}
