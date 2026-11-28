package main

import (
	"context"
	"net/url"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerV06Tools wires all Vedic compute endpoints not yet covered by
// v0.1–v0.5. Grouped by domain:
//
//   Ashtakavarga (3):  sarva, kaksha, transit-score
//   Calendar (4):      adhik-maas, month, ritu, samvatsara
//   Chart (6):         bhavabala, combustion, graha-yuddha, house-occupants,
//                      kp-house-significator, kp-sublord
//   Dasha (1):         yogini full list
//   Festivals (1):     on-date
//   Geo (2):           search, timezone
//   Milan (8):         dasha-sync, dhan-yog, longevity, mahendra,
//                      navamsa-compat, santan-yog, shani-dosha, stree-dirgha
//   Muhurta (8):       chandra-bala, graha-pravesh, panchaka-rahita,
//                      sarvartha-siddhi, shubha-yoga, tara-bala, vyapar, yatra
//   Numerology (5):    conductor, destiny, driver, personality, soul
//   Panchang (2):      hora-dinman, sankranti
//   Planet-moments (2):combustion-window, speed
//   Prashna (4):       arudha, chart, lagna-lord, significators
//   Transit (6):       ashtakavarga, double-transit, small-panoti,
//                      small-panoti-history, tarabala, vedha
//   Varshaphal (4):    lord, muntha, solar-return-jd, yoga
//
// Total new: 56 tools.

func registerV06Tools(s *mcp.Server, c *apiClient) {
	// Ashtakavarga
	registerAshtakavargaSarva(s, c)
	registerAshtakavargaKaksha(s, c)
	registerAshtakavargaTransitScore(s, c)

	// Calendar
	registerCalendarAdhikMaas(s, c)
	registerCalendarMonth(s, c)
	registerCalendarRitu(s, c)
	registerCalendarSamvatsara(s, c)
	registerCalendarSolstices(s, c)
	registerFestivalsVrat(s, c)

	// Chart
	registerChartBhavabala(s, c)
	registerChartCombustion(s, c)
	registerChartGrahaYuddha(s, c)
	registerChartHouseOccupants(s, c)
	registerChartKPHouseSignificator(s, c)
	registerChartKPSublord(s, c)

	// Dasha
	registerDashaYoginiFull(s, c)

	// Festivals
	registerFestivalsOnDate(s, c)

	// Geo
	registerGeoSearch(s, c)
	registerGeoTimezone(s, c)

	// Milan
	registerMilanDashaSync(s, c)
	registerMilanDhanYog(s, c)
	registerMilanLongevity(s, c)
	registerMilanMahendra(s, c)
	registerMilanNavamsaCompat(s, c)
	registerMilanSantanYog(s, c)
	registerMilanShaniDosha(s, c)
	registerMilanStreeDirgha(s, c)

	// Muhurta
	registerMuhurtaChandraBala(s, c)
	registerMuhurtaGrahaPravesh(s, c)
	registerMuhurtaPanchakaRahita(s, c)
	registerMuhurtaSarvarthaSiddhi(s, c)
	registerMuhurtaShubhaYoga(s, c)
	registerMuhurtaTaraBala(s, c)
	registerMuhurtaVyapar(s, c)
	registerMuhurtaYatra(s, c)

	// Numerology
	registerNumerologyConductor(s, c)
	registerNumerologyDestiny(s, c)
	registerNumerologyDriver(s, c)
	registerNumerologyPersonality(s, c)
	registerNumerologySoul(s, c)

	// Panchang
	registerPanchangHoraDinman(s, c)
	registerPanchangSankranti(s, c)

	// Planet-moments
	registerPlanetCombustionWindow(s, c)
	registerPlanetSpeed(s, c)

	// Prashna
	registerPrashnaArudha(s, c)
	registerPrashnaChart(s, c)
	registerPrashnaLagnaLord(s, c)
	registerPrashnaSignificators(s, c)

	// Transit
	registerTransitAshtakavarga(s, c)
	registerTransitDoubleTransit(s, c)
	registerTransitSmallPanoti(s, c)
	registerTransitSmallPanotiHistory(s, c)
	registerTransitTarabala(s, c)
	registerTransitVedha(s, c)

	// Varshaphal
	registerVarshaphalLord(s, c)
	registerVarshaphalMuntha(s, c)
	registerVarshaphalSolarReturnJD(s, c)
	registerVarshaphalYoga(s, c)
}

// =====================================================================
// Ashtakavarga (3 tools)
// =====================================================================

func registerAshtakavargaSarva(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "ashtakavarga_sarva",
		Description: "Get the Sarvashtakavarga table — the combined 12-sign benefic-point grid from all 9 grahas. Each sign shows total benefic points (max 56). High-scoring signs indicate strong houses for transit timing. Use for 'how many ashtakavarga points does my 10th house have', 'sarva ashtakavarga', 'which house is strongest by SAV'.",
		Title:       "Sarvashtakavarga Table",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/ashtakavarga/sarva", birthPrefixQuery(in))
	})
}

func registerAshtakavargaKaksha(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "ashtakavarga_kaksha",
		Description: "Get Kaksha (sub-division) level Ashtakavarga analysis — divides each sign into 8 equal 3°45′ segments, each ruled by a graha. Used for precise transit timing within a sign. Use for 'kaksha ashtakavarga', 'which kaksha is Saturn transiting', 'precise transit timing'.",
		Title:       "Ashtakavarga Kaksha",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/ashtakavarga/kaksha", dualQuery(in, "", ""))
	})
}

type AshtakavargaTransitScoreInput struct {
	BirthInput
	TransitDate string `json:"transit_date,omitempty" jsonschema:"optional date to evaluate transit positions in YYYY-MM-DD; defaults to today"`
}

func registerAshtakavargaTransitScore(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "ashtakavarga_transit_score",
		Description: "Score current (or a given date's) planetary transits against a natal chart using Ashtakavarga benefic points. Returns a score per transiting planet indicating how favourable the transit is for that natal chart. Use for 'how good is Saturn's transit for me now', 'ashtakavarga transit score today'.",
		Title:       "Ashtakavarga Transit Score",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in AshtakavargaTransitScoreInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/ashtakavarga/transit-score", dualQuery(in.BirthInput, in.TransitDate, ""))
	})
}

