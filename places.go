package main

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
	"unicode"
)

const geoRoot = "https://geocoding-api.open-meteo.com/v1/"
const forecastRoot = "https://api.open-meteo.com/v1/forecast?"

var publicName = regexp.MustCompile(`^[\pL\pM][\pL\pM .’'(),-]{1,89}$`)
var japaneseTown = regexp.MustCompile(`^[\p{Han}\p{Hiragana}\p{Katakana}]+$`)
var koreanTown = regexp.MustCompile(`^\p{Hangul}+$`)
var isoLanguage = regexp.MustCompile(`^[a-zA-Z]{2}$`)
var isoCountry = regexp.MustCompile(`^[A-Z]{2}$`)

type place struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Country    string   `json:"country"`
	Code       string   `json:"country_code"`
	Region     string   `json:"admin1,omitempty"`
	District   string   `json:"admin2,omitempty"`
	Kind       string   `json:"feature_code"`
	Timezone   string   `json:"timezone"`
	Latitude   *float64 `json:"latitude"`
	Longitude  *float64 `json:"longitude"`
	Population int64    `json:"population,omitempty"`
}

func (p place) valid() bool {
	return p.ID > 0 && len(p.Name) > 0 && len(p.Name) <= 300 && p.Latitude != nil && p.Longitude != nil &&
		*p.Latitude >= -90 && *p.Latitude <= 90 && *p.Longitude >= -180 && *p.Longitude <= 180 &&
		p.Timezone != "" && p.Timezone != "Local" && isoCountry.MatchString(p.Code)
}

type outlook struct {
	Timezone string `json:"timezone"`
	Current  struct {
		Time string   `json:"time"`
		Temp *float64 `json:"temperature_2m"`
		Code *int     `json:"weather_code"`
	} `json:"current"`
	CurrentUnits map[string]string `json:"current_units"`
	Units        map[string]string `json:"daily_units"`
	Days         struct {
		Dates []string   `json:"time"`
		Max   []*float64 `json:"temperature_2m_max"`
		Min   []*float64 `json:"temperature_2m_min"`
		Rain  []*float64 `json:"precipitation_probability_max"`
		Wind  []*float64 `json:"wind_speed_10m_max"`
		Code  []*int     `json:"weather_code"`
		Dawn  []*string  `json:"sunrise"`
		Dusk  []*string  `json:"sunset"`
	} `json:"daily"`
}

// Only the selected public place is sent to the forecast service. Verify the
// local calendar and units before joining parallel arrays by date.
func (v outlook) daily(p place, days int, now time.Time) ([]M, error) {
	loc, err := time.LoadLocation(p.Timezone)
	if err != nil || v.Timezone != p.Timezone {
		return nil, fmt.Errorf("forecast timezone mismatch")
	}
	for key, unit := range map[string]string{"temperature_2m_max": "°C", "temperature_2m_min": "°C", "precipitation_probability_max": "%", "wind_speed_10m_max": "km/h", "weather_code": "wmo code", "sunrise": "iso8601", "sunset": "iso8601", "time": "iso8601"} {
		if v.Units[key] != unit {
			return nil, fmt.Errorf("invalid forecast units")
		}
	}
	d := v.Days
	for _, n := range []int{len(d.Dates), len(d.Max), len(d.Min), len(d.Rain), len(d.Wind), len(d.Code), len(d.Dawn), len(d.Dusk)} {
		if n != days {
			return nil, fmt.Errorf("incomplete forecast")
		}
	}
	rows := []M{}
	for i, date := range d.Dates {
		if date != now.In(loc).AddDate(0, 0, i).Format(time.DateOnly) {
			return nil, fmt.Errorf("unexpected forecast date")
		}
		if d.Min[i] != nil && d.Max[i] != nil && *d.Min[i] > *d.Max[i] || d.Rain[i] != nil && (*d.Rain[i] < 0 || *d.Rain[i] > 100) || d.Wind[i] != nil && *d.Wind[i] < 0 {
			return nil, fmt.Errorf("inconsistent forecast")
		}
		for _, s := range []*string{d.Dawn[i], d.Dusk[i]} {
			if s != nil {
				if _, err := time.Parse("2006-01-02T15:04", *s); err != nil {
					return nil, fmt.Errorf("invalid solar time")
				}
			}
		}
		// During polar night providers can encode both events at midnight.
		dawn, dusk := solarTimes(date, d.Dawn[i], d.Dusk[i])
		rows = append(rows, M{"date": date, "low_c": d.Min[i], "high_c": d.Max[i], "precipitation_probability_max_pct": d.Rain[i], "wind_max_kmh": d.Wind[i], "weather_code": d.Code[i], "sunrise": dawn, "sunset": dusk})
	}
	return rows, nil
}

