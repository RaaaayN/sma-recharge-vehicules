package simu

import (
	"fmt"

	"sma/agt"
	"sma/config"
	"sma/strategies"
)

// ChoosePolicy : choisit une politique de recharge à partir de son nom (flag -policy).
func ChoosePolicy(name string) (agt.ChargingPolicy, error) {
	price := config.FixedPriceEurKWh
	minKW := 1.4
	tickHours := float64(config.TickMinutes) / 60.0

	switch name {
	case "market": // pricing
		return agt.MarketPolicy{PriceStep: config.PriceStep, MaxPrice: config.MaxPriceMarket}, nil
	case "fcfs": // prix fixe + premier arrivé premier servi
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.FCFS{MinKW: minKW}}, nil
	case "edf": // prix fixe + départ le plus proche d'abord
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.EDF{MinKW: minKW}}, nil
	case "llf": // prix fixe + plus petite laxité d'abord
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.LLF{TickHours: tickHours, MinKW: minKW}}, nil
	case "lowsoc": // prix fixe + batterie la plus vide d'abord
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.LowestSoCFirst{MinKW: minKW}}, nil
	case "equal": // prix fixe + partage équitable
		return agt.FixedPricePolicy{Price: price, Strategy: strategies.EqualShare{}}, nil
	}
	return nil, fmt.Errorf("politique inconnue : %q", name)
}