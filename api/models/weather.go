package models

type MetadataResponse struct {
	Properties Properties `json:"properties"`
}

type Properties struct {
	Forecast string `json:"forecast"`
	GridID   string `json:"gridId"`
	GridX    int    `json:"gridX"`
	GridY    int    `json:"gridY"`
}

type ForecastResponse struct {
	Properties ForecastProperties `json:"properties"`
}

type ForecastProperties struct {
	Periods []Period `json:"periods"`
}

type Period struct {
	Name            string `json:"name"`
	Temperature     int    `json:"temperature"`
	TemperatureUnit string `json:"temperatureUnit"`
	ShortForecast   string `json:"shortForecast"`
}

type ForeCastPathParams struct {
	Wfo string `json:"wfo"`
	X   int    `json:"x"`
	Y   int    `json:"y"`
}
