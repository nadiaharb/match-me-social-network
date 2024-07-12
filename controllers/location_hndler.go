package controllers

import (
	"fmt"

	"match-me-web/models"
	"match-me-web/recommendations"
	"match-me-web/services"
	"sort"
	"strings"
)

func CompareUsersLocations(userID int) ([]int, error) {
	connectionsObj, err := FetchConnections(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch connections for auth user %d: %v", userID, err)
	}
	connections := ExtractConnectionIDs(connectionsObj) //exclude connected users
	blacklist, err := FetchBlackList(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch blacklist for auth user %d: %v", userID, err)
	}

	userIdsToExclude := append(connections, blacklist.BlackListedIDs...)
	userIdsToExclude = append(userIdsToExclude, userID)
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

	// Fetch locations of all users excluding blacklist,connections
	allUsersLocations, err := FetchUsersLocationsExcludingIDs(userIdsToExclude)
	if err != nil {
		return usersWithinRadius, fmt.Errorf("error fetching users' locations: %v", err)
	}

	// Iterate through all user locations and check if they are within radius
	for _, loc := range allUsersLocations {
		minRadius := authUserLocation.Radius
		if loc.Radius < authUserLocation.Radius {
			minRadius = loc.Radius
		}

		if recommendations.IsWithinRadius(authUserLocation.Latitude, authUserLocation.Longitude, loc.Latitude, loc.Longitude, float64(minRadius)) {
			//fmt.Printf("User ID %d is within radius from auth user\n", loc.UserID)
			usersWithinRadius = append(usersWithinRadius, loc.UserID)
		}
	}
	//fmt.Println("allUsers within location", usersWithinRadius)
	return usersWithinRadius, nil
}

type UserMatch struct {
	UserID         int
	MatchingFields int
}

func FilterByBio(users []int, authUserId int) ([]int, error) {
	authUserBio, err := FetchUserBio(authUserId)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bio for auth user %d: %v", authUserId, err)
	}
	authUserBioMap := services.CreateNonEmptyBioMap(authUserBio)
	if authUserBioMap["user_id"] == 0 {
		authUserBioMap["user_id"] = authUserId
	}
	authUserConnectionsObj, err := FetchConnections(authUserId)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch connections for auth user %d: %v", authUserId, err)
	}
	authUserConnections := ExtractConnectionIDs(authUserConnectionsObj)
	var userMatches []UserMatch

	for _, userId := range users {
		userConnectionsObj, err := FetchConnections(userId)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch connections for auth user %d: %v", authUserId, err)
		}
		userConnections := ExtractConnectionIDs(userConnectionsObj)

		bio, err := FetchUserBio(userId)
		if err != nil {
			if err.Error() == "user not found" {
				return nil, fmt.Errorf("user not found: %v", err)
			}
			return nil, fmt.Errorf("failed to fetch bio for user %d: %v", userId, err)
		}

		bioMap := services.CreateNonEmptyBioMap(bio)
		if bioMap["user_id"] == 0 {
			bioMap["user_id"] = userId
		}

		matchingFields := 0
		for key, authValue := range authUserBioMap {
			if bioValue, exists := bioMap[key]; exists {
				authStr, ok1 := authValue.(string)
				bioStr, ok2 := bioValue.(string)
				if ok1 && ok2 {
					if levenshtein(authStr, bioStr) <= 2 {
						matchingFields += 10
					}
				}
			}
		}
		// Count matching connections
		for _, authConn := range authUserConnections {
			if contains(userConnections, authConn) {
				matchingFields += 5
			}
		}

		userMatches = append(userMatches, UserMatch{UserID: userId, MatchingFields: matchingFields})
	}

	// Sort users by the number of matching fields in descending order
	sort.Slice(userMatches, func(i, j int) bool {
		return userMatches[i].MatchingFields > userMatches[j].MatchingFields
	})

	var sortedUserIDs []int
	for _, match := range userMatches {
		sortedUserIDs = append(sortedUserIDs, match.UserID)
	}

	//fmt.Println(sortedUserIDs, "sorted by largest match number")
	return sortedUserIDs, nil
}

// Levenshtein distance function//Taken from forum//It checks if strings are similar so minor spelling mistakes are allowed
func levenshtein(a, b string) int {
	// Convert strings to lower case to make the comparison case-insensitive
	a = strings.ToLower(a)
	b = strings.ToLower(b)

	// Initialize distance matrix
	d := make([][]int, len(a)+1)
	for i := range d {
		d[i] = make([]int, len(b)+1)
		d[i][0] = i
	}
	for j := 0; j <= len(b); j++ {
		d[0][j] = j
	}

	// Compute the Levenshtein distance
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			d[i][j] = min(d[i-1][j]+1, min(d[i][j-1]+1, d[i-1][j-1]+cost))
		}
	}

	return d[len(a)][len(b)]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func ExtractConnectionIDs(connections []models.Connection) []int {
	var connectionIDs []int
	for _, connection := range connections {
		connectionIDs = append(connectionIDs, connection.ConnectionID)
	}
	return connectionIDs
}

func contains(slice []int, item int) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func SettleRecommendations(userID int) error {
	user, err := FetchUser(userID)
	if err != nil {

		return fmt.Errorf(err.Error())

	}
	filteredByLocation, err := CompareUsersLocations(userID)
	if err != nil {

		return fmt.Errorf("failed to fetch locations for auth user %d: %v", userID, err)
	}
	filteredByBio, err := FilterByBio(filteredByLocation, userID)
	if err != nil {
		return fmt.Errorf("failed to compare bio for auth user %d: %v", userID, err)
	}
	//fmt.Println("Filtered in rec", filteredByBio)
	user.DeleteAllRecommendationsByUserID(user.ID)
	for _, recommendedUserId := range filteredByBio {
		user.AddRecommendation(recommendedUserId)
	}
	return nil
}