// =====================================================================
// Calendar (4 tools)
// =====================================================================

type CalendarYearInput struct {
	Year int    `json:"year" jsonschema:"Gregorian year, e.g. 2026"`
	Tz   string `json:"tz,omitempty" jsonschema:"IANA timezone for date boundaries (e.g. Asia/Kolkata); defaults to UTC"`
}

func registerCalendarAdhikMaas(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "calendar_adhik_maas",
		Description: "Find the Adhik Maas (intercalary/leap month) in a given year — the extra lunar month inserted to sync the Hindu lunar calendar with the solar year. Returns the month name, start date, and end date. Adhik Maas occurs roughly every 2.5–3 years. Use for 'is there adhik maas in 2026', 'leap month this year', 'mal maas dates'.",
		Title:       "Adhik Maas (Leap Month)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in CalendarYearInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		q.Set("year", strconv.Itoa(in.Year))
		if in.Tz != "" {
			q.Set("tz", in.Tz)
		}
		return callPassthrough(ctx, c, "/v1/calendar/adhik-maas", q)
	})
}

// CalendarDateInput is a single date for the Hindu-calendar lookups, which
// answer "what is the Hindu month / ritu / samvatsara on this day".
type CalendarDateInput struct {
	Date string `json:"date,omitempty" jsonschema:"optional Gregorian date YYYY-MM-DD; defaults to today"`
	Tz   string `json:"tz,omitempty" jsonschema:"optional IANA timezone (e.g. Asia/Kolkata); defaults to UTC"`
}

func (c CalendarDateInput) toQuery() url.Values {
	q := url.Values{}
	tz := tzOrUTC(c.Tz)
	q.Set("tz", tz)
	q.Set("date", dateOrToday(c.Date, tz))
	return q
}

func registerCalendarMonth(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "calendar_month",
		Description: "Get the Hindu lunar-calendar details for a Gregorian date — the Hindu month (Chaitra, Vaishakha, …) in both Amanta and Purnimanta reckoning, paksha (Shukla/Krishna), tithi number within the month, adhik/kshaya flags, Vikram and Shaka Samvat years, ritu and ayana. One date per call; defaults to today. Use for 'what is the Hindu date today', 'which Hindu month is it', 'Vikram Samvat year now'.",
		Title:       "Hindu Calendar Month",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in CalendarDateInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/calendar/month", in.toQuery())
	})
}

func registerCalendarRitu(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "calendar_ritu",
		Description: "Get the current Hindu Ritu (season) for a date — one of 6 seasons: Vasanta (spring), Grishma (summer), Varsha (monsoon), Sharad (autumn), Hemanta (pre-winter), Shishira (winter). Each Ritu spans 2 solar months. Use for 'what ritu is it now', 'which season in Hindu calendar', 'ritu for June'.",
		Title:       "Hindu Ritu (Season)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in CalendarDateInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/calendar/ritu", in.toQuery())
	})
}

func registerCalendarSamvatsara(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "calendar_samvatsara",
		Description: "Get the Samvatsara (Jupiter-cycle year name) in effect on a date — the 60-year cycle used in Hindu astrology (Prabhava, Vibhava, Shukla, … Akshaya), with the Vikram and Shaka Samvat years. Defaults to today. Use for 'what samvatsara is it', 'Hindu year name', 'Vikram Samvat year'.",
		Title:       "Samvatsara (Hindu Year Name)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in CalendarDateInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/calendar/samvatsara", in.toQuery())
	})
}

type CalendarSolsticesInput struct {
	Year int     `json:"year" jsonschema:"Gregorian year, e.g. 2027"`
	Tz   string  `json:"tz,omitempty" jsonschema:"IANA timezone for local times (default Asia/Kolkata)"`
	Lat  float64 `json:"lat,omitempty" jsonschema:"optional latitude — adds sunrise, sunset and day length on each event date"`
	Lon  float64 `json:"lon,omitempty" jsonschema:"optional longitude (paired with lat)"`
}

func registerCalendarSolstices(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "calendar_solstices",
		Description: "Get the equinoxes and solstices of a year — the exact moment (UTC and local) the tropical Sun reaches 0°, 90°, 180°, 270°, which ayana begins (tropical Dakshinayana at the June solstice, tropical Uttarayana at the December solstice — the panchang's sidereal Uttarayana is Makara Sankranti ~24 days later), and with lat/lon the sunrise, sunset and day length at that place. Use for 'when is the winter solstice', 'longest day of 2027 in Delhi', 'when does Uttarayana start'.",
		Title:       "Equinoxes & Solstices",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in CalendarSolsticesInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		q.Set("year", strconv.Itoa(in.Year))
		if in.Tz != "" {
			q.Set("tz", in.Tz)
		}
		if in.Lat != 0 || in.Lon != 0 {
			q.Set("lat", strconv.FormatFloat(in.Lat, 'f', -1, 64))
			q.Set("lon", strconv.FormatFloat(in.Lon, 'f', -1, 64))
		}
		return callPassthrough(ctx, c, "/v1/calendar/solstices", q)
	})
}

// =====================================================================
// Chart — missing compute tools (6)
// =====================================================================

func registerChartBhavabala(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "chart_bhavabala",
		Description: "Compute Bhava Bala — the six-component strength of each of the 12 houses: Bhavadhipati Bala (lord strength), Bhava Digbala, Bhava Drishti Bala, and more. Identifies which houses are strong/weak in the chart. Use for 'which is my strongest house', 'bhava bala', '10th house strength'.",
		Title:       "Bhava Bala (House Strength)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/chart/bhavabala", in.toQuery())
	})
}

func registerChartCombustion(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "chart_combustion",
		Description: "Check which planets are combust (too close to the Sun) in a birth chart — returns each planet's angular distance from Sun, whether it is combust by classical limits, and combust severity. Use for 'is my Mercury combust', 'combust planets in my chart', 'asta graha'.",
		Title:       "Combust Planets",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/chart/combustion", in.toQuery())
	})
}

