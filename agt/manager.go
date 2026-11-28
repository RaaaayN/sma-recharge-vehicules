// ============================================================================
// FICHIER : agt/manager.go
// RÔLE : Agent coordinateur du marché électrique du parking (Market Maker).
//        Fixe le prix dynamique p*(t) par tâtonnement walrasien pour maintenir
//        la puissance totale sous MaxSitePowerKW (60 kW) sans lire les données
//        privées des véhicules.
// IMPORTS : "context", "math", "sma/config".
// ============================================================================
//
// CE QU'IL FAUT CODER ICI :
// 1. Struct ParkingManager :
//    - ID int
//    - MaxSitePowerKW, PriceStep, MaxPriceCap float64
//
// 2. Constructeur NewParkingManager(id int) *ParkingManager
//
// 3. Méthode Negotiate(ctx context.Context, tick int, basePrice float64, pluggedVehicles []*Vehicle) (float64, map[int]float64) :
//    - Initialise price = basePrice.
//    - Boucle de tâtonnement :
//      a. Crée un channel retour bufferisé : replyCh := make(chan Message, len(pluggedVehicles))
//      b. Diffuse ProposePrice (avec price et replyCh) dans v.Cin de chaque véhicule branché.
//      c. Collecte les len(pluggedVehicles) réponses PowerRequest et somme totalRequestedKW.
//      d. Si totalRequestedKW <= MaxSitePowerKW ou price >= MaxPriceCap -> sort de la boucle.
//      e. Sinon (congestion) -> price += PriceStep et recommence un tour.
//    - Renvoie le prix d'équilibre final et la map[vehicleID]puissanceKW.
// ============================================================================

package agt

type ParkingManager struct{
	ID int 
	MaxSitePowerKW float64
	PriceStep float64

}
