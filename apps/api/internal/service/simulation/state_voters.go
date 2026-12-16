package simulation

import (
	"math/rand"
	"strings"
)

// EstimatedStateRegisteredVoters holds realistic INEC-style registered voter counts for all 36 states + FCT.
var EstimatedStateRegisteredVoters = map[string]int{
	"ABIA":        2120808,
	"ADAMAWA":     2196566,
	"AKWA IBOM":   2357418,
	"ANAMBRA":     2656437,
	"BAUCHI":      2749268,
	"BAYELSA":     1056862,
	"BENUE":       2777727,
	"BORNO":       2513281,
	"CROSS RIVER": 1766466,
	"DELTA":       3221697,
	"EBONYI":      1597646,
	"EDO":         2501081,
	"EKITI":       987647,
	"ENUGU":       2112793,
	"FCT":         1570307,
	"FCT - ABUJA": 1570307,
	"ABUJA":       1570307,
	"GOMBE":       1575794,
	"IMO":         2419922,
	"JIGAWA":      2351298,
	"KADUNA":      4335208,
	"KANO":        5921370,
	"KATSINA":     3516719,
	"KEBBI":       2032041,
	"KOGI":        1932654,
	"KWARA":       1695927,
	"LAGOS":       7060195,
	"NASARAWA":    1899244,
	"NIGER":       2698344,
	"OGUN":        2688305,
	"ONDO":        1991344,
	"OSUN":        1954800,
	"OYO":         3276675,
	"PLATEAU":     2789528,
	"RIVERS":      3537190,
	"SOKOTO":      2172056,
	"TARABA":      2022374,
	"YOBE":        1485146,
	"ZAMFARA":     1926870,
}

// LookupStateRegisteredVoters returns the estimated registered voters for a state name (defaulting to 2,000,000 if unknown).
func LookupStateRegisteredVoters(stateName string) int {
	key := strings.ToUpper(strings.TrimSpace(stateName))
	if v, ok := EstimatedStateRegisteredVoters[key]; ok {
		return v
	}
	return 2000000
}

// EstimatePURegisteredVoters scales a PU's registered voters from its state's population weight with natural jitter.
func EstimatePURegisteredVoters(stateName string, statePUCount int, rng *rand.Rand) int32 {
	stateVoters := LookupStateRegisteredVoters(stateName)
	// Average Nigeria PU has ~500 registered voters, weighted slightly by state size.
	avgPerPU := 480
	if statePUCount > 0 {
		estimated := stateVoters / max(statePUCount, 1)
		if estimated >= 250 && estimated <= 1200 {
			avgPerPU = estimated
		}
	}
	// Scale factor from state voter weight so bigger states (Lagos, Kano, Rivers) have fuller PUs.
	weightFactor := float64(stateVoters) / 2500000.0
	if weightFactor < 0.75 {
		weightFactor = 0.75
	} else if weightFactor > 1.45 {
		weightFactor = 1.45
	}

	base := float64(avgPerPU) * weightFactor
	jitter := 0.70 + rng.Float64()*0.65 // 0.70x to 1.35x
	reg := int32(base * jitter)
	if reg < 180 {
		reg = 180
	}
	return reg
}