func registerChartGrahaYuddha(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "chart_graha_yuddha",
		Description: "Identify Graha Yuddha (planetary war) in a birth chart — occurs when two visible planets are within 1° of each other. Returns the warring pair, winner (the planet with higher ecliptic latitude), loser, and degrees of separation. Use for 'graha yuddha in my chart', 'planetary war', 'which planets are in war'.",
		Title:       "Graha Yuddha (Planetary War)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/chart/graha-yuddha", in.toQuery())
	})
}

func registerChartHouseOccupants(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "chart_house_occupants",
		Description: "List all planets occupying each of the 12 houses in a birth chart — a house-indexed view of the chart (vs planet-indexed from chart_planets). Use for 'what planets are in my 5th house', 'house occupants', 'planets in each bhava'.",
		Title:       "House Occupants",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/chart/house-occupants", in.toQuery())
	})
}

type KPInput struct {
	BirthInput
	Cusp     int    `json:"cusp,omitempty" jsonschema:"optional and ignored: all 12 cusps are always returned (kept for compatibility)"`
	Ayanamsa string `json:"ayanamsa,omitempty" jsonschema:"optional ayanamsa (default lahiri); use krishnamurti for KP work"`
}

func registerChartKPHouseSignificator(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "chart_kp_house_significator",
		Description: "Get KP (Krishnamurti Paddhati) data for all 12 Placidus cusps of a birth chart (20 credits): each cusp's star, sub and sub-sub lords and its significator planets (four KP levels, strongest first), the houses every planet signifies, and the KP 4-step chain of every planet. Used in KP astrology for event analysis and timing. Set ayanamsa to krishnamurti for KP work. Use for 'KP significators for 7th house', 'KP house analysis', 'cuspal sub lord', 'KP 4-step', 'krishnamurti paddhati'.",
		Title:       "KP House Significator",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in KPInput) (*mcp.CallToolResult, any, error) {
		q := in.BirthInput.toQuery()
		if in.Cusp > 0 {
			q.Set("cusp", strconv.Itoa(in.Cusp))
		}
		setIf(q, "ayanamsa", in.Ayanamsa)
		return callPassthrough(ctx, c, "/v1/chart/kp-house-significator", q)
	})
}

type KPSublordInput struct {
	BirthInput
	Planet   string `json:"planet,omitempty" jsonschema:"optional and ignored: every planet is always returned (kept for compatibility)"`
	Ayanamsa string `json:"ayanamsa,omitempty" jsonschema:"optional ayanamsa (default lahiri); use krishnamurti for KP work"`
}

func registerChartKPSublord(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "chart_kp_sublord",
		Description: "Get the KP star lord, sub lord and sub-sub lord of every planet (10 credits), and the KP ruling planets for the given moment and place (day lord, and the star, sign and sub lords of the ascendant and the Moon). Send the moment of the question for KP ruling planets in horary or timing. Set ayanamsa to krishnamurti for KP work. Use for 'KP sublord of Moon', 'star lord and sub lord', 'KP ruling planets', 'KP planet analysis'.",
		Title:       "KP Sublord",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in KPSublordInput) (*mcp.CallToolResult, any, error) {
		q := in.BirthInput.toQuery()
		setIf(q, "planet", in.Planet)
		setIf(q, "ayanamsa", in.Ayanamsa)
		return callPassthrough(ctx, c, "/v1/chart/kp-sublord", q)
	})
}

// =====================================================================
// Dasha (1 tool)
// =====================================================================

func registerDashaYoginiFull(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "dasha_yogini_full",
		Description: "Get the full Yogini Dasha sequence for a birth chart — all 8 Yogini lords (Mangala, Pingala, Dhanya, Bhramari, Bhadrika, Ulka, Siddha, Sankata) with start/end dates across 36 years. Use for 'full yogini dasha timeline', 'all yogini periods', 'yogini dasha from birth'.",
		Title:       "Yogini Dasha Full Timeline",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/dasha/yogini", in.toQuery())
	})
}

// =====================================================================
// Festivals (1 tool)
// =====================================================================

type FestivalsOnDateInput struct {
	Date        string  `json:"date" jsonschema:"date to query in YYYY-MM-DD format"`
	Lat         float64 `json:"lat,omitempty" jsonschema:"observer latitude in decimal degrees — vrat dates depend on local sunrise/moonrise; defaults to New Delhi"`
	Lon         float64 `json:"lon,omitempty" jsonschema:"observer longitude in decimal degrees; defaults to New Delhi"`
	Tz          string  `json:"tz,omitempty" jsonschema:"IANA timezone for the civil date (e.g. Asia/Kolkata); defaults to Asia/Kolkata"`
	Locale      string  `json:"locale,omitempty" jsonschema:"response language: en (default), hi, mr, te, ta, kn, ml, gu, bn, pa"`
	MonthSystem string  `json:"month_system,omitempty" jsonschema:"'purnimanta' (default) or 'amanta' month naming"`
}

func registerFestivalsOnDate(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "festivals_on_date",
		Description: "List everything observed on a specific date at a location — festivals, vrats, Ekadashi (smarta/Vaishnava), Pradosh, Purnima, Amavasya, Sankranti, jayantis, eclipses — each with the windows a panchang prints (moonrise for Karwa Chauth/Sankashti, pradosh kaal, Ekadashi parana). Use for 'what festival is today', 'which vrat is on 15 July 2026', 'is there any festival tomorrow in Toronto'. Names come back in the `locale` language.",
		Title:       "Festivals on a Specific Date",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in FestivalsOnDateInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		q.Set("date", in.Date)
		if in.Lat != 0 || in.Lon != 0 {
			q.Set("lat", strconv.FormatFloat(in.Lat, 'f', -1, 64))
			q.Set("lon", strconv.FormatFloat(in.Lon, 'f', -1, 64))
		}
		if in.Tz != "" {
			q.Set("tz", in.Tz)
		}
		if in.Locale != "" {
			q.Set("locale", in.Locale)
		}
		if in.MonthSystem != "" {
			q.Set("month_system", in.MonthSystem)
		}
		return callPassthrough(ctx, c, "/v1/festivals/on-date", q)
	})
}

