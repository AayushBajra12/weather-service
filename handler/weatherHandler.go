package handler

import (
	"fmt"
	"log"
	"strconv"

	"net/http"
	"weather-service/api"
	"weather-service/api/models"
	"weather-service/constants"

	"github.com/gorilla/mux"
)

func GetWeather(w http.ResponseWriter, r *http.Request) {
	log.Println("Received request for weather data")

	vars := mux.Vars(r)

	latStr, longStr := vars[constants.Latitude], vars[constants.Longitude]

	lat, err := strconv.ParseFloat(latStr, 64)

	if err != nil {
		log.Println("error while parsing latitude: ", err)
		http.Error(w, "Invalid latitude", http.StatusBadRequest)
		return
	}

	long, err := strconv.ParseFloat(longStr, 64)

	if err != nil {
		log.Println("error while parsing longitude: ", err)
		http.Error(w, "Invalid longitude", http.StatusBadRequest)
		return
	}

	weather := api.NewWeather()

	metadata, err := weather.GetMetadataURL(lat, long)
	if err != nil {
		log.Println("error while fetching weather metadata: ", err)
		http.Error(w, "Failed to fetch metadata", http.StatusInternalServerError)
		return
	}

	pathParams := models.ForeCastPathParams{
		Wfo: metadata.Properties.GridID,
		X:   metadata.Properties.GridX,
		Y:   metadata.Properties.GridY,
	}

	forecast, err := weather.GetForecast(pathParams)
	if err != nil {
		log.Println("error while fetching weather forecast: ", err)
		http.Error(w, "Failed to fetch forecast", http.StatusInternalServerError)
		return
	}

	if len(forecast.Properties.Periods) == 0 {
		log.Println("no forecast data available for the given location")
		http.Error(w, "No forecast data available", http.StatusNotFound)
		return
	}

	var periodForecast models.Period

	// For simplicity, we are just taking the first period's forecast based on the response pattern of the API.
	// The first item in the periods array seems to be the forecast for the current day or night depending on what time the API is called.
	periodForecast = forecast.Properties.Periods[0]

	// In case of my assumption above being incorrect, we can iterate through the periods and determine the forecast for today or tonight
	// Please uncomment the below code [lines 76-81] and comment the above [line 71] to use this approach

	// for _, period := range forecast.Properties.Periods {
	// 	if period.Name == constants.ForecastToday || period.Name == constants.ForecastTonight {
	// 		periodForecast = period
	// 		break
	// 	}
	// }

	temp := periodForecast.Temperature
	unit := periodForecast.TemperatureUnit
	shortForecast := periodForecast.ShortForecast
	var tempIs string

	switch {
	case temp < 60:
		tempIs = constants.TemperatureCold
	case temp >= 60 && temp <= 85:
		tempIs = constants.TemperatureModerate
	default:
		tempIs = constants.TemperatureHot
	}

	response := fmt.Sprintf("Temperature: %d %s\nShort Forecast: %s\nThe Weather is: %s", temp, unit, shortForecast, tempIs)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(response))
	log.Println("Successfully sent weather data response!")
}
