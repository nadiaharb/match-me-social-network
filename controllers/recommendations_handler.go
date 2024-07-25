package controllers

import (
	"fmt"
	"regexp"

	"match-me-web/locations"
	"match-me-web/models"
	"match-me-web/services"
	"strings"
)

var importanceRatings = map[string]int{
	"pronouns":                       3,
	"occupation":                     4,
	"company":                        3,
	"industry":                       4,
	"education_level":                4,
	"alma_mater":                     3,
	"languages_spoken":               5,
	"location":                       5,
	"hometown":                       3,
	"nationality":                    4,
	"ethnicity":                      3,
	"religious_affiliation":          4,
	"relationship_status":            5,
	"children":                       4,
	"pets":                           3,
	"hobbies":                        5,
	"favorite_books":                 3,
	"favorite_movies":                3,
	"favorite_tv_shows":              3,
	"favorite_music_genres":          4,
	"favorite_sports":                4,
	"favorite_cuisines":              3,
	"dietary_preferences":            4,
	"travel_experience":              3,
	"bucket_list_destinations":       3,
	"professional_skills":            4,
	"certifications":                 3,
	"awards_achievements":            3,
	"volunteer_experience":           4,
	"causes_passionate_about":        4,
	"political_views":                3,
	"personality_type":               5,
	"communication_style_preference": 4,
	"learning_style":                 3,
	"life_goals":                     5,
	"personal_motto":                 3,
	"biggest_fear":                   2,
	"greatest_strength":              4,
	"areas_for_personal_growth":      3,
	"role_models":                    3,
	"favorite_quote":                 2,
	"most_embarrassing_moment":       2,
	"proudest_accomplishment":        3,
	"ideal_weekend_activity":         4,
	"morning_or_night":               3,
	"social_media_handles":           3,
}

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
	if authUserLocation.Location == "" {
		return usersWithinRadius, nil
	}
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

		if locations.IsWithinRadius(authUserLocation.Latitude, authUserLocation.Longitude, loc.Latitude, loc.Longitude, float64(minRadius)) {
			//fmt.Printf("User ID %d is within radius from auth user\n", loc.UserID)
			usersWithinRadius = append(usersWithinRadius, loc.UserID)
		}
	}
	//fmt.Println("allUsers within location", usersWithinRadius, authUserLocation)
	return usersWithinRadius, nil
}

type UserMatch struct {
	UserID         int
	MatchingFields int
}

func FilterByBio(users []int, authUserId int) (map[int]int, error) {
	authUserBio, err := FetchUserBio(authUserId)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bio for auth user %d: %v", authUserId, err)
	}
	authUserBioMap := services.CreateNonEmptyBioMap(authUserBio)
	if authUserBioMap["user_id"] == 0 {
		authUserBioMap["user_id"] = authUserId
	}

	if len(authUserBioMap) < 6 {
		return map[int]int{}, nil
	}
	authUserConnectionsObj, err := FetchConnections(authUserId)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch connections for auth user %d: %v", authUserId, err)
	}
	authUserConnections := ExtractConnectionIDs(authUserConnectionsObj)
	userMatches := make(map[int]int)

	for _, userId := range users {
		userConnectionsObj, err := FetchConnections(userId)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch connections for user %d: %v", userId, err)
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
		importantFields, err := FetchImportantFields(authUserId)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch important_fields for user %d: %v", userId, err)
		}

		for key, authValue := range authUserBioMap {
			if bioValue, exists := bioMap[key]; exists {
				authStr, ok1 := authValue.(string)
				bioStr, ok2 := bioValue.(string)
				if ok1 && ok2 {
					// Define a regex pattern to split on , or , followed by optional whitespace, or whitespace

					//separator := regexp.MustCompile(`,\s*|,\s+`)
					separator := regexp.MustCompile(`,\s*`)
					// Split the values into individual items using the regex pattern
					authItems := separator.Split(authStr, -1)
					bioItems := separator.Split(bioStr, -1)

					// Compare each item in authItems with each item in bioItems
					for _, authItem := range authItems {
						for _, bioItem := range bioItems {
							if levenshtein(strings.TrimSpace(authItem), strings.TrimSpace(bioItem)) <= 2 {
								if containsKey(importantFields.FieldNames, key) {

									matchingFields += 10

								} else {

									// Add points based on the importance rating
									if rating, exists := importanceRatings[key]; exists {
										switch rating {
										case 5:
											matchingFields += 5
										case 4:
											matchingFields += 4
										case 3:
											matchingFields += 3
										case 2:
											matchingFields += 2
										case 1:
											matchingFields += 1
										}

									} else {
										matchingFields += 0
									}

								}

							}
						}
					}
				}
			}
		}
		// Count matching connections
		for _, authConn := range authUserConnections {
			if contains(userConnections, authConn) {
				matchingFields += 1
			}
		}
		if matchingFields >= 3 {
			userMatches[userId] = matchingFields
		}

	}

	return userMatches, nil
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

	user.DeleteAllRecommendationsByUserID(user.ID)

	for recommendedUserId, points := range filteredByBio {
		err := user.AddRecommendation(recommendedUserId, points)
		if err != nil {
			return fmt.Errorf("failed to add recommendation for user %d with recommended user %d: %v", userID, recommendedUserId, err)
		}
	}

	return nil
}

// Function to check if a slice contains a given key
func containsKey(slice []string, key string) bool {

	// Trim underscores from the key
	trimmedKey := strings.ReplaceAll(key, "_", "")

	for _, item := range slice {

		trimmedItem := strings.TrimSpace(strings.Trim(item, "{}"))
		trimmedItem = strings.ToLower(trimmedItem)
		trimmedKey = strings.ToLower(trimmedKey)

		if trimmedItem == trimmedKey {
			return true
		}
	}
	return false
}