type FestivalsVratInput struct {
	Year        int     `json:"year" jsonschema:"Gregorian year, e.g. 2027"`
	Type        string  `json:"type" jsonschema:"observance family, comma-separated for several: ekadashi | parana | pradosh | sankashti | vinayaka | purnima | amavasya | chandra_darshana | masik_shivaratri | durgashtami | kalashtami | skanda_shashthi | karthigai | shraddha | janmashtami | sankranti | satyanarayana | bhanu_saptami | eclipse"`
	Lat         float64 `json:"lat,omitempty" jsonschema:"observer latitude (dates depend on local sunrise/moonrise); defaults to New Delhi"`
	Lon         float64 `json:"lon,omitempty" jsonschema:"observer longitude; defaults to New Delhi"`
	Tz          string  `json:"tz,omitempty" jsonschema:"IANA timezone; defaults to Asia/Kolkata"`
	Locale      string  `json:"locale,omitempty" jsonschema:"response language: en (default), hi, mr, te, ta, kn, ml, gu, bn, pa"`
	MonthSystem string  `json:"month_system,omitempty" jsonschema:"'purnimanta' (default) or 'amanta'"`
}

func registerFestivalsVrat(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "festivals_vrat",
		Description: "Year-wise Vrat & Upavas lists — every Ekadashi of the year (smarta + Vaishnava/Gauna, with parana windows), every Pradosh (named by weekday), Sankashti/Vinayaka Chaturthi, Purnima, Amavasya, Chandra Darshana, Masik Shivaratri, Durgashtami, Kalashtami, Skanda Shashthi, Masik Karthigai, Shraddha dates (all 16 Pitru Paksha tithis), Janmashtami (Smarta and ISKCON), Sankranti, Satyanarayana Puja or eclipses — at a location. Use for 'all Ekadashi dates in 2027', 'pradosh vrat list this year in London', 'shraddha dates 2027'. Names come back in the `locale` language.",
		Title:       "Vrat & Upavas Dates (Year)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in FestivalsVratInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		q.Set("year", strconv.Itoa(in.Year))
		q.Set("type", in.Type)
		if in.Lat != 0 || in.Lon != 0 {
			q.Set("lat", strconv.FormatFloat(in.Lat, 'f', -1, 64))
			q.Set("lon", strconv.FormatFloat(in.Lon, 'f', -1, 64))
		}
		if in.Tz != "" {
			q.Set("tz", in.Tz)
		}
		if in.Locale != "" {
			q.Set("locale", in.Locale)
		}
		if in.MonthSystem != "" {
			q.Set("month_system", in.MonthSystem)
		}
		return callPassthrough(ctx, c, "/v1/festivals/vrat", q)
	})
}

// =====================================================================
// Geo (2 tools)
// =====================================================================

type GeoSearchInput struct {
	Q     string `json:"q" jsonschema:"city or place name to search (e.g. 'Mumbai', 'New Delhi', 'Varanasi')"`
	Limit int    `json:"limit,omitempty" jsonschema:"max results to return (1–20, default 10)"`
	Cc    string `json:"cc,omitempty" jsonschema:"optional ISO-3166-1 alpha-2 country code to narrow results (e.g. 'IN', 'US')"`
}

func registerGeoSearch(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "geo_search",
		Description: "Search for a city or place by name — returns matching locations with latitude, longitude, state/province, country, and IANA timezone. Use when the user mentions a city name and you need coordinates for chart or panchang computations. Use for 'where is Nashik', 'coordinates of Jaipur', 'find city lat lon'.",
		Title:       "Geo Search (City → Coordinates)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in GeoSearchInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		q.Set("q", in.Q)
		if in.Limit > 0 {
			q.Set("limit", strconv.Itoa(in.Limit))
		}
		if in.Cc != "" {
			q.Set("cc", in.Cc)
		}
		return callPassthrough(ctx, c, "/v1/geo/search", q)
	})
}

type GeoTimezoneInput struct {
	Lat float64 `json:"lat" jsonschema:"latitude in decimal degrees"`
	Lon float64 `json:"lon" jsonschema:"longitude in decimal degrees"`
}

func registerGeoTimezone(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "geo_timezone",
		Description: "Get the IANA timezone for a latitude/longitude — returns timezone name (e.g. Asia/Kolkata), UTC offset, and current DST status. Use before calling any chart/panchang endpoint when you only have coordinates without an explicit timezone. Use for 'what timezone is at these coordinates', 'timezone for lat/lon'.",
		Title:       "Geo Timezone Lookup",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in GeoTimezoneInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		q.Set("lat", strconv.FormatFloat(in.Lat, 'f', -1, 64))
		q.Set("lon", strconv.FormatFloat(in.Lon, 'f', -1, 64))
		return callPassthrough(ctx, c, "/v1/geo/timezone", q)
	})
}

// =====================================================================
// Milan — remaining compatibility tools (8)
// =====================================================================

func registerMilanDashaSync(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "milan_dasha_sync",
		Description: "Get the Vimshottari Mahadasha each partner is running now, when each ends and whether the two overlap. With timeline=true it adds both partners' Mahadasha/Antardasha periods on one aligned timeline (from, years: default 10, max 30); with marriage_windows=true each span is tagged favourable, neutral or avoid for marriage with reason ids (7th lord, Venus or Jupiter Antardasha favourable; Rahu/Ketu or 6th/8th/12th lord avoid). Each partner's dates match dasha_vimshottari_full. Data, not a muhurta. Use for 'dasha compatibility', 'when is a good period for our marriage', 'dasha sync for marriage'.",
		Title:       "Milan Dasha Sync",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in MilanDashaSyncInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/milan/dasha-sync", in.toQuery())
	})
}

func registerMilanDhanYog(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "milan_dhan_yog",
		Description: "Check Dhan Yog (wealth yoga) for a single person's chart — assesses 2nd/11th house lord strength and Jupiter placement for prosperity. Use for 'dhan yog in my chart', 'wealth yoga', 'financial yoga analysis'.",
		Title:       "Milan Dhan Yog",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/milan/dhan-yog", birthPrefixQuery(in))
	})
}

func registerMilanLongevity(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "milan_longevity",
		Description: "Assess longevity for a single person's chart — classical analysis of lagna, 8th house, and Moon sign longevity indicators. Use for 'longevity in my chart', 'ayush analysis', 'lifespan indicators'.",
		Title:       "Milan Longevity",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/milan/longevity", birthPrefixQuery(in))
	})
}

