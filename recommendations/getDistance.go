package recommendations

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
)

const EarthRadius = 6371 // Earth radius in kilometers

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0

	dLat := degreesToRadians(lat2 - lat1)
	dLon := degreesToRadians(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degreesToRadians(lat1))*math.Cos(degreesToRadians(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}

func degreesToRadians(degrees float64) float64 {
	return degrees * (math.Pi / 180)
}

// Function to check if two users are within a specified radius from a given location
func IsWithinRadius(lat1, lon1, lat2, lon2, radiusKm float64) bool {
	distance := haversine(lat1, lon1, lat2, lon2)
	//fmt.Println("IsWithinRadius", distance <= radiusKm)
	return distance <= radiusKm
}

type GeocodeResponse struct {
	Results []struct {
		Geometry struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"results"`
	Status       string `json:"status"`
	ErrorMessage string `json:"error_message,omitempty"`
}

func GetLatLngByCity(cityName string) (float64, float64, error) {
	apiKey := "AIzaSyDE1hu_PzY2NNjuZXWGrr7mmBQoX7y7kh0"
	baseUrl := "https://maps.googleapis.com/maps/api/geocode/json"
	countryCode := "EE"
	params := url.Values{}
	params.Add("address", fmt.Sprintf("%s, %s", cityName, countryCode))
	params.Add("key", apiKey)

	// Create the request URL
	requestUrl := fmt.Sprintf("%s?%s", baseUrl, params.Encode())

	// Make the HTTP request
	response, err := http.Get(requestUrl)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to make request: %v", err)
	}
	defer response.Body.Close()

	// Check for a successful response
	if response.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("received non-200 response code: %d", response.StatusCode)
	}

	// Read the response body
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to read response body: %v", err)
	}

	// Unmarshal the JSON response
	var geocodeResponse GeocodeResponse
	if err := json.Unmarshal(body, &geocodeResponse); err != nil {
		return 0, 0, fmt.Errorf("failed to unmarshal response: %v", err)
	}

	// Check if the API returned an error status
	if geocodeResponse.Status != "OK" {
		return 0, 0, fmt.Errorf("API error: %s", geocodeResponse.ErrorMessage)
	}

	// Check if results were returned
	if len(geocodeResponse.Results) == 0 {
		return 0, 0, fmt.Errorf("no results found for city: %s", cityName)
	}

	// Extract and return the latitude and longitude
	location := geocodeResponse.Results[0].Geometry.Location
	return location.Lat, location.Lng, nil
}
