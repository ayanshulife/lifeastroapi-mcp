# lifeastro-mcp v1.2.0

Western time-lord tools gain the options the API already supports. No tool was removed and every existing input works as before.

- `western_firdaria` takes `diurnal`. Night births follow their own Firdaria order (Moon, Saturn, Jupiter, Mars, Sun, Venus, Mercury, then the nodes); pass `diurnal=false` for a night birth. Without it the tool uses the day order, as before. It also takes `include_all_majors` to list every major period.
- `western_zodiacal_releasing` and `western_zodiacal_releasing_spirit` take `include_all_l1` to list every Level 1 period.
- `western_zodiacal_releasing_spirit` takes `fortune_sign`, so angularity (`is_angular`) is counted from the Lot of Fortune.
- Tool descriptions describe the API's corrected methods: Zodiacal Releasing uses Valens's sign periods with 360-day years and reports the Loosing of the Bond (`is_lb_peak`), and each Firdaria planetary period divides into seven sub-periods in descending Chaldean order.
- `muhurta_chandra_bala` describes its score correctly (0, 5 or 10, with `is_good`).