func registerMilanMahendra(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "milan_mahendra",
		Description: "Check Mahendra Koota — the 4th additional compatibility factor beyond Ashtakoota. Counts from bride's nakshatra to groom's in multiples of 4, 13, 22 etc. A positive result indicates the groom will protect and provide for the bride. Use for 'mahendra koota', 'mahendra compatibility'.",
		Title:       "Milan Mahendra Koota",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in AshtakootaInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/milan/mahendra", boyGirlQuery(in))
	})
}

func registerMilanNavamsaCompat(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "milan_navamsa_compat",
		Description: "Check Navamsa compatibility — compares the D9 (Navamsa) chart placements of both partners for deeper marriage harmony beyond the D1 chart. Assesses 7th house navamsa lord synergy and mutual aspect in the navamsa. Use for 'navamsa compatibility', 'D9 chart matching', 'deeper marriage compatibility'.",
		Title:       "Milan Navamsa Compatibility",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in AshtakootaInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/milan/navamsa-compat", boyGirlQuery(in))
	})
}

func registerMilanSantanYog(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "milan_santan_yog",
		Description: "Check Santan Yog for a single person's chart — assesses 5th house lord and Jupiter placement to indicate prospects for children. Use for 'santan yog in my chart', 'children prospects', 'progeny yoga'.",
		Title:       "Milan Santan Yog (Progeny)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/milan/santan-yog", birthPrefixQuery(in))
	})
}

func registerMilanShaniDosha(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "milan_shani_dosha",
		Description: "Check Shani Dosha for a single person's chart — Saturn in 1st, 4th, 7th, 10th, or 12th house from lagna. Returns dosha presence, which house, and cancellation rules. Use for 'do I have shani dosha', 'Saturn affliction in my chart', 'is my shani dosha cancelled'.",
		Title:       "Milan Shani Dosha",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/milan/shani-dosha", birthPrefixQuery(in))
	})
}

func registerMilanStreeDirgha(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "milan_stree_dirgha",
		Description: "Check Stree Dirgha — the distance from bride's nakshatra to groom's must be more than 9 nakshatras for a beneficial match (indicates the groom will lead a longer, more prosperous life than the bride expected). Use for 'stree dirgha', 'nakshatra distance check', 'bride groom nakshatra compatibility'.",
		Title:       "Milan Stree Dirgha",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in AshtakootaInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/milan/stree-dirgha", boyGirlQuery(in))
	})
}

// =====================================================================
// Muhurta — remaining 8 tools
// =====================================================================

type ChandraBalaInput struct {
	Lat           float64 `json:"lat" jsonschema:"observer latitude in decimal degrees"`
	Lon           float64 `json:"lon" jsonschema:"observer longitude in decimal degrees"`
	Date          string  `json:"date" jsonschema:"date to evaluate in YYYY-MM-DD"`
	Time          string  `json:"time" jsonschema:"time in HH:MM 24-hour format"`
	Tz            string  `json:"tz" jsonschema:"IANA timezone (e.g. Asia/Kolkata)"`
	BirthMoonSign int     `json:"birth_moon_sign" jsonschema:"natal Moon sign index 0-11 (0=Aries, 1=Taurus … 11=Pisces)"`
}

func registerMuhurtaChandraBala(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "muhurta_chandra_bala",
		Description: "Compute Chandra Bala — the Moon's strength relative to a person's natal Moon sign on a given date. Score 1–6 based on the Moon's position (1st=Janma, 2nd=Sampat, etc.). Used for personal muhurta selection. Use for 'is today good for my Moon sign', 'chandra bala today', 'Moon strength for my rashi'.",
		Title:       "Muhurta Chandra Bala",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ChandraBalaInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		q.Set("lat", strconv.FormatFloat(in.Lat, 'f', -1, 64))
		q.Set("lon", strconv.FormatFloat(in.Lon, 'f', -1, 64))
		q.Set("date", in.Date)
		q.Set("time", in.Time)
		q.Set("tz", in.Tz)
		q.Set("birth_moon_sign", strconv.Itoa(in.BirthMoonSign))
		return callPassthrough(ctx, c, "/v1/muhurta/chandra-bala", q)
	})
}

func registerMuhurtaGrahaPravesh(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "muhurta_graha_pravesh",
		Description: "Score how auspicious a specific date (and optional time) is for a housewarming (griha pravesh) at a location — returns a 0-100 score, a grade, and the factor breakdown. prohibited_by lists the classical prohibitions that apply (an unsuitable tithi or nakshatra, ayana, Guru or Shukra asta, adhika masa, Bhadra, Vyatipata or Vaidhriti yoga); when it is not empty the grade is inauspicious and is_acceptable is false whatever the score. Evaluates ONE date per call; to search a range use muhurta_best_time with purpose=graha_pravesh. Use for 'is this date good for griha pravesh', 'housewarming muhurta check'.",
		Title:       "Griha Pravesh Muhurta",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in MuhurtaDateInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/muhurta/graha-pravesh", in.toQuery())
	})
}

func registerMuhurtaPanchakaRahita(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "muhurta_panchaka_rahita",
		Description: "Check whether a specific date (and optional time) is free of Panchaka dosha (panchaka rahita) — the Moon in Aquarius or Pisces (second half of Dhanishtha to the end of Revati). Panchaka restricts a few acts, travel to the South among them; it is not a general prohibition on every undertaking. Evaluates ONE date per call. Use for 'is this time panchaka rahita', 'panchaka check for a muhurta'.",
		Title:       "Panchaka Rahita (Panchaka-Free Windows)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in MuhurtaDateInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/muhurta/panchaka-rahita", in.toQuery())
	})
}

func registerMuhurtaSarvarthaSiddhi(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "muhurta_sarvartha_siddhi",
		Description: "Check whether Sarvartha Siddhi Yoga (the weekday-nakshatra combination considered auspicious for all purposes) is present on a specific date. Evaluates ONE date per call. Use for 'is there sarvartha siddhi yoga on this date', 'all-purpose auspicious day check'.",
		Title:       "Sarvartha Siddhi Yoga",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in MuhurtaDateInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/muhurta/sarvartha-siddhi", in.toQuery())
	})
}

