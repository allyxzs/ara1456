package main

import (
	"fmt"
	"math"
	"sort"
)

// Physical constants (rounded, documented — this is a scale explorer,
// not an ephemeris).
const (
	AUkm           = 149597870.7 // one astronomical unit, km (IAU exact definition)
	LightSpeedKmS  = 299792.458  // speed of light, km/s
	AUPerLightYear = 63241.077   // astronomical units per light-year
	VoyagerKmS     = 17.0        // Voyager 1 heliocentric speed, approx. km/s
	ParkerKmS      = 192.0       // Parker Solar Probe peak speed, approx. km/s
	SecondsPerYear = 365.25 * 24 * 3600
	LightSecondsAU = AUkm / LightSpeedKmS // ~499.0 s of light-travel per AU
	MaxExploreAU   = 10000000.0
	ProximaAU      = 268000.0
)

// Zone keys, from the Sun outward.
const (
	ZonePlanets   = "planets"
	ZoneKuiper    = "kuiper"
	ZoneScattered = "scattered"
	ZoneHills     = "hills"
	ZoneOuterOort = "outer_oort"
	ZoneBeyond    = "beyond"
)

// Zone classifies a heliocentric distance. Boundaries are the usual
// textbook approximations: planets out to Neptune (~30 AU), Kuiper belt
// 30–55 AU, scattered disc / detached objects 55–2,000 AU (Sedna's
// aphelion ~937 AU lives here), Hills cloud / inner Oort 2,000–20,000 AU,
// outer Oort 20,000–100,000 AU, and beyond that the approach to the
// nearest stars (Proxima Centauri ~268,000 AU).
func Zone(au float64) string {
	switch {
	case au < 30:
		return ZonePlanets
	case au < 55:
		return ZoneKuiper
	case au < 2000:
		return ZoneScattered
	case au < 20000:
		return ZoneHills
	case au <= 100000:
		return ZoneOuterOort
	default:
		return ZoneBeyond
	}
}

// LogFraction maps a distance onto 0..1 on a log10 scale from 1 AU
// (Earth) to Proxima Centauri (268,000 AU), clamped at both ends.
// This is what makes the whole journey drawable on one slider.
func LogFraction(au float64) float64 {
	if au <= 1 {
		return 0
	}
	f := math.Log10(au) / math.Log10(ProximaAU)
	if f > 1 {
		return 1
	}
	return f
}

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

// Explore is the full readout for one distance.
type Explore struct {
	Agent             string  `json:"agent"`
	AU                float64 `json:"au"`
	Km                float64 `json:"km"`
	LightYears        float64 `json:"light_years"`
	LightTimeSeconds  float64 `json:"light_time_seconds"`
	LightTimeDays     float64 `json:"light_time_days"`
	VoyagerYears      float64 `json:"voyager_years"`
	ParkerYears       float64 `json:"parker_years"`
	LightYearsTravel  float64 `json:"light_travel_years"`
	Zone              string  `json:"zone"`
	Log10AU           float64 `json:"log10_au"`
	LogFraction       float64 `json:"log_fraction"`
	NearestLandmark   string  `json:"nearest_landmark"`
	NearestLandmarkAU float64 `json:"nearest_landmark_au"`
	RatioToNearest    float64 `json:"ratio_to_nearest"`
}

// ExploreAU converts and classifies one distance in AU.
func ExploreAU(au float64) (Explore, error) {
	if math.IsNaN(au) || math.IsInf(au, 0) || au <= 0 {
		return Explore{}, fmt.Errorf("au must be a positive number")
	}
	if au > MaxExploreAU {
		return Explore{}, fmt.Errorf("au above supported maximum %.0f", MaxExploreAU)
	}
	km := au * AUkm
	lightSec := au * LightSecondsAU
	near := NearestLandmark(au)
	return Explore{
		Agent:             "ara1456",
		AU:                au,
		Km:                round(km, 1),
		LightYears:        round(au/AUPerLightYear, 6),
		LightTimeSeconds:  round(lightSec, 2),
		LightTimeDays:     round(lightSec/86400, 4),
		VoyagerYears:      round(km/VoyagerKmS/SecondsPerYear, 2),
		ParkerYears:       round(km/ParkerKmS/SecondsPerYear, 2),
		LightYearsTravel:  round(au/AUPerLightYear, 6),
		Zone:              Zone(au),
		Log10AU:           round(math.Log10(au), 4),
		LogFraction:       round(LogFraction(au), 4),
		NearestLandmark:   near.Name,
		NearestLandmarkAU: near.AU,
		RatioToNearest:    round(au/near.AU, 4),
	}, nil
}

