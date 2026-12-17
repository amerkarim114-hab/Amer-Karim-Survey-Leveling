<!-- ak-author -->
<p align="center">
  <a href="https://eng-amer-karim.vercel.app"><img src="author.png" width="88" height="88" alt="Eng. Amer Karim"></a><br>
  <a href="https://eng-amer-karim.vercel.app"><b>Eng. Amer Karim</b> — Senior 2027 · One Day or Day One</a>
</p>

---

# Amer Karim Survey Leveling

Reduces a differential levelling run the way a level book is written: backsights, intermediate
sights, foresights, rise and fall, height of instrument, reduced levels, the arithmetic check, and
the adjustment of a closed loop. Written in Go with no dependencies.

Built by **Amer Karim** for the surveying side of the engineering work.

- Live page: https://amerkarim114-hab.github.io/Amer-Karim-Survey-Leveling/
- Source: https://github.com/amerkarim114-hab/Amer-Karim-Survey-Leveling

## Build and run

```bash
go test ./...                      # the test suite
go run ./cmd/level --start 100 \
  --run "A:bs:1.500;B:is:1.800;C:is:2.100;D:fs:2.400,bs:1.200;E:is:1.000;F:fs:1.300"
```

```
Amer Karim - differential levelling
station        BS       IS       FS     rise     fall         RL
A           1.500    0.000    0.000    0.000    0.000    100.000
B           0.000    1.800    0.000    0.000    0.300     99.700
C           0.000    2.100    0.000    0.000    0.300     99.400
D           1.200    0.000    2.400    0.000    0.300     99.100
E           0.000    1.000    0.000    0.200    0.000     99.300
F           0.000    0.000    1.300    0.000    0.300     99.000
sum BS 2.700   sum FS 3.700   rises 0.200   falls 1.200
arithmetic check: true
misclosure -1.000 m   tolerance 0.010 m   within tolerance: false
```

| Flag | Meaning |
|---|---|
| `--start` | reduced level of the first station, m |
| `--run` | stations separated by `;`, each `name:kind:value`, kind is `bs`, `is` or `fs` |
| `--close` | spread the misclosure over the stations after the first so the run closes |
| `--tol` | misclosure tolerance, m (default 0.010) |
| `--json` | machine readable output, including every reduced row |

A change point carries both readings on one station: `D:fs:2.400,bs:1.200`.

## What it computes

- **Rise and fall**: the level difference between consecutive stations, with the sign kept.
- **Height of instrument**: `HI = RL + BS` at every setup; intermediate and foresights reduce as
  `RL = HI - reading`.
- **Arithmetic check**: `sum(BS) - sum(FS) = sum(rise) - sum(fall) = last RL - first RL`. Every
  result reports whether it holds, and 200 random runs in the test suite check it.
- **Closed loop**: the misclosure is spread equally over the stations after the first, so the last
  station lands exactly on the starting level. The tests verify the end correction equals minus the
  misclosure and that every intermediate correction is the same step.

## Tests

`go test ./...` covers:

- The six-station textbook run: every reduced level, both heights of instrument, the sums and the
  arithmetic flag.
- 200 random runs with change points, checking the arithmetic identity on each.
- A closed loop: misclosure detected, adjustment applied, the loop closing to `1e-9`, and the
  correction steps checked station by station.
- Tolerance behaviour at 0.2 m and 2.0 m.
- Rise and fall signs in both directions.
- Every error path: no rows, no backsight first, no foresight last, empty station name, negative or
  NaN reading, infinite starting level, a row with both an intermediate sight and a foresight, and a
  negative tolerance.

CI checks `gofmt`, `go vet`, the tests on Go 1.21-1.23, the CLI against the textbook numbers, the
closed loop, rejection of bad input, and regeneration of the demo data.

## The live page

`index.html` reads `demo_data.json`, written by `cmd/gendemo` from four real runs of the reducer: the
textbook two-setup run, a ten-station site run with three setups, a closed loop with its adjustment,
and a road centre line. Each case renders as a level book table with the check line underneath.

## Limits

- Differential levelling only: no trigonometrical levelling, no total station or GNSS reduction.
- The adjustment is equal-per-setup; a distance-weighted adjustment needs the chainages, which this
  input format does not carry.
- No curvature and refraction correction, no staff zero error, no collimation error test.

## License

MIT, Copyright (c) 2026 Amer Karim. See [LICENSE](LICENSE).