func registerMuhurtaShubhaYoga(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "muhurta_shubha_yoga",
		Description: "List the auspicious yogas (Amrit Siddhi, Ravi Pushya, Guru Pushya, Dwipushkar, Tripushkar and similar) present on a specific date. Evaluates ONE date per call. Use for 'any shubha yoga on this date', 'is today Guru Pushya'.",
		Title:       "Shubha Yoga Windows",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in MuhurtaDateInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/muhurta/shubha-yoga", in.toQuery())
	})
}

type TaraBalaInput struct {
	Lat      float64 `json:"lat" jsonschema:"observer latitude in decimal degrees"`
	Lon      float64 `json:"lon" jsonschema:"observer longitude in decimal degrees"`
	Date     string  `json:"date" jsonschema:"date to evaluate in YYYY-MM-DD"`
	Time     string  `json:"time" jsonschema:"time in HH:MM 24-hour format"`
	Tz       string  `json:"tz" jsonschema:"IANA timezone (e.g. Asia/Kolkata)"`
	BirthNak int     `json:"birth_nak" jsonschema:"natal nakshatra index 0-26 (0=Ashwini, 1=Bharani … 26=Revati)"`
}

func registerMuhurtaTaraBala(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "muhurta_tara_bala",
		Description: "Compute Tara Bala score for a given date relative to a person's birth nakshatra — rates the day's Moon nakshatra as Janma/Sampat/Vipat/Kshema/Pratyak/Sadhana/Vadha/Mitra/Param-Mitra. Used for personalized muhurta selection. Use for 'is today good for my nakshatra', 'tara bala score', 'which day is good for my birth nakshatra'.",
		Title:       "Muhurta Tara Bala",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in TaraBalaInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		q.Set("lat", strconv.FormatFloat(in.Lat, 'f', -1, 64))
		q.Set("lon", strconv.FormatFloat(in.Lon, 'f', -1, 64))
		q.Set("date", in.Date)
		q.Set("time", in.Time)
		q.Set("tz", in.Tz)
		q.Set("birth_nak", strconv.Itoa(in.BirthNak))
		return callPassthrough(ctx, c, "/v1/muhurta/tara-bala", q)
	})
}

func registerMuhurtaVyapar(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "muhurta_vyapar",
		Description: "Score how auspicious a specific date (and optional time) is for starting a business or opening a shop (vyapar) at a location — returns a 0-100 score, a grade, and the factor breakdown. Evaluates ONE date per call; to search a range use muhurta_best_time with purpose=vyapar. Use for 'is this date good to open my shop', 'business start muhurta check'.",
		Title:       "Vyapar (Business) Muhurta",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in MuhurtaDateInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/muhurta/vyapar", in.toQuery())
	})
}

// MuhurtaYatraInput adds the optional direction of travel. It has no
// default: without it the API makes no Disha Shool check.
type MuhurtaYatraInput struct {
	MuhurtaDateInput
	Direction string `json:"direction,omitempty" jsonschema:"optional direction of travel: N, NE, E, SE, S, SW, W or NW (full names such as north or south-east are also accepted); with it the weekday's Disha Shool is checked, without it there is no direction check"`
}

func registerMuhurtaYatra(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "muhurta_yatra",
		Description: "Score how auspicious a specific date (and optional time) is for starting a journey (yatra) from a location — returns a 0-100 score, a grade, and the factor breakdown; with a direction it also checks the weekday's disha shool. Evaluates ONE date per call; to search a range use muhurta_best_time with purpose=yatra. Use for 'is this a good day to travel', 'can I travel north on Monday', 'yatra muhurta check'.",
		Title:       "Yatra (Travel) Muhurta",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in MuhurtaYatraInput) (*mcp.CallToolResult, any, error) {
		q := in.MuhurtaDateInput.toQuery()
		setIf(q, "direction", in.Direction)
		return callPassthrough(ctx, c, "/v1/muhurta/yatra", q)
	})
}

// =====================================================================
// Numerology — individual numbers (5 tools)
// =====================================================================

type NumerologyNameInput struct {
	Name string `json:"name" jsonschema:"full name as written on official documents"`
	Lang string `json:"lang,omitempty" jsonschema:"response language: en (default), hi, mr, te, ta, kn, ml, gu, bn, pa"`
}

type NumerologyDobInput struct {
	Dob  string `json:"dob" jsonschema:"date of birth in YYYY-MM-DD format"`
	Lang string `json:"lang,omitempty" jsonschema:"response language: en (default), hi, mr, te, ta, kn, ml, gu, bn, pa"`
}

func numerologyNameQuery(in NumerologyNameInput) url.Values {
	q := url.Values{}
	q.Set("name", in.Name)
	if in.Lang != "" {
		q.Set("lang", in.Lang)
	}
	return q
}

func numerologyDobQuery(in NumerologyDobInput) url.Values {
	q := url.Values{}
	q.Set("dob", in.Dob)
	if in.Lang != "" {
		q.Set("lang", in.Lang)
	}
	return q
}

func registerNumerologyDriver(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "numerology_driver",
		Description: "Compute the Mulank / Driver number — the single-digit number derived from the day of birth (1–31, reduced to 1–9, preserving 11/22/33). The Driver represents personality, instinct, and primary nature. Use for 'what is my driver number', 'mulank', 'date of birth number'.",
		Title:       "Numerology Driver (Mulank)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in NumerologyDobInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/numerology/driver", numerologyDobQuery(in))
	})
}

func registerNumerologyConductor(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "numerology_conductor",
		Description: "Compute the Bhagyank / Conductor number — derived from the full date of birth (DD+MM+YYYY reduced to a single digit). The Conductor governs destiny, life path, and fortune. Use for 'what is my bhagyank', 'life path number', 'conductor number', 'destiny from date of birth'.",
		Title:       "Numerology Conductor (Bhagyank)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in NumerologyDobInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/numerology/conductor", numerologyDobQuery(in))
	})
}

func registerNumerologySoul(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "numerology_soul",
		Description: "Compute the Soul Urge number — derived from the vowels of the full name. Reveals inner motivation, deepest desires, and what truly drives a person at soul level. Use for 'soul urge number', 'heart's desire', 'inner motivation number', 'vowel number from name'.",
		Title:       "Numerology Soul Urge",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in NumerologyNameInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/numerology/soul", numerologyNameQuery(in))
	})
}

