// Command gendemo writes demo_data.json for the live page by running the real
// reducer over a set of levelling runs.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/amerkarim114-hab/Amer-Karim-Survey-Leveling/leveling"
)

type Case struct {
	Name   string          `json:"name"`
	Arabic string          `json:"arabic"`
	Note   string          `json:"note"`
	Closed bool            `json:"closed"`
	Start  float64         `json:"start_rl"`
	Result leveling.Result `json:"result"`
}

func main() {
	cases := []Case{}

	textbook := []leveling.Row{
		{Station: "A", BS: 1.500},
		{Station: "B", IS: 1.800},
		{Station: "C", IS: 2.100},
		{Station: "D", FS: 2.400, BS: 1.200},
		{Station: "E", IS: 1.000},
		{Station: "F", FS: 1.300},
	}
	res, err := leveling.Reduce(textbook, 100.000)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cases = append(cases, Case{
		Name: "Level book, two setups", Arabic: "دفتر الميزان بتركيبين",
		Note:  "Six stations, one change point at D. The arithmetic check closes: the sum of backsights minus foresights equals the last reduced level minus the first.",
		Start: 100.000, Result: res,
	})

	site := []leveling.Row{
		{Station: "BM1", BS: 1.420},
		{Station: "P1", IS: 1.880},
		{Station: "P2", IS: 2.150},
		{Station: "CP1", FS: 2.640, BS: 1.180},
		{Station: "P3", IS: 1.240},
		{Station: "P4", IS: 0.960},
		{Station: "CP2", FS: 2.020, BS: 1.310},
		{Station: "P5", IS: 1.760},
		{Station: "P6", IS: 2.310},
		{Station: "BM2", FS: 2.480},
	}
	res, err = leveling.Reduce(site, 45.000)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cases = append(cases, Case{
		Name: "Site run, three setups", Arabic: "مشروع بثلاث تركيبات",
		Note:  "Ten stations with two change points. Intermediate sights never move the instrument height; only a change point starts a new setup.",
		Start: 45.000, Result: res,
	})

	loop := []leveling.Row{
		{Station: "BM", BS: 1.400},
		{Station: "1", IS: 1.900},
		{Station: "2", FS: 2.000, BS: 1.100},
		{Station: "3", IS: 2.200},
		{Station: "BM", FS: 1.520},
	}
	raw, err := leveling.Reduce(loop, 25.000)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	adj, err := leveling.CloseLoop(loop, 25.000, 0.050)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cases = append(cases, Case{
		Name: "Closed loop, adjusted", Arabic: "دورة مقفولة مع التصحيح",
		Note:   fmt.Sprintf("The loop comes back %.3f m off and the misclosure is spread equally over the four stations after the first, so it closes exactly on the bench mark.", raw.Misclose),
		Closed: true, Start: 25.000, Result: adj,
	})

	road := []leveling.Row{
		{Station: "CH0", BS: 2.050},
		{Station: "CH20", IS: 2.310},
		{Station: "CH40", IS: 2.870},
		{Station: "CH60", FS: 3.240, BS: 1.040},
		{Station: "CH80", IS: 1.220},
		{Station: "CH100", FS: 0.780},
	}
	res, err = leveling.Reduce(road, 12.500)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cases = append(cases, Case{
		Name: "Road cross section", Arabic: "قطاع طولي لطريق",
		Note:  "A road centre line every 20 m. The last sight is a rise, so the run ends higher than it started, which the sign of the misclosure shows.",
		Start: 12.500, Result: res,
	})

	payload := map[string]interface{}{
		"project":      "Amer Karim Survey Leveling",
		"generated_by": "cmd/gendemo",
		"generated_at": time.Now().UTC().Format(time.RFC3339),
		"source":       "leveling.Reduce / leveling.CloseLoop (Go)",
		"cases":        cases,
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile("demo_data.json", append(b, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote demo_data.json: %d cases\n", len(cases))
}
