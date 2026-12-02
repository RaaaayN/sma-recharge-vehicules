// ============================================================================
// FICHIER : cmd/simulation/main.go
// RÔLE : Point d'entrée du programme exécutable (package main).
//        Initialise le scénario, instancie le monde et lance la simulation.
// IMPORTS : "context", "fmt", "sma/agt", "sma/env".
// ============================================================================
//
// CE QU'IL FAUT CODER ICI :
// 1. Créer le contexte annulable : `ctx, cancel := context.WithCancel(context.Background())`
//    et programmer `defer cancel()` pour arrêter proprement toutes les goroutines à la fin.
// 2. Instancier `monEnv := env.NewEnvironment(...)` et `manager := agt.NewParkingManager(0)`.
// 3. Générer la flotte de véhicules selon le scénario choisi (archétypes :
//    Urgents, Navetteurs réguliers, Flexibles) et les enregistrer dans `monEnv`.
// 4. Créer `simu := NewSimulationMA(monEnv, manager, vehicles)` et lancer `simu.Run(ctx)`.
// 5. Afficher le bilan final (taux de satisfaction SoC, pic de puissance, bilan financier)
//    et exporter les données en CSV pour tracer les courbes en Python.
// ============================================================================

package main

func main() {
	// TODO : tests des agents
}