func registerNumerologyPersonality(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "numerology_personality",
		Description: "Compute the Personality number — derived from the consonants of the full name. Represents the outer personality, how others perceive you, and the mask you present to the world. Use for 'personality number', 'consonant number', 'how others see me numerology'.",
		Title:       "Numerology Personality",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in NumerologyNameInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/numerology/personality", numerologyNameQuery(in))
	})
}

func registerNumerologyDestiny(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "numerology_destiny",
		Description: "Compute the Destiny number — derived from all letters of the full name (vowels + consonants). Represents life purpose, talents, and the path you are meant to fulfil. Use for 'destiny number', 'expression number', 'full name number', 'life purpose number'.",
		Title:       "Numerology Destiny",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in NumerologyNameInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/numerology/destiny", numerologyNameQuery(in))
	})
}

// =====================================================================
// Panchang — remaining 2 tools
// =====================================================================

func registerPanchangHoraDinman(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "panchang_hora_dinman",
		Description: "Get the Dinman (day length) and Ratriман (night length) for a date — the exact duration of daytime from sunrise to sunset and nighttime from sunset to next sunrise, in ghatis (1 ghati = 24 minutes). Used in muhurta calculations. Use for 'day length today', 'dinman ratriман', 'how long is the day', 'ghati duration'.",
		Title:       "Hora Dinman (Day/Night Duration)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in PanchangAtInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/panchang/hora-dinman", in.toQuery())
	})
}

func registerPanchangSankranti(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "panchang_sankranti",
		Description: "Find the next solar Sankranti (the Sun's entry into a sidereal sign) on or after a date — returns the sign entered, the exact local and UTC moment, and flags for Makar Sankranti and Mesha Sankranti (solar new year). Defaults to today; call again with a later date to walk through the year. Use for 'when is Makar Sankranti', 'next sankranti', 'when does the Sun enter Scorpio'.",
		Title:       "Sankranti (Solar Ingress) Calendar",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in CalendarDateInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/panchang/sankranti", in.toQuery())
	})
}

// =====================================================================
// Planet-moments — remaining 2 tools
// =====================================================================

type PlanetDateInput struct {
	Planet string `json:"planet" jsonschema:"planet name: Sun, Moon, Mars, Mercury, Jupiter, Venus, Saturn, Rahu, Ketu"`
	Date   string `json:"date,omitempty" jsonschema:"optional date YYYY-MM-DD; defaults to today"`
	Tz     string `json:"tz,omitempty" jsonschema:"optional IANA timezone for the date (e.g. Asia/Kolkata); defaults to UTC"`
}

func registerPlanetCombustionWindow(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "planet_combustion_window",
		Description: "Find the next combustion window of a planet on or after a date — when the planet is too close to the Sun (within classical combust limits) and loses strength. Defaults to searching from today. Use for 'when is Mercury combust next', 'combustion dates for Venus', 'when does Mars come out of combustion'.",
		Title:       "Planet Combustion Window",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in PlanetWindowInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/planet-moments/combustion-window", in.toQuery())
	})
}

func registerPlanetSpeed(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "planet_speed",
		Description: "Get the current speed and motion state of a planet — degrees per day, whether it is direct/retrograde/stationary, and its speed relative to mean motion. Use for 'how fast is Jupiter moving', 'is Saturn stationary', 'planet speed today', 'graha gati'.",
		Title:       "Planet Speed & Motion",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in PlanetDateInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		tz := tzOrUTC(in.Tz)
		q.Set("planet", in.Planet)
		q.Set("tz", tz)
		q.Set("date", dateOrToday(in.Date, tz))
		return callPassthrough(ctx, c, "/v1/planet-moments/speed", q)
	})
}

// =====================================================================
// Prashna — remaining 4 tools
// =====================================================================

func registerPrashnaArudha(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "prashna_arudha",
		Description: "Compute the Arudha Lagna of a Prashna chart — the perceived image/manifestation of the question's subject. Used in KP and Jaimini Prashna for nuanced prediction beyond the basic yes/no. Use for 'prashna arudha lagna', 'horary chart arudha', 'prashna image lagna'.",
		Title:       "Prashna Arudha Lagna",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in PrashnaInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/prashna/arudha", in.toQuery())
	})
}

func registerPrashnaChart(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "prashna_chart",
		Description: "Cast the full Prashna (horary) chart for the moment a question is asked — returns lagna, all planet placements, houses, and panchang at the moment of the question. Use when you need the complete chart data for detailed horary analysis, not just the yes/no answer. Use for 'prashna kundli', 'horary chart', 'prashna chart details'.",
		Title:       "Prashna Chart",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in PrashnaInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/prashna/chart", in.toQuery())
	})
}

func registerPrashnaLagnaLord(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "prashna_lagna_lord",
		Description: "Get the lagna lord analysis for a Prashna chart — where the lagna lord is placed, its strength, and what it indicates about the querent's situation and chances of success. Use for 'prashna lagna lord', 'horary lagna lord analysis', 'prashna ascendant lord'.",
		Title:       "Prashna Lagna Lord",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in PrashnaInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/prashna/lagna-lord", in.toQuery())
	})
}

func registerPrashnaSignificators(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "prashna_significators",
		Description: "Get the KP significators for a Prashna chart — lists planets significating the houses relevant to the question (e.g. houses 2, 6, 10, 11 for job questions). Used for KP horary timing and prediction. Use for 'prashna significators', 'KP horary significators', 'which planets significate my question'.",
		Title:       "Prashna KP Significators",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in PrashnaHouseInput) (*mcp.CallToolResult, any, error) {
		q := in.PrashnaInput.toQuery()
		q.Set("house", strconv.Itoa(in.House))
		return callPassthrough(ctx, c, "/v1/prashna/significators", q)
	})
}

// =====================================================================
// Transit — remaining 6 tools
// =====================================================================

func registerTransitAshtakavarga(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "transit_ashtakavarga",
		Description: "Score current planetary transits against a natal chart using Ashtakavarga — shows which houses transiting planets are moving through and how many benefic points those signs have in the natal chart. High-point transits are favourable; low-point are challenging. Use for 'ashtakavarga transit today', 'is this transit good for me', 'transit ashtakavarga score'.",
		Title:       "Transit Ashtakavarga",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/transit/ashtakavarga", dualQuery(in, "", ""))
	})
}

