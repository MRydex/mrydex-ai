# 3. Economy and balance

Read only if the game has currencies, upgrades, progress or earnings over time.

## 3.1 Formulas

| What | Formula | Note |
| --- | --- | --- |
| Cost of unit `n` | `base * r^n` | `r` between 1.07 and 1.15 is usual in incrementals |
| Buy `k` at once | `base * r^n * (r^k - 1) / (r - 1)` | With `r = 1`: `base * k`. No loops |
| Max affordable | `floor(log(oro * (r - 1) / (base * r^n) + 1) / log(r))` | With `r = 1`: `floor(oro / base)`. Check the cost afterwards: rounding can overshoot by 1 |
| Prestige currency | `floor(raiz(progreso / umbral) + 1e-9)` | Square or cube root: slows growth. The `1e-9` avoids losing one unit right at the threshold |

- Each formula in **one** function of the system. The UI shows the result of that function; it does not rewrite it.
- Order of multipliers written down and fixed: `(base + planos) * porcentajes * prestigio * ambiente`.
- Add percentages of the same type and multiply across types. Multiplying everything with everything blows up without
  warning.
- A temporary bonus is not saved as if it were permanent.

## 3.2 Big numbers

- `double` reaches 1.8e308 with 15 to 17 digits. Enough for almost everything with an explicit cap before `INF`.
- A big-number library only if the design exceeds that cap.
- Another player's money, a server's money or real money: integers, never floats.
- Formatting in one place only: `999,5K` must not look like `1000K`; suffixes first, then scientific notation.

## 3.3 Earnings while away

- `time = clamp(now - saved, 0, cap)`. The minimum 0 covers a clock set back; the cap (8 h, for example),
  one set forward.
- No saved date, no earnings. Below a minimum (60 s) the message is not shown.
- Compute with the closed formula, not by simulating each tick.
- The local clock can be changed: if the earnings have value between players, the server sets the time (§6.2).

## 3.4 Balance with data

- A small script simulates the curve without opening the game: minutes to each milestone, with an active player and a
  passive one. Run it before and after touching a number, and put both results in the report.
- Change one group of numbers at a time.
- A rebalance with existing saves needs a migration (§2.3).
- The agent proposes numbers; whether it feels good is decided by whoever plays. Say so in the report.
