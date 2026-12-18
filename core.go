package main

import (
	"math"
	"sort"
	"strings"
)

// Ground Observatories Atlas core: catalogue, site score, filtering, stats.

type Highlight struct {
	EN string `json:"en"`
	PT string `json:"pt"`
	ES string `json:"es"`
}

type Observatory struct {
	Name         string    `json:"name"`
	Country      string    `json:"country"`
	Hemisphere   string    `json:"hemisphere"`
	AltitudeM    int       `json:"altitude_m"`
	LargestM     float64   `json:"largest_m"`
	SeeingArcsec float64   `json:"seeing_arcsec"`
	ClearNights  int       `json:"clear_nights"`
	Score        float64   `json:"score"`
	Highlight    Highlight `json:"highlight"`
}

// SiteScore blends clear nights, altitude and seeing into 0..~100.
func SiteScore(o Observatory) float64 {
	s := float64(o.ClearNights)/3.65*0.55 + float64(o.AltitudeM)/4500*30 + math.Max(0, 1.6-o.SeeingArcsec)/1.6*15
	return math.Round(s*10) / 10
}

var catalog = []Observatory{
	{Name: "Mauna Kea", Country: "USA (Hawaii)", Hemisphere: "N", AltitudeM: 4205, LargestM: 10.0, SeeingArcsec: 0.5, ClearNights: 300, Highlight: Highlight{EN: "Keck twins and Subaru above the clouds.", PT: "Os gêmeos Keck e o Subaru acima das nuvens.", ES: "Los gemelos Keck y Subaru sobre las nubes."}},
	{Name: "Cerro Paranal", Country: "Chile", Hemisphere: "S", AltitudeM: 2635, LargestM: 8.2, SeeingArcsec: 0.7, ClearNights: 330, Highlight: Highlight{EN: "ESO's VLT on an Atacama mountaintop.", PT: "O VLT do ESO num topo do Atacama.", ES: "El VLT de ESO en una cima del Atacama."}},
	{Name: "Roque de los Muchachos", Country: "Spain (La Palma)", Hemisphere: "N", AltitudeM: 2396, LargestM: 10.4, SeeingArcsec: 0.7, ClearNights: 300, Highlight: Highlight{EN: "Gran Telescopio Canarias, the largest single mirror.", PT: "Gran Telescopio Canarias, o maior espelho único.", ES: "Gran Telescopio Canarias, el mayor espejo único."}},
	{Name: "Cerro Tololo", Country: "Chile", Hemisphere: "S", AltitudeM: 2200, LargestM: 4.1, SeeingArcsec: 0.8, ClearNights: 300, Highlight: Highlight{EN: "NOIRLab's southern workhorse.", PT: "O cavalo de batalha austral do NOIRLab.", ES: "El caballo de batalla austral de NOIRLab."}},
	{Name: "La Silla", Country: "Chile", Hemisphere: "S", AltitudeM: 2400, LargestM: 3.6, SeeingArcsec: 0.8, ClearNights: 300, Highlight: Highlight{EN: "ESO's first Chilean observatory.", PT: "O primeiro observatório chileno do ESO.", ES: "El primer observatorio chileno de ESO."}},
	{Name: "Kitt Peak", Country: "USA (Arizona)", Hemisphere: "N", AltitudeM: 2096, LargestM: 4.0, SeeingArcsec: 0.9, ClearNights: 260, Highlight: Highlight{EN: "A city of domes in the Sonoran desert.", PT: "Uma cidade de cúpulas no deserto de Sonora.", ES: "Una ciudad de cúpulas en el desierto de Sonora."}},
	{Name: "Siding Spring", Country: "Australia", Hemisphere: "S", AltitudeM: 1165, LargestM: 3.9, SeeingArcsec: 1.2, ClearNights: 240, Highlight: Highlight{EN: "Australia's window on the southern sky.", PT: "A janela australiana para o céu do sul.", ES: "La ventana australiana al cielo del sur."}},
	{Name: "Sutherland", Country: "South Africa", Hemisphere: "S", AltitudeM: 1760, LargestM: 9.2, SeeingArcsec: 1.0, ClearNights: 280, Highlight: Highlight{EN: "SALT, the largest optical telescope in the south.", PT: "SALT, o maior telescópio óptico do sul.", ES: "SALT, el mayor telescopio óptico del sur."}},
	{Name: "Mount Wilson", Country: "USA (California)", Hemisphere: "N", AltitudeM: 1742, LargestM: 2.5, SeeingArcsec: 0.5, ClearNights: 290, Highlight: Highlight{EN: "Where Hubble found the expanding universe.", PT: "Onde Hubble achou o universo em expansão.", ES: "Donde Hubble halló el universo en expansión."}},
	{Name: "Pic du Midi", Country: "France", Hemisphere: "N", AltitudeM: 2877, LargestM: 2.0, SeeingArcsec: 0.7, ClearNights: 200, Highlight: Highlight{EN: "A summit observatory in the Pyrenees.", PT: "Um observatório de cume nos Pireneus.", ES: "Un observatorio de cumbre en los Pirineos."}},
	{Name: "Hanle", Country: "India", Hemisphere: "N", AltitudeM: 4500, LargestM: 2.0, SeeingArcsec: 0.9, ClearNights: 270, Highlight: Highlight{EN: "One of the highest observatories on Earth.", PT: "Um dos observatórios mais altos da Terra.", ES: "Uno de los observatorios más altos de la Tierra."}},
	{Name: "Xinglong", Country: "China", Hemisphere: "N", AltitudeM: 900, LargestM: 4.3, SeeingArcsec: 1.5, ClearNights: 200, Highlight: Highlight{EN: "LAMOST's fiber army surveys the Galaxy.", PT: "O exército de fibras do LAMOST varre a Galáxia.", ES: "El ejército de fibras de LAMOST barre la Galaxia."}},
	{Name: "Calar Alto", Country: "Spain", Hemisphere: "N", AltitudeM: 2168, LargestM: 3.5, SeeingArcsec: 0.9, ClearNights: 260, Highlight: Highlight{EN: "Mainland Europe's largest optical telescope.", PT: "O maior telescópio óptico da Europa continental.", ES: "El mayor telescopio óptico de la Europa continental."}},
	{Name: "Cerro Pachón", Country: "Chile", Hemisphere: "S", AltitudeM: 2715, LargestM: 8.4, SeeingArcsec: 0.7, ClearNights: 320, Highlight: Highlight{EN: "Home of the Rubin Observatory survey.", PT: "Casa do levantamento do Observatório Rubin.", ES: "Casa del barrido del Observatorio Rubin."}},
	{Name: "Las Campanas", Country: "Chile", Hemisphere: "S", AltitudeM: 2380, LargestM: 6.5, SeeingArcsec: 0.7, ClearNights: 320, Highlight: Highlight{EN: "Magellan twins under Atacama skies.", PT: "Gêmeos Magellan sob o céu do Atacama.", ES: "Gemelos Magellan bajo el cielo del Atacama."}},
	{Name: "Apache Point", Country: "USA (New Mexico)", Hemisphere: "N", AltitudeM: 2788, LargestM: 3.5, SeeingArcsec: 0.9, ClearNights: 270, Highlight: Highlight{EN: "SDSS mapped a million galaxies from here.", PT: "O SDSS mapeou um milhão de galáxias daqui.", ES: "SDSS mapeó un millón de galaxias desde aquí."}},
}