func registerTransitDoubleTransit(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "transit_double_transit",
		Description: "Compute Double Transit (Jupiter-Saturn-Rahu joint transit) analysis — the classical technique where an event manifests only when Jupiter AND Saturn both transit houses connected to a natal significator simultaneously. Used for timing major life events (marriage, career change, relocation). Use for 'double transit analysis', 'Jupiter Saturn transit together', 'when will I get married by double transit'.",
		Title:       "Double Transit Analysis",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/transit/double-transit", dualQuery(in, "", ""))
	})
}

type SmallPanotiInput struct {
	BirthInput
	OnDate string `json:"on_date,omitempty" jsonschema:"optional date to evaluate for, YYYY-MM-DD; defaults to today"`
}

func registerTransitSmallPanoti(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "transit_small_panoti",
		Description: "Check whether a person is currently in Small Panoti (Ashtama Shani) — the 2.5-year Saturn transit through the 8th house from natal Moon, considered challenging. Returns status, start/end dates, and intensity. Use for 'is Saturn in my 8th house', 'ashtama shani', 'small panoti status', 'kantaka shani'.",
		Title:       "Small Panoti (Ashtama Shani)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in SmallPanotiInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/transit/small-panoti", dualQuery(in.BirthInput, in.OnDate, ""))
	})
}

func registerTransitSmallPanotiHistory(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "transit_small_panoti_history",
		Description: "Get the complete history and future windows of Small Panoti (Ashtama Shani) for a natal chart — all past and upcoming 2.5-year periods when Saturn transits the 8th house from natal Moon. Use for 'all my ashtama shani periods', 'small panoti history', 'when was my last small panoti'.",
		Title:       "Small Panoti History & Future",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/transit/small-panoti/history", birthPrefixQuery(in))
	})
}

func registerTransitTarabala(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "transit_tarabala",
		Description: "Compute Tara Bala for today's transiting Moon relative to a natal chart — rates the day as Janma/Sampat/Vipat/Kshema/Pratyak/Sadhana/Vadha/Mitra/Param-Mitra tara. Used to personalize daily muhurta. Use for 'tara bala today for my chart', 'is today's Moon good for me', 'tarabala transit'.",
		Title:       "Transit Tara Bala",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/transit/tarabala", dualQuery(in, "", ""))
	})
}

func registerTransitVedha(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "transit_vedha",
		Description: "Check Vedha (transit obstruction) for a natal chart — certain house transits are blocked (vedha'd) by another planet transiting a specific opposing house simultaneously. Returns which transits are obstructed by Vedha right now. Use for 'vedha today', 'transit obstruction', 'which planet transit is blocked by vedha'.",
		Title:       "Transit Vedha (Obstruction)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in BirthInput) (*mcp.CallToolResult, any, error) {
		return callPassthrough(ctx, c, "/v1/transit/vedha", dualQuery(in, "", ""))
	})
}

// =====================================================================
// Varshaphal — remaining 4 tools
// =====================================================================

func registerVarshaphalLord(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "varshaphal_lord",
		Description: "Get the Varsha Lord (Varshesha, year ruler) for an annual chart, chosen by the Tajika Panchadhikari rule from the five office-bearers (Munthesh, Janmesh, Varsha Lagnesh, Trirashipati, Dina/Ratripati); the response also lists the candidates and the hora lord of the return. The Varsha Lord strongly influences the themes of the solar-return year. Use for 'varsha lord 2026', 'year ruler annual chart', 'who rules my varshaphal year'.",
		Title:       "Varshaphal Lord (Year Ruler)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in VarshaphalInput) (*mcp.CallToolResult, any, error) {
		q := in.BirthInput.toQuery()
		q.Set("year", strconv.Itoa(in.Year))
		return callPassthrough(ctx, c, "/v1/varshaphal/lord", q)
	})
}

func registerVarshaphalMuntha(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "varshaphal_muntha",
		Description: "Get Muntha placement for a Varshaphal year — Muntha moves one sign per year from birth lagna and its house position in the annual chart is a key indicator of the year's themes. Muntha in 1st/5th/9th/10th is favourable; 6th/8th/12th is challenging. Use for 'muntha 2026', 'varshaphal muntha placement', 'muntha in which house this year'.",
		Title:       "Varshaphal Muntha",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in VarshaphalInput) (*mcp.CallToolResult, any, error) {
		q := in.BirthInput.toQuery()
		q.Set("year", strconv.Itoa(in.Year))
		return callPassthrough(ctx, c, "/v1/varshaphal/muntha", q)
	})
}

func registerVarshaphalSolarReturnJD(s *mcp.Server, c *apiClient) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "varshaphal_solar_return_jd",
		Description: "Get the precise Julian Day (JD) and calendar datetime of the solar return for a given year — the exact moment the Sun returns to its natal longitude. This is the true astrological birthday and the foundation of all Varshaphal calculations. Use for 'exact solar return time 2026', 'varshaphal solar return JD', 'true birthday moment'.",
		Title:       "Varshaphal Solar Return JD",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in VarshaphalInput) (*mcp.CallToolResult, any, error) {
		q := in.BirthInput.toQuery()
		q.Set("year", strconv.Itoa(in.Year))
		return callPassthrough(ctx, c, "/v1/varshaphal/solar-return-jd", q)
	})
}

func registerVarshaphalYoga(s *mcp.Server, c *apiClient) {
	addLocalizedTool(s, &mcp.Tool{
		Name:        "varshaphal_yoga",
		Description: "Get Tajika Yogas in the Varshaphal annual chart — Ikkaval, Induvara, Ithasala, Ishrafa, Nakta, Yamaya, Manau, Khallasara, Duphali-Kuttha, and other Tajika aspect-based yogas that indicate the tone of the solar-return year. Use for 'varshaphal yogas 2026', 'tajika yogas annual chart', 'annual chart yoga analysis'.",
		Title:       "Varshaphal Yogas (Tajika)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in VarshaphalInput) (*mcp.CallToolResult, any, error) {
		q := in.BirthInput.toQuery()
		q.Set("year", strconv.Itoa(in.Year))
		return callPassthrough(ctx, c, "/v1/varshaphal/yoga", q)
	})
}
