package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type placeTransport func(*http.Request) (*http.Response, error)

func (f placeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestPlacesSelection(t *testing.T) {
	e := newEngine(Config{})
	count := 0
	e.client.Transport = placeTransport(func(r *http.Request) (*http.Response, error) {
		count++
		q := r.URL.Query()
		if r.Header.Get("Authorization") != "" || r.Method != "GET" || r.URL.Scheme != "https" {
			t.Fatal("request")
		}
		var data any
		town := M{"id": 42, "name": "Springfield", "timezone": "UTC", "latitude": 0, "longitude": 0, "country_code": "US"}
		switch r.URL.Host + r.URL.Path {
		case "geocoding-api.open-meteo.com/v1/search":
			if q.Get("countryCode") != "US" || q.Get("name") != "Springfield" {
				t.Fatal(q)
			}
			data = M{"results": []any{town, town, M{"id": 43, "name": "Springfield", "timezone": "UTC", "latitude": 1, "longitude": 2, "country_code": "GB"}}}
		case "geocoding-api.open-meteo.com/v1/get":
			data = town
		case "api.open-meteo.com/v1/forecast":
			if q.Get("latitude") != "0.00000" || q.Get("timezone") != "UTC" || q.Get("forecast_days") != "1" || q.Has("name") {
				t.Fatal(q)
			}
			day := time.Now().UTC().Format(time.DateOnly)
			data = M{"timezone": "UTC", "daily_units": M{"time": "iso8601", "temperature_2m_max": "°C", "temperature_2m_min": "°C", "precipitation_probability_max": "%", "wind_speed_10m_max": "km/h", "weather_code": "wmo code", "sunrise": "iso8601", "sunset": "iso8601"},
				"daily": M{"time": []string{day}, "temperature_2m_max": []int{12}, "temperature_2m_min": []int{-2}, "precipitation_probability_max": []any{nil}, "wind_speed_10m_max": []int{0}, "weather_code": []int{0}, "sunrise": []any{nil}, "sunset": []string{day + "T17:00"}}}
		default:
			t.Fatal(r.URL)
		}
		b, _ := json.Marshal(data)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
	})
	c := context.Background()
	for _, r := range []Request{{}, {PlaceID: 1, Query: "City"}, {Query: "user@example.org"}, {Query: "City", Country: "USA"}, {PlaceID: 1, ForecastDays: 17}} {
		if _, err := e.places(c, r); err == nil {
			t.Fatal(r)
		}
	}
	if count != 0 {
		t.Fatal(count)
	}
	v, err := e.places(c, Request{Query: "Springfield", Country: "us"})
	if err != nil || len(v.(M)["places"].([]place)) != 1 || count != 1 {
		t.Fatal(v, err)
	}
	for _, r := range []Request{{PlaceID: 10}, {PlaceID: 42, Country: "ES"}} {
		if _, err := e.places(c, r); err == nil {
			t.Fatal(r)
		}
	}
	if count != 3 {
		t.Fatal("forecast on mismatch")
	}
	v, err = e.places(c, Request{PlaceID: 42, Country: "US", ForecastDays: 1})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(v)
	if !strings.Contains(string(b), `"precipitation_probability_max_pct":null`) || !strings.Contains(string(b), `"wind_max_kmh":0`) {
		t.Fatal(string(b))
	}
}
func TestPlaceRateLimit(t *testing.T) {
	t0 := time.Now()
	var q placeQuota
	for i := range 50 {
		if !q.reserve(t0, 2) {
			t.Fatal(i)
		}
	}
	if q.reserve(t0, 1) || !q.reserve(t0.Add(time.Minute), 2) {
		t.Fatal("minute quota")
	}
	if _, err := (outlook{Timezone: "UTC"}).daily(place{Timezone: "UTC"}, 1, t0); err == nil {
		t.Fatal("incomplete data")
	}
}

func TestPolarNight(t *testing.T) {
	day := "2026-01-01"
	midnight := day + "T00:00"
	if a, b := solarTimes(day, &midnight, &midnight); a != nil || b != nil {
		t.Fatal("ambiguous times")
	}
}