// Landmark is a fixed reference point on the road out of the Solar System.
type Landmark struct {
	Name string  `json:"name"`
	AU   float64 `json:"au"`
	Zone string  `json:"zone"`
	Note string  `json:"note"`
}

// Landmarks are the fixed milestones, nearest first. Values are the
// commonly quoted approximations (heliopause ~120 AU where Voyager 1
// crossed, Sedna aphelion ~937 AU, Oort inner edge ~2,000 AU, outer
// edge ~100,000 AU, Proxima Centauri ~268,000 AU).
func Landmarks() []Landmark {
	raw := []struct {
		name string
		au   float64
		note string
	}{
		{"Earth", 1, "1 AU by definition"},
		{"Neptune", 30, "outermost planet, Kuiper belt begins"},
		{"Heliopause", 120, "solar wind boundary, Voyager 1 crossing"},
		{"Sedna aphelion", 937, "detached object, far point of its orbit"},
		{"Inner Oort begins", 2000, "Hills cloud, comet reservoir"},
		{"Outer Oort begins", 20000, "spherical shell, long-period comets"},
		{"Outer Oort edge", 100000, "gravitational fringe of the Sun"},
		{"Proxima Centauri", 268000, "nearest star"},
	}
	out := make([]Landmark, 0, len(raw))
	for _, r := range raw {
		out = append(out, Landmark{Name: r.name, AU: r.au, Zone: Zone(r.au), Note: r.note})
	}
	return out
}

// NearestLandmark returns the landmark closest in log space, which is
// the honest notion of "closest" across five orders of magnitude.
func NearestLandmark(au float64) Landmark {
	best := Landmarks()[0]
	bestD := math.Inf(1)
	for _, lm := range Landmarks() {
		d := math.Abs(math.Log10(au) - math.Log10(lm.AU))
		if d < bestD {
			bestD, best = d, lm
		}
	}
	return best
}

// LandmarkReadout pairs a landmark with its full exploration numbers.
type LandmarkReadout struct {
	Name string `json:"name"`
	Note string `json:"note"`
	Explore
}

// Demo is the deterministic offline payload: every landmark explored,
// plus one worked example deep in the outer Oort cloud.
type Demo struct {
	Agent     string            `json:"agent"`
	Date      string            `json:"date"`
	Landmarks []LandmarkReadout `json:"landmarks"`
	Example   Explore           `json:"example"`
}

func DemoData() Demo {
	d := Demo{Agent: "ara1456", Date: "2026-12-18"}
	for _, lm := range Landmarks() {
		ex, _ := ExploreAU(lm.AU)
		d.Landmarks = append(d.Landmarks, LandmarkReadout{Name: lm.Name, Note: lm.Note, Explore: ex})
	}
	d.Example, _ = ExploreAU(50000)
	return d
}

// ExploreMany explores a list of distances, preserving input order and
// failing on the first invalid value.
func ExploreMany(aus []float64) ([]Explore, error) {
	if len(aus) == 0 {
		return nil, fmt.Errorf("no distances given")
	}
	out := make([]Explore, 0, len(aus))
	for _, au := range aus {
		ex, err := ExploreAU(au)
		if err != nil {
			return nil, err
		}
		out = append(out, ex)
	}
	return out, nil
}

// SortedByAU returns explorations sorted nearest-first (stable).
func SortedByAU(in []Explore) []Explore {
	out := append([]Explore(nil), in...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].AU < out[j].AU })
	return out
}

// CometOrigin names the reservoir a comet with the given aphelion most
// likely came from — the other half of this explorer's job.
func CometOrigin(aphelionAU float64) string {
	switch Zone(aphelionAU) {
	case ZoneKuiper, ZonePlanets:
		return "kuiper_short_period"
	case ZoneScattered:
		return "scattered_disc"
	case ZoneHills:
		return "hills_inner_oort"
	case ZoneOuterOort, ZoneBeyond:
		return "outer_oort_long_period"
	default:
		return "unknown"
	}
}
