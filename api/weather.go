package api

import (
	"encoding/json"
	"fmt"
	"log"

	"weather-service/api/models"
	"weather-service/client"
	"weather-service/constants"
)

type Weather struct {
	http *client.HTTPClient
}

func NewWeather() *Weather {
	return &Weather{
		http: client.NewHTTPClient(),
	}
}

func (w *Weather) GetMetadataURL(latitude, longitude float64) (*models.MetadataResponse, error) {

	// Construct the URL to get metadata for given latitude and longitude
	weatherBaseURL := constants.WeatherAPIURL

	url := fmt.Sprintf(weatherBaseURL+"points/%f,%f", latitude, longitude)

	// make the API call
	resp, err := w.http.Get(url)
	if err != nil {
		fmt.Println("error while making the API call: ", err)
		return nil, err
	}

	var metadataResponse *models.MetadataResponse

	err = json.Unmarshal(resp, &metadataResponse)
	if err != nil {
		fmt.Println("error while unmarshaling JSON: ", err)
		return nil, err
	}

	log.Println("Successfully fetched metadata!")

	return metadataResponse, nil
}

func (w *Weather) GetForecast(pathParams models.ForeCastPathParams) (*models.ForecastResponse, error) {

	//Construct the URL to get forecast for given latitude and longitude
	weatherBaseURL := constants.WeatherAPIURL
	url := fmt.Sprintf(weatherBaseURL+"gridpoints/%s/%d,%d/forecast", pathParams.Wfo, pathParams.X, pathParams.Y)

	// make the API call
	resp, err := w.http.Get(url)
	if err != nil {
		fmt.Println("error while making the API call: ", err)
		return nil, err
	}

	var forecastResponse *models.ForecastResponse

	err = json.Unmarshal(resp, &forecastResponse)
	if err != nil {
		fmt.Println("error while unmarshaling JSON: ", err)
		return nil, err
	}

	log.Println("Successfully fetched forecast data!")

	return forecastResponse, nil
}
