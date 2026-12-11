# Method

## The level book

A run is a list of stations in the order the staff was read:

| Kind | Meaning |
|---|---|
| backsight (BS) | first reading after setting up the instrument, on a station of known level |
| intermediate sight (IS) | any further reading from the same setup |
| foresight (FS) | last reading from a setup; the next setup's backsight is taken on the same station |

A change point therefore carries both a foresight and the next backsight on one line, which is how
the book is written by hand and how this input format expects it:
`D:fs:2.400,bs:1.200`.

## Reduction

```
first station:   RL = given, HI = RL + BS
intermediate:    RL = HI - IS
foresight:       RL = HI - FS
change point:    RL = HI_old - FS,  then  HI_new = RL + BS
```

The rise or fall between consecutive stations is the signed difference of their reduced levels:
`rise = RL_new - RL_old` when positive, `fall = RL_old - RL_new` when negative. Getting that sign
backwards is the classic mistake, and it is what the arithmetic check catches: with the sign flipped,
`sum(rise) - sum(fall)` no longer equals `sum(BS) - sum(FS)`.

## The arithmetic check

```
sum(BS) - sum(FS) = sum(rise) - sum(fall) = last RL - first RL
```

Every result carries an `Arithmetic` flag computed to `1e-9`. It is a complete check on the
reduction: if any single row was reduced wrongly, one of the three sides moves and the flag goes
false. The test suite runs it on 200 random runs, change points included.

## Closed loop

A run that returns to its starting bench mark should end at the same level. It never does exactly, so
the misclosure

```
misclosure = last RL - first RL
```

is spread over the stations after the first:

```
correction_i = -misclosure * i / (n - 1)
```

which puts zero correction at the start, the full correction at the end, and equal increments in
between. The adjusted run closes to machine precision, and the tests assert both the end correction
and every intermediate step.

## Worked example

```
station   BS      IS      FS      rise    fall    HI        RL
A         1.500                          -       101.500   100.000
B                 1.800                 0.300            99.700
C                 2.100                 0.300            99.400
D         1.200           2.400         0.300   100.300   99.100
E                 1.000   0.200                         99.300
F                         1.300         0.300            99.000

sum BS 2.700   sum FS 3.700   rises 0.200   falls 1.200
check: 2.700 - 3.700 = -1.000 and 0.200 - 1.200 = -1.000 and 99.000 - 100.000 = -1.000
```

Every number in that table is asserted in `TestReduceTextbookExample`.
