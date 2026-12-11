// Package leveling reduces a differential levelling run by the rise-and-fall
// and height-of-instrument methods, and adjusts a closed loop.
//
// A run is a list of stations in the order the staff was read. A station
// carries a backsight, an intermediate sight, or a foresight; a change point
// carries the foresight of the old setup and the backsight of the new one on
// the same line, which is how a real level book is written.
//
// Amer Karim, MIT License, 2026.
package leveling

import (
	"errors"
	"fmt"
	"math"
)

// Row is one line of the level book. A zero value means "no reading".
type Row struct {
	Station string
	BS      float64 // backsight
	IS      float64 // intermediate sight
	FS      float64 // foresight
	HI      float64 // height of instrument
	RL      float64 // reduced level of the station
	Rise    float64
	Fall    float64
}

// Result is a reduced run.
type Result struct {
	Rows       []Row
	StartRL    float64
	EndRL      float64
	SumBS      float64
	SumFS      float64
	Rises      float64
	Falls      float64
	Misclose   float64
	Arithmetic bool // sum(BS) - sum(FS) equals sum(rise) - sum(fall)
}

// Errors returned by the reducer.
var (
	ErrNoRows      = errors.New("leveling: the run has no rows")
	ErrFirstNoBS   = errors.New("leveling: the first row must carry a backsight")
	ErrLastNoFS    = errors.New("leveling: the last row must carry a foresight")
	ErrNoStation   = errors.New("leveling: every row needs a station name")
	ErrBadValue    = errors.New("leveling: readings must be finite and not negative")
	ErrBadStart    = errors.New("leveling: the starting reduced level must be finite")
	ErrBadTol      = errors.New("leveling: the misclosure tolerance must not be negative")
	ErrISAndFS     = errors.New("leveling: a row cannot carry both an intermediate sight and a foresight")
	ErrNoReading   = errors.New("leveling: a row must carry at least one reading")
	ErrNoBacksight = errors.New("leveling: a reading before the first backsight")
)

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validate(rows []Row, startRL float64) error {
	if len(rows) == 0 {
		return ErrNoRows
	}
	if !finite(startRL) {
		return ErrBadStart
	}
	if rows[0].BS <= 0 {
		return ErrFirstNoBS
	}
	if rows[len(rows)-1].FS <= 0 {
		return ErrLastNoFS
	}
	for i, r := range rows {
		if r.Station == "" {
			return ErrNoStation
		}
		for _, v := range []float64{r.BS, r.IS, r.FS} {
			if !finite(v) || v < 0 {
				return fmt.Errorf("%w: station %q", ErrBadValue, r.Station)
			}
		}
		if r.BS == 0 && r.IS == 0 && r.FS == 0 {
			return fmt.Errorf("%w: station %q", ErrNoReading, r.Station)
		}
		if r.IS > 0 && r.FS > 0 {
			return fmt.Errorf("%w: station %q", ErrISAndFS, r.Station)
		}
		if i > 0 && r.BS == 0 && r.IS == 0 && r.FS == 0 {
			return ErrNoReading
		}
	}
	return nil
}

// Reduce fills in the height of instrument, the reduced levels, and the rise
// or fall between consecutive stations.
func Reduce(rows []Row, startRL float64) (Result, error) {
	if err := validate(rows, startRL); err != nil {
		return Result{}, err
	}
	res := Result{StartRL: startRL}
	rl := startRL
	hi := 0.0
	out := make([]Row, 0, len(rows))

	for i, r := range rows {
		row := r
		// A foresight or intermediate sight is taken from the current setup.
		if r.FS > 0 || r.IS > 0 {
			reading := r.FS
			if reading == 0 {
				reading = r.IS
			}
			newRL := hi - reading
			// A rise means the new station is higher than the previous one.
			if newRL >= rl {
				row.Rise = newRL - rl
				res.Rises += row.Rise
			} else {
				row.Fall = rl - newRL
				res.Falls += row.Fall
			}
			rl = newRL
		}
		// A backsight starts a new setup from the level of this station.
		if r.BS > 0 {
			hi = rl + r.BS
			res.SumBS += r.BS
		}
		if r.FS > 0 {
			res.SumFS += r.FS
		}
		row.HI = hi
		row.RL = rl
		out = append(out, row)
		_ = i
	}
	res.Rows = out
	res.EndRL = rl
	res.Misclose = res.EndRL - res.StartRL
	res.Arithmetic = math.Abs((res.SumBS-res.SumFS)-(res.Rises-res.Falls)) < 1e-9
	return res, nil
}

// CloseLoop spreads the misclosure equally over the stations after the first,
// which is the standard equal-per-setup adjustment for a closed run.
func CloseLoop(rows []Row, startRL float64, tolerance float64) (Result, error) {
	if tolerance < 0 || !finite(tolerance) {
		return Result{}, ErrBadTol
	}
	res, err := Reduce(rows, startRL)
	if err != nil {
		return Result{}, err
	}
	n := len(res.Rows)
	if n < 2 {
		return res, nil
	}
	step := -res.Misclose / float64(n-1)
	for i := 1; i < n; i++ {
		res.Rows[i].RL += step * float64(i)
	}
	res.EndRL = res.Rows[n-1].RL
	res.Misclose = res.EndRL - res.StartRL
	return res, nil
}

// WithinTolerance reports whether the misclosure is small enough.
func WithinTolerance(res Result, tolerance float64) bool {
	return math.Abs(res.Misclose) <= tolerance
}