func solarTimes(date string, dawn, dusk *string) (*string, *string) {
	if dawn != nil && dusk != nil && *dawn == *dusk {
		return nil, nil
	}
	if dawn != nil && !strings.HasPrefix(*dawn, date+"T") {
		dawn = nil
	}
	if dusk != nil && !strings.HasPrefix(*dusk, date+"T") {
		dusk = nil
	}
	return dawn, dusk
}

type placeQuota struct {
	sync.Mutex
	calls []time.Time
}

func (q *placeQuota) reserve(now time.Time, n int) bool {
	q.Lock()
	defer q.Unlock()
	for len(q.calls) > 0 && now.Sub(q.calls[0]) >= 24*time.Hour {
		q.calls = q.calls[1:]
	}
	for period, limit := range map[time.Duration]int{time.Minute: 100, time.Hour: 2400, 24 * time.Hour: 8000} {
		if i := len(q.calls) + n - limit - 1; i >= 0 && now.Sub(q.calls[i]) < period {
			return false
		}
	}
	for range n {
		q.calls = append(q.calls, now)
	}
	return true
}

type placeVariant struct {
	Name     string `json:"name"`
	Language string `json:"language"`
}

// Try the original spelling first. Open-Meteo can index a local name only
// in its own language, sometimes with the administrative suffix attached.
func placeVariants(query, country, language string) []placeVariant {
	var variants []placeVariant
	add := func(name, lang string) {
		v := placeVariant{name, lang}
		if len(variants) < 5 && !slices.Contains(variants, v) && publicName.MatchString(name) {
			variants = append(variants, v)
		}
	}
	if language != "" {
		add(query, language)
	} else {
		add(query, "es")
		for _, c := range query {
			switch {
			case unicode.In(c, unicode.Hiragana, unicode.Katakana):
				add(query, "ja")
			case unicode.Is(unicode.Han, c):
				if country != "JP" {
					add(query, "zh")
				}
				if country == "" || country == "JP" {
					add(query, "ja")
				}
			case unicode.Is(unicode.Hangul, c):
				add(query, "ko")
			case unicode.Is(unicode.Greek, c):
				add(query, "el")
			case unicode.Is(unicode.Cyrillic, c):
				if country == "UA" || country == "" {
					add(query, "uk")
				}
				add(query, "ru")
			case unicode.Is(unicode.Arabic, c):
				if country == "IR" {
					add(query, "fa")
				} else {
					add(query, "ar")
				}
			case unicode.Is(unicode.Hebrew, c):
				add(query, "he")
			case unicode.Is(unicode.Thai, c):
				add(query, "th")
			case unicode.Is(unicode.Devanagari, c):
				add(query, "hi")
			default:
				continue
			}
			break
		}
	}
	for _, v := range variants {
		switch v.Language {
		case "ja":
			if (country == "" || country == "JP") && japaneseTown.MatchString(query) && !strings.HasSuffix(query, "市") {
				add(query+"市", "ja")
				if !strings.HasSuffix(query, "都") {
					add(query+"都", "ja")
				}
			}
		case "ko":
			if (country == "" || country == "KR") && koreanTown.MatchString(query) && !strings.HasSuffix(query, "시") {
				for _, ending := range []string{"시", "특별시", "광역시"} {
					add(query+ending, "ko")
				}
			}
		}
	}
	return variants
}

