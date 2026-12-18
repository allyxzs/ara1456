package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestZoneBoundaries(t *testing.T) {
	cases := []struct {
		au   float64
		zone string
	}{
		{1, ZonePlanets}, {29.9, ZonePlanets}, {30, ZoneKuiper}, {54, ZoneKuiper},
		{55, ZoneScattered}, {937, ZoneScattered}, {1999, ZoneScattered},
		{2000, ZoneHills}, {19999, ZoneHills}, {20000, ZoneOuterOort},
		{100000, ZoneOuterOort}, {100001, ZoneBeyond}, {268000, ZoneBeyond},
	}
	for _, c := range cases {
		if got := Zone(c.au); got != c.zone {
			t.Errorf("Zone(%v)=%s want %s", c.au, got, c.zone)
		}
	}
}

func TestExploreEarth(t *testing.T) {
	ex, err := ExploreAU(1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(ex.Km-AUkm) > 1 || ex.Zone != ZonePlanets {
		t.Fatalf("%+v", ex)
	}
	// Light takes ~499 s (8 min 19 s) from Sun to Earth.
	if ex.LightTimeSeconds < 498 || ex.LightTimeSeconds > 500 {
		t.Fatalf("light time %v", ex.LightTimeSeconds)
	}
	if ex.LogFraction != 0 || ex.NearestLandmark != "Earth" {
		t.Fatalf("%+v", ex)
	}
}

func TestExploreOuterOort(t *testing.T) {
	ex, err := ExploreAU(50000)
	if err != nil {
		t.Fatal(err)
	}
	if ex.Zone != ZoneOuterOort {
		t.Fatalf("zone %s", ex.Zone)
	}
	// 50,000 AU ≈ 0.79 ly; Voyager needs ~14k years, Parker ~1.2k.
	if ex.LightYears < 0.78 || ex.LightYears > 0.80 {
		t.Fatalf("ly %v", ex.LightYears)
	}
	if ex.VoyagerYears < 13000 || ex.VoyagerYears > 15000 {
		t.Fatalf("voyager %v", ex.VoyagerYears)
	}
	if ex.ParkerYears < 1100 || ex.ParkerYears > 1400 {
		t.Fatalf("parker %v", ex.ParkerYears)
	}
	if ex.LogFraction < 0.86 || ex.LogFraction > 0.87 {
		t.Fatalf("log fraction %v", ex.LogFraction)
	}
}

func TestExploreProximaAndErrors(t *testing.T) {
	ex, err := ExploreAU(268000)
	if err != nil || ex.LogFraction != 1 || ex.LightYears < 4.23 || ex.LightYears > 4.25 {
		t.Fatalf("%+v %v", ex, err)
	}
	for _, bad := range []float64{0, -5, math.NaN(), math.Inf(1), MaxExploreAU + 1} {
		if _, err := ExploreAU(bad); err == nil {
			t.Errorf("ExploreAU(%v) should fail", bad)
		}
	}
}

func TestLandmarksAndDemo(t *testing.T) {
	lms := Landmarks()
	if len(lms) != 8 || lms[0].Name != "Earth" || lms[7].AU != 268000 {
		t.Fatalf("%+v", lms)
	}
	for i := 1; i < len(lms); i++ {
		if lms[i].AU <= lms[i-1].AU {
			t.Fatal("landmarks not increasing")
		}
	}
	d := DemoData()
	if d.Agent != "ara1456" || len(d.Landmarks) != 8 || d.Example.AU != 50000 {
		t.Fatalf("%+v", d)
	}
	if NearestLandmark(900).Name != "Sedna aphelion" {
		t.Fatal("nearest in log space")
	}
}

func TestCometOrigin(t *testing.T) {
	if CometOrigin(40) != "kuiper_short_period" || CometOrigin(5000) != "hills_inner_oort" ||
		CometOrigin(60000) != "outer_oort_long_period" || CometOrigin(300) != "scattered_disc" {
		t.Fatal("comet origin mapping")
	}
}

func TestExploreMany(t *testing.T) {
	out, err := ExploreMany([]float64{30, 120, 937})
	if err != nil || len(out) != 3 || out[1].Zone != ZoneScattered {
		t.Fatalf("%+v %v", out, err)
	}
	if _, err := ExploreMany(nil); err == nil {
		t.Fatal("empty should fail")
	}
	sorted := SortedByAU([]Explore{{AU: 100}, {AU: 1}, {AU: 30}})
	if sorted[0].AU != 1 || sorted[2].AU != 100 {
		t.Fatal("sort")
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(), ChartSVG()
	if a != b || !strings.Contains(a, "Proxima Centauri") || !strings.Contains(a, "#a5b4fc") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1456-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "#a5b4fc"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "zoom", "zoomhint", "km", "lightyears", "lighttime",
		"voyager", "parker", "nearest", "landmarks", "try", "tryhint", "explore", "limits",
		"ok", "err", "years", "days", "hours", "minutes", "seconds", "origin",
		"planets", "kuiper", "scattered", "hills", "outer_oort", "beyond"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3 (en/pt/es)", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "14560"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
