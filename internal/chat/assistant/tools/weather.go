package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// WeatherTool implements Tool for current + forecast weather.
type WeatherTool struct{}

func (t *WeatherTool) Name() string { return "get_weather" }

func (t *WeatherTool) Description() string {
	return "Get current or forecast weather for a given location."
}

func (t *WeatherTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"location": map[string]any{
				"type":        "string",
				"description": "City or location name for weather lookup",
			},
			"forecast_days": map[string]any{
				"type":        "integer",
				"description": "Optional number of days (1–7) for forecast.",
			},
		},
		"required": []string{"location"},
	}
}

func (t *WeatherTool) Execute(ctx context.Context, args string) (string, error) {
	var payload struct {
		Location     string `json:"location"`
		ForecastDays int    `json:"forecast_days,omitempty"`
	}
	if err := json.Unmarshal([]byte(args), &payload); err != nil {
		return "invalid input", nil
	}
	if payload.Location == "" {
		return "invalid location input", nil
	}
	if payload.ForecastDays > 0 {
		return fetchForecast(ctx, payload.Location, payload.ForecastDays)
	}
	return fetchCurrent(ctx, payload.Location)
}

// helper: fetch current weather with real temperature data
func fetchCurrent(ctx context.Context, loc string) (string, error) {
	api := os.Getenv("WEATHER_API_KEY")
	if api == "" {
		return "", errors.New("missing WEATHER_API_KEY")
	}

	url := fmt.Sprintf("https://api.weatherapi.com/v1/current.json?key=%s&q=%s", api, url.QueryEscape(loc))
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("weather API returned %d", resp.StatusCode)
	}

	var data struct {
		Location struct {
			Name    string `json:"name"`
			Country string `json:"country"`
		} `json:"location"`
		Current struct {
			TempC     float64 `json:"temp_c"`
			WindKph   float64 `json:"wind_kph"`
			Humidity  int     `json:"humidity"`
			Condition struct {
				Text string `json:"text"`
			} `json:"condition"`
		} `json:"current"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"The current weather in %s, %s is %s with a temperature of %.1f°C, %.0f km/h winds, and %d%% humidity.",
		data.Location.Name,
		data.Location.Country,
		data.Current.Condition.Text,
		data.Current.TempC,
		data.Current.WindKph,
		data.Current.Humidity,
	), nil
}

// helper: fetch forecast weather with temperature details
func fetchForecast(ctx context.Context, loc string, days int) (string, error) {
	api := os.Getenv("WEATHER_API_KEY")
	if api == "" {
		return "", errors.New("missing WEATHER_API_KEY")
	}

	url := fmt.Sprintf("https://api.weatherapi.com/v1/forecast.json?key=%s&q=%s&days=%d", api, url.QueryEscape(loc), days)
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("weather API returned %d", resp.StatusCode)
	}

	var data struct {
		Location struct {
			Name    string `json:"name"`
			Country string `json:"country"`
		} `json:"location"`
		Forecast struct {
			Forecastday []struct {
				Date string `json:"date"`
				Day  struct {
					AvgTempC  float64 `json:"avgtemp_c"`
					MinTempC  float64 `json:"mintemp_c"`
					MaxTempC  float64 `json:"maxtemp_c"`
					Condition struct {
						Text string `json:"text"`
					} `json:"condition"`
				} `json:"day"`
			} `json:"forecastday"`
		} `json:"forecast"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}

	// Build readable output with temperatures
	var sb strings.Builder
	fmt.Fprintf(&sb, "%d-day forecast for %s, %s:\n\n", days, data.Location.Name, data.Location.Country)
	for _, d := range data.Forecast.Forecastday {
		fmt.Fprintf(
			&sb,
			"- %s: %.1f°C avg (%.1f–%.1f°C), %s\n",
			d.Date,
			d.Day.AvgTempC,
			d.Day.MinTempC,
			d.Day.MaxTempC,
			d.Day.Condition.Text,
		)
	}

	return sb.String(), nil
}
