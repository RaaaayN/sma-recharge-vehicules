package stats

type Departure struct {
	ReceivedKWh, MinKWh, TargetKWh float64
	WaitTicks, StayTicks           int
	Paid, Budget                   float64
	DepartShiftTicks               int
	WWait, WCost, WDepart          float64 // poids selon le profil (à posteriori du rechargement)
}

type Summary struct {
	TargetRate   float64
	CriticalRate float64
	MeanScore    float64
	P10Score     float64
	Jain         float64
}