func (e *Engine) places(ctx context.Context, r Request) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, 14*time.Second)
	defer cancel()
	query := clean(r.Query)
	country := strings.ToUpper(strings.TrimSpace(r.Country))
	if r.PlaceID < 0 || r.PlaceID > 2147483647 || (r.PlaceID == 0) == (query == "") || country != "" && !isoCountry.MatchString(country) {
		return nil, fmt.Errorf("provide one public place name or place_id, optional two-letter country")
	}
	result := M{"attribution": "Open-Meteo and GeoNames (CC BY 4.0)", "source": "https://open-meteo.com/", "geodata": "https://www.geonames.org/", "license": "https://creativecommons.org/licenses/by/4.0/"}
	language := strings.TrimSpace(r.PlaceLanguage)
	if language != "" && !isoLanguage.MatchString(language) {
		return nil, fmt.Errorf("use a two-letter place_language")
	}
	language = strings.ToLower(language)
	params := url.Values{"language": {"es"}}
	if language != "" {
		params.Set("language", language)
	}
	result["place_language"] = params.Get("language")
	if r.PlaceID == 0 {
		if !publicName.MatchString(query) || r.Limit < 0 || r.Limit > 12 || r.ForecastDays != 0 {
			return nil, fmt.Errorf("use a public town name and limit 1–12, then select an ID for forecasts")
		}
		if r.Limit == 0 {
			r.Limit = 8
		}

		params.Set("count", strconv.Itoa(r.Limit))
		if country != "" {
			params.Set("countryCode", country)
		}
		var attempts []placeVariant
		for _, candidate := range placeVariants(query, country, language) {
			params.Set("name", candidate.Name)
			params.Set("language", candidate.Language)
			attempts = append(attempts, candidate)
			link := geoRoot + "search?" + params.Encode()
			var data struct{ Results []place }
			if !e.placeCalls.reserve(time.Now(), 1) {
				return nil, fmt.Errorf("place lookup limit reached")
			}
			if err := e.json(ctx, link, "", "", &data); err != nil {
				return nil, fmt.Errorf("place lookup unavailable: %w", err)
			}
			places := []place{}
			seen := map[int]bool{}
			for _, p := range data.Results {
				if !p.valid() || seen[p.ID] || country != "" && p.Code != country {
					continue
				}
				seen[p.ID] = true
				places = append(places, p)
				if len(places) == r.Limit {
					break
				}
			}
			result["places"] = places
			result["lookup_url"] = link
			result["checked_at"] = time.Now().UTC().Format(time.RFC3339)

			result["attempts"] = attempts
			result["place_language"] = candidate.Language
			if len(places) > 0 {
				break
			}
		}
		return result, nil
	}
	if r.ForecastDays == 0 {
		r.ForecastDays = 7
	}
	if r.ForecastDays < 1 || r.ForecastDays > 16 {
		return nil, fmt.Errorf("forecast_days must be 1–16")
	}
	params.Set("id", strconv.Itoa(r.PlaceID))
	link := geoRoot + "get?" + params.Encode()
	if !e.placeCalls.reserve(time.Now(), 2) {
		return nil, fmt.Errorf("place lookup limit reached")
	}
	var p place
	if err := e.json(ctx, link, "", "", &p); err != nil {
		return nil, fmt.Errorf("place lookup unavailable: %w", err)
	}
	if !p.valid() || p.ID != r.PlaceID || country != "" && p.Code != country {
		return nil, fmt.Errorf("place identifier or country did not match")
	}
	loc, err := time.LoadLocation(p.Timezone)
	if err != nil {
		return nil, fmt.Errorf("unknown place timezone")
	}
	params = url.Values{"latitude": {fmt.Sprintf("%.5f", *p.Latitude)}, "longitude": {fmt.Sprintf("%.5f", *p.Longitude)}, "timezone": {p.Timezone}, "current": {"temperature_2m,weather_code"}, "daily": {"weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,wind_speed_10m_max,sunrise,sunset"}, "forecast_days": {strconv.Itoa(r.ForecastDays)}}
	weather := forecastRoot + params.Encode()
	var v outlook
	if err := e.json(ctx, weather, "", "", &v); err != nil {
		return nil, fmt.Errorf("forecast unavailable: %w", err)
	}
	now := time.Now()
	rows, err := v.daily(p, r.ForecastDays, now)
	if err != nil {
		return nil, err
	}
	result["place"] = p
	result["lookup_url"] = link
	result["forecast_url"] = weather
	result["checked_at"] = now.UTC().Format(time.RFC3339)
	result["local_time"] = now.In(loc).Format(time.RFC3339)
	result["daily"] = rows
	result["basis"] = "Model forecast in local time. Null means missing. Weather codes use WMO interpretation. Daily precipitation probability is the highest hourly probability."
	t, err := time.ParseInLocation("2006-01-02T15:04", v.Current.Time, loc)
	if err == nil && v.CurrentUnits["temperature_2m"] == "°C" && v.CurrentUnits["weather_code"] == "wmo code" && now.Sub(t) >= 0 && now.Sub(t) < time.Hour {
		result["current"] = M{"time": v.Current.Time, "temperature_c": v.Current.Temp, "weather_code": v.Current.Code}
	}
	return result, nil
}
