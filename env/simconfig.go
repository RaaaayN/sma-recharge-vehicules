package env

type SimConfig struct {
	Seed           int64
	Strategy       string
	Ticks          int
	MinutesPerTick int
	Vehicles       []VehicleConfig
}

type VehicleConfig struct {
	ID           int
	Arrival      int // tick
	Departure    int // tick
	EnergyNeeded float64
	MaxPower     float64
}