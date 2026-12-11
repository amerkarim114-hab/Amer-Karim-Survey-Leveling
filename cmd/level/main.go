// Command level reduces a differential levelling run.
//
// Amer Karim, MIT License, 2026.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/amerkarim114-hab/Amer-Karim-Survey-Leveling/leveling"
)

func usage() {
	fmt.Print(`Amer Karim - differential levelling

usage: level --start RL --run "A:bs:1.500;B:is:1.800;D:fs:2.400,bs:1.200;F:fs:1.300"

  --start  reduced level of the first station, m
  --run    stations separated by ';'. Each is name:kind:value, kind is bs, is or fs.
           A change point carries both readings: D:fs:2.400,bs:1.200
  --close  adjust the run so it closes on the starting level
  --tol    misclosure tolerance in metres (default 0.010)
  --json   machine readable output

example:
  level --start 100 --run "A:bs:1.500;B:is:1.800;C:is:2.100;D:fs:2.400,bs:1.200;E:is:1.000;F:fs:1.300"
`)
}

func parseRun(text string) ([]leveling.Row, error) {
	var rows []leveling.Row
	for _, chunk := range strings.Split(text, ";") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		parts := strings.SplitN(chunk, ":", 3)
		if len(parts) != 3 {
			return nil, fmt.Errorf("station %q is not name:kind:value", chunk)
		}
		row := leveling.Row{Station: strings.TrimSpace(parts[0])}
		kind := strings.TrimSpace(parts[1])
		rest := strings.TrimSpace(parts[2])

		// A change point packs two readings: "2.400,bs:1.200".
		readings := [][2]string{{kind, rest}}
		if idx := strings.Index(rest, ","); idx >= 0 {
			second := strings.SplitN(strings.TrimSpace(rest[idx+1:]), ":", 2)
			if len(second) != 2 {
				return nil, fmt.Errorf("station %q: the second reading must be kind:value", chunk)
			}
			readings = [][2]string{
				{kind, strings.TrimSpace(rest[:idx])},
				{strings.TrimSpace(second[0]), strings.TrimSpace(second[1])},
			}
		}
		for _, r := range readings {
			v, err := strconv.ParseFloat(r[1], 64)
			if err != nil {
				return nil, fmt.Errorf("station %q: %q is not a number", row.Station, r[1])
			}
			switch r[0] {
			case "bs":
				row.BS = v
			case "is":
				row.IS = v
			case "fs":
				row.FS = v
			default:
				return nil, fmt.Errorf("station %q: unknown reading kind %q", row.Station, r[0])
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func main() {
	start := flag.Float64("start", 0, "reduced level of the first station")
	run := flag.String("run", "", "stations as name:kind:value separated by ';'")
	closeLoop := flag.Bool("close", false, "adjust the run to close on the starting level")
	tol := flag.Float64("tol", 0.010, "misclosure tolerance, m")
	asJSON := flag.Bool("json", false, "machine readable output")
	flag.Usage = usage
	flag.Parse()

	if *run == "" {
		usage()
		os.Exit(2)
	}
	rows, err := parseRun(*run)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}
	var res leveling.Result
	if *closeLoop {
		res, err = leveling.CloseLoop(rows, *start, *tol)
	} else {
		res, err = leveling.Reduce(rows, *start)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		if *asJSON {
			b, _ := json.Marshal(map[string]string{"status": "error", "message": err.Error()})
			fmt.Println(string(b))
		}
		os.Exit(2)
	}

	if *asJSON {
		payload := map[string]interface{}{
			"status":           "ok",
			"start_rl":         res.StartRL,
			"end_rl":           res.EndRL,
			"sum_bs":           res.SumBS,
			"sum_fs":           res.SumFS,
			"rises":            res.Rises,
			"falls":            res.Falls,
			"misclose":         res.Misclose,
			"arithmetic":       res.Arithmetic,
			"within_tolerance": leveling.WithinTolerance(res, *tol),
			"tolerance":        *tol,
			"closed":           *closeLoop,
			"rows":             res.Rows,
		}
		b, _ := json.Marshal(payload)
		fmt.Println(string(b))
		return
	}

	fmt.Println("Amer Karim - differential levelling")
	fmt.Printf("%-8s %8s %8s %8s %8s %8s %10s\n", "station", "BS", "IS", "FS", "rise", "fall", "RL")
	for _, r := range res.Rows {
		fmt.Printf("%-8s %8.3f %8.3f %8.3f %8.3f %8.3f %10.3f\n",
			r.Station, r.BS, r.IS, r.FS, r.Rise, r.Fall, r.RL)
	}
	fmt.Printf("sum BS %.3f   sum FS %.3f   rises %.3f   falls %.3f\n",
		res.SumBS, res.SumFS, res.Rises, res.Falls)
	fmt.Printf("arithmetic check: %v\n", res.Arithmetic)
	fmt.Printf("misclosure %.3f m   tolerance %.3f m   within tolerance: %v\n",
		res.Misclose, *tol, leveling.WithinTolerance(res, *tol))
}