type Filter struct {
	Hemisphere  string `json:"hemisphere"`
	Query       string `json:"query"`
	MinAltitude int    `json:"min_altitude"`
}

func FilterObservatories(f Filter) []Observatory {
	q := strings.ToLower(f.Query)
	out := []Observatory{}
	for _, o := range catalog {
		if f.Hemisphere != "" && o.Hemisphere != f.Hemisphere {
			continue
		}
		if o.AltitudeM < f.MinAltitude {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(o.Name), q) && !strings.Contains(strings.ToLower(o.Country), q) {
			continue
		}
		o.Score = SiteScore(o)
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

type Stats struct {
	Total           int     `json:"total"`
	North           int     `json:"north"`
	South           int     `json:"south"`
	HighestM        int     `json:"highest_m"`
	HighestName     string  `json:"highest_name"`
	MostClearNights int     `json:"most_clear_nights"`
	BestSeeing      float64 `json:"best_seeing_arcsec"`
	TopScoreName    string  `json:"top_score_name"`
}

func ComputeStats(list []Observatory) Stats {
	st := Stats{Total: len(list), BestSeeing: 99}
	for _, o := range list {
		if o.Hemisphere == "N" {
			st.North++
		} else {
			st.South++
		}
		if o.AltitudeM > st.HighestM {
			st.HighestM, st.HighestName = o.AltitudeM, o.Name
		}
		if o.ClearNights > st.MostClearNights {
			st.MostClearNights = o.ClearNights
		}
		if o.SeeingArcsec < st.BestSeeing {
			st.BestSeeing = o.SeeingArcsec
		}
	}
	if len(list) > 0 {
		st.TopScoreName = list[0].Name
	} else {
		st.BestSeeing = 0
	}
	return st
}

type Result struct {
	Stats         Stats         `json:"stats"`
	Observatories []Observatory `json:"observatories"`
}

func RunFilter(f Filter) Result {
	list := FilterObservatories(f)
	return Result{Stats: ComputeStats(list), Observatories: list}
}
