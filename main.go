package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Location struct {
	name string
	lat  float32
	lon  float32
}

type WeatherResponse struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`

	Daily Daily `json:"daily"`

	Hourly Hourly `json:"hourly"`
}

type Daily struct {
	Time           []string  `json:"time"`
	TemperatureMax []float64 `json:"temperature_2m_max"`
	TemperatureMin []float64 `json:"temperature_2m_min"`
}

type Hourly struct {
	Time          []string  `json:"time"`
	Precipitation []float64 `json:"precipitation"`
	WeatherCode   []int     `json:"weather_code"`
}

type RainInterval struct {
	StartHour int
	EndHour   int
}

var LOCATIONS = [...]Location{{"Гузерипльский", 43.8536160791511, 39.961564824983434},
	{"Армянский", 43.971615087634866, 39.941314159228135},
	{"Приют Фишт", 43.95908771955239, 39.93022024527484}}

var URL = "https://api.open-meteo.com/v1/forecast"

var PRECP_THRESH = 0.01

var THUNDER_CODES = [...]int{95, 96, 99}

func build_sms() string {
	var result string

	date_requested := time.Now().Add(24 * time.Hour)
	result += fmt.Sprintf("Прогноз погоды на %s:\n", date_requested.Format("02.01.2006"))
	for i := 0; i < len(LOCATIONS); i++ {
		weather, err := get_weather(LOCATIONS[i].lat, LOCATIONS[i].lon)
		if err != nil {
			panic(err)
		}
		daily := weather.Daily
		temp_max := daily.TemperatureMax
		temp_min := daily.TemperatureMin

		has_thunder := has_thunderstorms(weather.Hourly, date_requested)
		rain_intervals := get_rains(weather.Hourly, date_requested)

		result += fmt.Sprintf("%s: %.1f-%.1f°C ", LOCATIONS[i].name, temp_min[1], temp_max[1])
		if len(rain_intervals) == 0 {
			result += "Дождя не будет. " // TODO: Смешал бизнес-логику с выводом текста
		}
		for j := 0; j < len(rain_intervals); j++ {
			result += "Дождь:"
			result += fmt.Sprintf("%d-%dч. ", rain_intervals[j].StartHour, rain_intervals[j].EndHour)
		}
		if has_thunder {
			result += "Возможна гроза! "
		}
		result += "\n"
	}
	return result
}

func get_weather(lat float32, lon float32) (WeatherResponse, error) {
	u, err := url.Parse(URL)
	if err != nil {
		panic(err)
	}

	params := url.Values{}
	params.Add("latitude", strconv.FormatFloat(float64(lat), 'f', 13, 32))
	params.Add("longitude", strconv.FormatFloat(float64(lon), 'f', 13, 32))
	params.Add("timezone", "Europe/Moscow")
	params.Add("daily", "temperature_2m_max,temperature_2m_min")
	params.Add("hourly", "precipitation,weather_code")

	u.RawQuery = params.Encode()

	resp, err := http.Get(u.String())
	if err != nil {
		panic(err)
	}
	var weather WeatherResponse
	err = json.NewDecoder(resp.Body).Decode(&weather)
	if err != nil {
		panic(err)
	}

	return weather, nil
}

func has_thunderstorms(hourly Hourly, target_date time.Time) bool {
	for i := 0; i < len(hourly.Time); i++ {
		if is_target_date(target_date, hourly.Time[i]) { // TODO: Слишком много вложенности
			for j := 0; j < len(THUNDER_CODES); j++ {
				if hourly.WeatherCode[i] == THUNDER_CODES[j] {
					return true
				}
			}
		}
	}
	return false
}

func get_rains(hourly Hourly, target_date time.Time) []RainInterval {
	var start bool = false
	var start_hour int
	var end_hour int
	var rain_intervals []RainInterval
	for i := 0; i < len(hourly.Time); i++ {
		if is_target_date(target_date, hourly.Time[i]) {
			t, err := time.Parse("2006-01-02T15:04", hourly.Time[i]) // TODO: Дубляж кода
			if err != nil {
				panic(err)
			}
			h1, _, _ := t.Clock()
			if hourly.Precipitation[i] > PRECP_THRESH {
				if !start {
					start = true
					start_hour = h1
					end_hour = h1
				} else {
					end_hour = h1
				}
			} else {
				if start {
					rain_intervals = append(rain_intervals, RainInterval{StartHour: start_hour, EndHour: end_hour})
				}
				start = false
			}
		}
	}
	if start {
		rain_intervals = append(rain_intervals, RainInterval{StartHour: start_hour, EndHour: end_hour})
	}
	return rain_intervals
}

func is_target_date(target_date time.Time, hourly_time string) bool {
	t, err := time.Parse("2006-01-02T15:04", hourly_time)
	if err != nil {
		panic(err)
	}
	y1, m1, d1 := t.Date()
	y2, m2, d2 := target_date.Date()
	if y1 == y2 && m1 == m2 && d1 == d2 {
		return true
	}
	return false
}

func main() {
	result := build_sms()
	fmt.Println(result)
	// TODO: Добавить отправку SMS
}
