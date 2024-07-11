package controllers

import (
	"fmt"
	"match-me-web/locations"
)

func CompareUsersLocations(userID int) ([]int, error) {
	var usersWithinRadius []int

	// Fetch authenticated user
	user, err := FetchUser(userID)
	if err != nil {
		return usersWithinRadius, fmt.Errorf("error fetching user: %v", err)
	}

	// Fetch location of authenticated user
	authUserLocation, err := FetchUserLocation(user.ID)
	if err != nil {
		return usersWithinRadius, fmt.Errorf("error fetching user location: %v", err)
	}

	// Fetch locations of all users excluding the authenticated user
	allUsersLocations, err := FetchUsersLocationsExcludingID(user.ID)
	if err != nil {
		return usersWithinRadius, fmt.Errorf("error fetching users' locations: %v", err)
	}

	// Iterate through all user locations and check if they are within radius
	for _, loc := range allUsersLocations {
		minRadius := authUserLocation.Radius
		if loc.Radius < authUserLocation.Radius {
			minRadius = loc.Radius
		}

		if locations.IsWithinRadius(authUserLocation.Latitude, authUserLocation.Longitude, loc.Latitude, loc.Longitude, float64(minRadius)) {
			fmt.Printf("User ID %d is within radius from auth user\n", loc.UserID)
			usersWithinRadius = append(usersWithinRadius, loc.UserID)
		}
	}
	//fmt.Println("allUsers within location", usersWithinRadius)
	return usersWithinRadius, nil
}
