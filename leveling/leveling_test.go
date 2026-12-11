package leveling

import (
	"errors"
	"math"
	"math/rand"
	"testing"
)

// textbook is the worked example used in the tests and the README.
func textbook() []Row {
	return []Row{
		{Station: "A", BS: 1.500},
		{Station: "B", IS: 1.800},
		{Station: "C", IS: 2.100},
		{Station: "D", FS: 2.400, BS: 1.200},
		{Station: "E", IS: 1.000},
		{Station: "F", FS: 1.300},
	}
}

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %.9f want %.9f (tol %g)", what, got, want, tol)
	}
}

func TestReduceTextbookExample(t *testing.T) {
	res, err := Reduce(textbook(), 100.000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantRL := map[string]float64{
		"A": 100.000, "B": 99.700, "C": 99.400, "D": 99.100, "E": 99.300, "F": 99.000,
	}
	for _, row := range res.Rows {
		near(t, row.RL, wantRL[row.Station], 1e-9, "RL of "+row.Station)
	}
	near(t, res.SumBS, 2.700, 1e-9, "sum BS")
	near(t, res.SumFS, 3.700, 1e-9, "sum FS")
	near(t, res.Rises, 0.200, 1e-9, "sum rise")
	near(t, res.Falls, 1.200, 1e-9, "sum fall")
	near(t, res.EndRL, 99.000, 1e-9, "end RL")
	near(t, res.Misclose, -1.000, 1e-9, "misclosure")
	if !res.Arithmetic {
		t.Fatal("arithmetic check failed")
	}
	// the change point keeps one reduced level across the two setups
	near(t, res.Rows[3].HI, 100.300, 1e-9, "height of instrument at D")
	near(t, res.Rows[0].HI, 101.500, 1e-9, "height of instrument at A")
}

func TestHeightsOfInstrument(t *testing.T) {
	res, _ := Reduce(textbook(), 100.000)
	near(t, res.Rows[1].HI, 101.500, 1e-9, "B uses the first setup")
	near(t, res.Rows[2].HI, 101.500, 1e-9, "C uses the first setup")
	near(t, res.Rows[4].HI, 100.300, 1e-9, "E uses the second setup")
	near(t, res.Rows[5].HI, 100.300, 1e-9, "F uses the second setup")
}

func TestArithmeticCheckOnRandomRuns(t *testing.T) {
	rng := rand.New(rand.NewSource(20261211))
	for run := 0; run < 200; run++ {
		n := 2 + rng.Intn(12)
		rows := make([]Row, n)
		rows[0] = Row{Station: "S0", BS: 0.5 + rng.Float64()*2}
		for i := 1; i < n-1; i++ {
			if rng.Intn(3) == 0 {
				rows[i] = Row{Station: "S" + itoa(i), FS: 0.5 + rng.Float64()*2,
					BS: 0.5 + rng.Float64()*2}
			} else {
				rows[i] = Row{Station: "S" + itoa(i), IS: 0.5 + rng.Float64()*2}
			}
		}
		rows[n-1] = Row{Station: "S" + itoa(n-1), FS: 0.5 + rng.Float64()*2}
		res, err := Reduce(rows, 50.0)
		if err != nil {
			t.Fatalf("run %d: %v", run, err)
		}
		if !res.Arithmetic {
			t.Fatalf("run %d: arithmetic check failed: sumBS %g sumFS %g rises %g falls %g",
				run, res.SumBS, res.SumFS, res.Rises, res.Falls)
		}
		near(t, res.SumBS-res.SumFS, res.EndRL-res.StartRL, 1e-9, "closed arithmetic identity")
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	return string(b)
}

func TestCloseLoopEndsWhereItStarted(t *testing.T) {
	rows := []Row{
		{Station: "BM", BS: 1.400},
		{Station: "1", IS: 1.900},
		{Station: "2", FS: 2.000, BS: 1.100},
		{Station: "3", IS: 2.200},
		{Station: "BM", FS: 1.520}, // a real loop closes with a small misclosure
	}
	res, err := CloseLoop(rows, 25.0, 0.05)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(res.Misclose) > 1e-9 {
		t.Fatalf("adjusted loop does not close: misclosure %g", res.Misclose)
	}
	near(t, res.EndRL, 25.0, 1e-9, "adjusted end RL")
	// the last station must move by exactly minus the original misclosure,
	// and every station after the first must move by the same step
	raw, _ := Reduce(rows, 25.0)
	near(t, res.Rows[len(res.Rows)-1].RL-raw.Rows[len(res.Rows)-1].RL, -raw.Misclose, 1e-9,
		"end correction")
	step := res.Rows[1].RL - raw.Rows[1].RL
	for i := 2; i < len(res.Rows); i++ {
		near(t, res.Rows[i].RL-raw.Rows[i].RL, step*float64(i), 1e-9, "correction step")
	}
	if WithinTolerance(raw, 0.2) {
		t.Fatal("a 1.02 m misclosure must not pass a 0.2 m tolerance")
	}
	if !WithinTolerance(raw, 2.0) {
		t.Fatal("a 1.02 m misclosure must pass a 2.0 m tolerance")
	}
}

func TestTolerance(t *testing.T) {
	res, _ := Reduce(textbook(), 100.0)
	if WithinTolerance(res, 0.5) {
		t.Fatal("a 1 m misclosure must not pass a 0.5 m tolerance")
	}
	if !WithinTolerance(res, 1.5) {
		t.Fatal("a 1 m misclosure must pass a 1.5 m tolerance")
	}
}

func TestValidation(t *testing.T) {
	if _, err := Reduce(nil, 0); err != ErrNoRows {
		t.Fatalf("empty run: got %v", err)
	}
	if _, err := Reduce([]Row{{Station: "A", IS: 1.0}, {Station: "B", FS: 1.0}}, 0); err != ErrFirstNoBS {
		t.Fatalf("missing first backsight: got %v", err)
	}
	if _, err := Reduce([]Row{{Station: "A", BS: 1.0}, {Station: "B", IS: 1.0}}, 0); err != ErrLastNoFS {
		t.Fatalf("missing last foresight: got %v", err)
	}
	if _, err := Reduce([]Row{{Station: "", BS: 1.0}, {Station: "B", FS: 1.0}}, 0); err != ErrNoStation {
		t.Fatalf("empty station: got %v", err)
	}
	if _, err := Reduce([]Row{{Station: "A", BS: -1.0}, {Station: "B", FS: 1.0}}, 0); err == nil {
		t.Fatal("negative reading was accepted")
	}
	if _, err := Reduce([]Row{{Station: "A", BS: math.NaN()}, {Station: "B", FS: 1.0}}, 0); err == nil {
		t.Fatal("NaN reading was accepted")
	}
	if _, err := Reduce(textbook(), math.Inf(1)); err != ErrBadStart {
		t.Fatalf("infinite start RL: got %v", err)
	}
	bad := []Row{{Station: "A", BS: 1.0}, {Station: "B", IS: 1.0, FS: 1.0}}
	if _, err := Reduce(bad, 0); !errors.Is(err, ErrISAndFS) {
		t.Fatalf("IS and FS on one row: got %v", err)
	}
	if _, err := CloseLoop(textbook(), 100, -1); err != ErrBadTol {
		t.Fatalf("negative tolerance: got %v", err)
	}
}

func TestRiseFallSign(t *testing.T) {
	rows := []Row{
		{Station: "A", BS: 1.000},
		{Station: "B", IS: 1.500}, // fall 0.500
		{Station: "C", FS: 0.500}, // rise 1.000
	}
	res, err := Reduce(rows, 10.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	near(t, res.Rows[1].Fall, 0.500, 1e-9, "fall at B")
	near(t, res.Rows[1].Rise, 0.0, 1e-12, "no rise at B")
	near(t, res.Rows[2].Rise, 1.000, 1e-9, "rise at C")
	near(t, res.Rows[2].Fall, 0.0, 1e-12, "no fall at C")
	near(t, res.EndRL, 10.500, 1e-9, "end RL")
}
