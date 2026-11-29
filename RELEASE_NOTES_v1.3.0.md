# lifeastro-mcp v1.3.0

Divisional chart and aspect tools gain what the API now returns. No tool was removed and every existing input works as before.

- `chart_divisional` and `chart_navamsa` take `reference` (`lagna`, `moon`, `sun` or `karakamsha`), the sign counted as house 1. `moon` gives the Chandra kundli and `sun` the Surya kundli; `karakamsha` counts from the Atmakaraka's navamsa sign, which gives the Karakamsha chakra with D1 and the Swamsha chakra with D9. Without it houses are counted from the lagna, as before.
- Both tools return each planet's `dignity` in the varga (`exalted`, `debilitated`, `own_sign`, `friend`, `neutral` or `enemy`; D1 also gives `mool_trikona`, as `chart_dignity` does), and the chart's `reference`, `reference_sign` and `lagna_house`, plus `atmakaraka` for `karakamsha`.
- `chart_aspects` returns `planet_aspects` next to the existing aspects: the sphuta drishti (BPHS ch. 26) of each graha Sun to Saturn on every other planet, Rahu and Ketu included as aspected, with `angle` in degrees, `virupa` (0 to 60) and `strength_pct`.
- Corrected in the API: the birth `vara` from the astro-details tool is the Vedic weekday (sunrise to sunrise), so a birth after midnight and before sunrise gets the previous day's vara. `civil_vara` keeps the calendar weekday, and `sunrise_local` and `ishtakaal` (ghati, pal, vipal) are new.
- Corrected in the API: Shadbala Drik Bala and Bhava Bala drishti use the aspect strength by degrees (`shadbala_version` `v3_bphs`), and the avakhada `tatva` is the element of the janma rashi.
- `chart_divisional` and `chart_navamsa` also return `is_retro`, `is_combust` and `is_vargottama` for each planet, so a chart can mark vakri, ast and vargottama next to uchcha and neecha.
- Corrected in the API: sidereal positions use the true ayanamsa (mean plus nutation), as Swiss Ephemeris' sidereal mode does; longitudes move by up to about 17 arc-seconds and dasha dates by about a day.
