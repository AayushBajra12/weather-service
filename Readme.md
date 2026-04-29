# Weather Service

A simple Go-based weather service that exposes HTTP endpoint to fetch weather-related data for today/tonight.

## Features

- It returns today or tonight's forecast. This depends on the time of the day the service's endpoint is called.

## API Endpoints

### GET /{latitude},{longitude}

***Sample Response***
```
Temperature: 60 F
Short Forecast: Slight Chance Showers And Thunderstorms
The Weather is: Moderate
```

## Run Project
```
go run cmd/main.go
```