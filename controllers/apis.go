package controllers

import (
	"database/sql"
	"fmt"
	"match-me-web/db"
	"match-me-web/models"
	"strconv"
	"strings"
)

func FetchAllUsers() ([]models.User, error) {
	// Query to fetch all users
	query := "SELECT id, name, profile_picture, about_me, email FROM users"
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %v", err)
	}
	defer rows.Close()

	// Slice to hold users
	var users []models.User

	// Iterate over rows
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.ProfilePicture, &user.AboutMe, &user.Email)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user row: %v", err)
		}
		// Set default profile picture if not provided
		if user.ProfilePicture == "" {
			user.ProfilePicture = "/public/static/profile_pics/default_user.jpg"
		}
		users = append(users, user)
	}

	// Check for errors during rows iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over user rows: %v", err)
	}

	return users, nil
}

func FetchUser(userID int) (models.User, error) {
	// Query to fetch user by ID
	query := `
		SELECT id, 
			name,
			about_me,
			COALESCE(NULLIF(profile_picture, ''), '/public/static/profile_pics/default_user.jpg') AS profile_picture
		FROM users
		WHERE id = $1
	`
	row := db.DB.QueryRow(query, userID)

	// Initialize a user instance to hold the fetched user data
	var user models.User
	err := row.Scan(&user.ID, &user.Name, &user.AboutMe, &user.ProfilePicture)
	if err != nil {
		if err == sql.ErrNoRows {
			return user, fmt.Errorf("user not found")
		}
		return user, fmt.Errorf("failed to fetch user: %v", err)
	}
	return user, nil
}

// fetch email
func FetchUserEmail(userID int) (string, error) {
	// Query to fetch user's email by ID
	query := `
		SELECT email
		FROM users
		WHERE id = $1
	`
	row := db.DB.QueryRow(query, userID)

	// Initialize a variable to hold the fetched email
	var email string
	err := row.Scan(&email)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("user not found")
		}
		return "", fmt.Errorf("failed to fetch user email: %v", err)
	}
	return email, nil
}

// /api/recommendations
func FetchRecommendations(userID int) ([]models.Recommendation, error) {
	query := `
         SELECT user_id, recommendation_id, points
        FROM recommendations
        WHERE user_id = $1
        ORDER BY points DESC
        LIMIT 10
    `

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch recommendations for user ID %d: %v", userID, err)
	}
	defer rows.Close()

	// Slice to hold recommendations
	var recommendations []models.Recommendation

	// Iterate over rows
	for rows.Next() {
		var recommendation models.Recommendation
		err := rows.Scan(&recommendation.UserID, &recommendation.RecommendationID, &recommendation.Points)
		if err != nil {
			return nil, fmt.Errorf("failed to scan recommendation row: %v", err)
		}
		recommendations = append(recommendations, recommendation)
	}

	// Check for errors during rows iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over recommendation rows: %v", err)
	}

	return recommendations, nil
}

// /api/connections
func FetchConnections(userID int) ([]models.Connection, error) {
	// Query to fetch connections for the user from the database
	query := `
        SELECT user_id, connection_id
        FROM connections
        WHERE user_id = $1
    `
	user, err := FetchUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch connections for user ID %d: %v", user.ID, err)
	}
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch connections for user ID %d: %v", userID, err)
	}
	defer rows.Close()

	// Slice to hold user connections
	var connections []models.Connection

	// Iterate over rows
	for rows.Next() {
		var conn models.Connection
		err := rows.Scan(&conn.UserID, &conn.ConnectionID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan connection row: %v", err)
		}
		connections = append(connections, conn)
	}

	// Check for errors during rows iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over connection rows: %v", err)
	}

	return connections, nil
}

// api/bio
func FetchUserBio(userID int) (models.Bio, error) {
	// Query to check if user exists
	userExistsQuery := `SELECT COUNT(1) FROM users WHERE id = $1`
	var userExists int
	err := db.DB.QueryRow(userExistsQuery, userID).Scan(&userExists)
	if err != nil {
		return models.Bio{}, fmt.Errorf("failed to check if user exists: %v", err)
	}

	if userExists == 0 {
		return models.Bio{}, fmt.Errorf("user not found for user ID %d", userID)
	}
	query := `
    SELECT 
        user_id, pronouns, occupation, company, industry, 
        education_level, alma_mater, languages_spoken, hometown, nationality, 
        ethnicity, religious_affiliation, relationship_status, children, pets, hobbies, 
        favorite_books, favorite_movies, favorite_tv_shows, favorite_music_genres, 
        favorite_sports, favorite_cuisines, dietary_preferences, travel_experience, 
        bucket_list_destinations, professional_skills, certifications, awards_achievements, 
        volunteer_experience, causes_passionate_about, political_views, personality_type, 
        communication_style_preference, learning_style, life_goals, personal_motto, 
        biggest_fear, greatest_strength, areas_for_personal_growth, role_models, 
        favorite_quote, most_embarrassing_moment, proudest_accomplishment, 
        ideal_weekend_activity, morning_or_night, social_media_handles 
    FROM bio 
    WHERE user_id = $1
`

	var bio models.Bio
	row := db.DB.QueryRow(query, userID)
	err = row.Scan(
		&bio.UserID, &bio.Pronouns, &bio.Occupation,
		&bio.Company, &bio.Industry, &bio.EducationLevel, &bio.AlmaMater, &bio.LanguagesSpoken,

		&bio.Hometown, &bio.Nationality, &bio.Ethnicity, &bio.ReligiousAffiliation,
		&bio.RelationshipStatus, &bio.Children, &bio.Pets, &bio.Hobbies, &bio.FavoriteBooks,
		&bio.FavoriteMovies, &bio.FavoriteTVShows, &bio.FavoriteMusicGenres, &bio.FavoriteSports,
		&bio.FavoriteCuisines, &bio.DietaryPreferences, &bio.TravelExperience,
		&bio.BucketListDestinations, &bio.ProfessionalSkills, &bio.Certifications,
		&bio.AwardsAchievements, &bio.VolunteerExperience, &bio.CausesPassionateAbout,
		&bio.PoliticalViews, &bio.PersonalityType, &bio.CommunicationStylePreference,
		&bio.LearningStyle, &bio.LifeGoals, &bio.PersonalMotto, &bio.BiggestFear,
		&bio.GreatestStrength, &bio.AreasForPersonalGrowth, &bio.RoleModels, &bio.FavoriteQuote,
		&bio.MostEmbarrassingMoment, &bio.ProudestAccomplishment, &bio.IdealWeekendActivity,
		&bio.MorningOrNight, &bio.SocialMediaHandles,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.Bio{}, nil
		}
		return models.Bio{}, fmt.Errorf("failed to fetch bio for user ID %d: %v", userID, err)
	}

	return bio, nil
}

// api/bio
func FetchUserSearchBio(userID int) (models.Bio, error) {
	// Query to check if user exists
	userExistsQuery := `SELECT COUNT(1) FROM users WHERE id = $1`
	var userExists int
	err := db.DB.QueryRow(userExistsQuery, userID).Scan(&userExists)
	if err != nil {
		return models.Bio{}, fmt.Errorf("failed to check if user exists: %v", err)
	}

	if userExists == 0 {
		return models.Bio{}, fmt.Errorf("user not found for user ID %d", userID)
	}
	query := `
    SELECT 
        user_id, pronouns, occupation, company, industry, 
        education_level, alma_mater, languages_spoken, hometown, nationality, 
        ethnicity, religious_affiliation, relationship_status, children, pets, hobbies, 
        favorite_books, favorite_movies, favorite_tv_shows, favorite_music_genres, 
        favorite_sports, favorite_cuisines, dietary_preferences, travel_experience, 
        bucket_list_destinations, professional_skills, certifications, awards_achievements, 
        volunteer_experience, causes_passionate_about, political_views, personality_type, 
        communication_style_preference, learning_style, life_goals, personal_motto, 
        biggest_fear, greatest_strength, areas_for_personal_growth, role_models, 
        favorite_quote, most_embarrassing_moment, proudest_accomplishment, 
        ideal_weekend_activity, morning_or_night, social_media_handles 
    FROM search_bio 
    WHERE user_id = $1
`

	var bio models.Bio
	row := db.DB.QueryRow(query, userID)
	err = row.Scan(
		&bio.UserID, &bio.Pronouns, &bio.Occupation,
		&bio.Company, &bio.Industry, &bio.EducationLevel, &bio.AlmaMater, &bio.LanguagesSpoken,

		&bio.Hometown, &bio.Nationality, &bio.Ethnicity, &bio.ReligiousAffiliation,
		&bio.RelationshipStatus, &bio.Children, &bio.Pets, &bio.Hobbies, &bio.FavoriteBooks,
		&bio.FavoriteMovies, &bio.FavoriteTVShows, &bio.FavoriteMusicGenres, &bio.FavoriteSports,
		&bio.FavoriteCuisines, &bio.DietaryPreferences, &bio.TravelExperience,
		&bio.BucketListDestinations, &bio.ProfessionalSkills, &bio.Certifications,
		&bio.AwardsAchievements, &bio.VolunteerExperience, &bio.CausesPassionateAbout,
		&bio.PoliticalViews, &bio.PersonalityType, &bio.CommunicationStylePreference,
		&bio.LearningStyle, &bio.LifeGoals, &bio.PersonalMotto, &bio.BiggestFear,
		&bio.GreatestStrength, &bio.AreasForPersonalGrowth, &bio.RoleModels, &bio.FavoriteQuote,
		&bio.MostEmbarrassingMoment, &bio.ProudestAccomplishment, &bio.IdealWeekendActivity,
		&bio.MorningOrNight, &bio.SocialMediaHandles,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.Bio{}, nil
		}
		return models.Bio{}, fmt.Errorf("failed to fetch search bio for user ID %d: %v", userID, err)
	}

	return bio, nil
}

func FetchIncomingRequests(userID int) (models.Incoming_Requests, error) {

	// Query to fetch connections for the user from the database
	query := `
        SELECT senders
        FROM incoming_requests
        WHERE user_id = $1
    `

	var incomingRequests models.Incoming_Requests
	incomingRequests.UserID = userID

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return models.Incoming_Requests{}, fmt.Errorf("failed to fetch connections for user ID %d: %v", userID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var sendersArray sql.NullString
		err := rows.Scan(&sendersArray)
		if err != nil {
			return models.Incoming_Requests{}, fmt.Errorf("error scanning row: %v", err)
		}

		if sendersArray.Valid {
			// Extract sender IDs from the PostgreSQL array string representation
			sendersStr := sendersArray.String

			// Check if the string representation is "{{} true}"
			if sendersStr == "{}" {
				incomingRequests.SendersIDs = nil // Treat as empty slice or null
			} else {
				// Process normal array representation
				sendersStr = strings.TrimPrefix(sendersStr, "{")
				sendersStr = strings.TrimSuffix(sendersStr, "}")
				senderIDs := strings.Split(sendersStr, ",")
				for _, idStr := range senderIDs {
					id, err := strconv.Atoi(strings.TrimSpace(idStr))
					if err != nil {
						return models.Incoming_Requests{}, fmt.Errorf("error converting sender ID to int: %v", err)
					}
					incomingRequests.SendersIDs = append(incomingRequests.SendersIDs, id)
				}
			}
		} else {
			incomingRequests.SendersIDs = nil // Treat as empty slice or null
		}
	}

	if err := rows.Err(); err != nil {
		return models.Incoming_Requests{}, fmt.Errorf("error iterating over rows: %v", err)
	}

	// Fetch the main user (receiver)
	user, err := FetchUser(userID)
	if err != nil {
		return models.Incoming_Requests{}, fmt.Errorf("error fetching user with ID %d: %v", userID, err)
	}
	incomingRequests.User = &user

	// Fetch sender users
	incomingRequests.SenderUsers = make([]*models.User, 0, len(incomingRequests.SendersIDs))
	for _, senderID := range incomingRequests.SendersIDs {
		sender, err := FetchUser(senderID)
		if err != nil {
			return models.Incoming_Requests{}, fmt.Errorf("error fetching sender with ID %d: %v", senderID, err)
		}
		incomingRequests.SenderUsers = append(incomingRequests.SenderUsers, &sender)
	}

	return incomingRequests, nil
}

func FetchOutgoingRequests(userID int) (models.Outgoing_Requests, error) {
	// Query to fetch connections for the user from the database
	query := `
        SELECT receivers
        FROM outgoing_requests
        WHERE user_id = $1
    `

	var outgoingRequests models.Outgoing_Requests
	outgoingRequests.UserID = userID

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return models.Outgoing_Requests{}, fmt.Errorf("failed to fetch connections for user ID %d: %v", userID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var receiversArray sql.NullString
		err := rows.Scan(&receiversArray)
		if err != nil {
			return models.Outgoing_Requests{}, fmt.Errorf("error scanning row: %v", err)
		}

		if receiversArray.Valid {
			// Extract receiver IDs from the PostgreSQL array string representation
			receiversStr := receiversArray.String

			// Check if the string representation is "{{} true}"
			if receiversStr == "{}" {
				outgoingRequests.ReceiversIDs = nil // Treat as empty slice or null
			} else {
				// Process normal array representation
				receiversStr = strings.TrimPrefix(receiversStr, "{")
				receiversStr = strings.TrimSuffix(receiversStr, "}")
				receiverIDs := strings.Split(receiversStr, ",")
				for _, idStr := range receiverIDs {
					id, err := strconv.Atoi(strings.TrimSpace(idStr))
					if err != nil {
						return models.Outgoing_Requests{}, fmt.Errorf("error converting receiver ID to int: %v", err)
					}
					outgoingRequests.ReceiversIDs = append(outgoingRequests.ReceiversIDs, id)
				}
			}
		} else {
			outgoingRequests.ReceiversIDs = nil // Treat as empty slice or null
		}

	}

	if err := rows.Err(); err != nil {
		return models.Outgoing_Requests{}, fmt.Errorf("error iterating over rows: %v", err)
	}

	// Fetch the main user (receiver)
	user, err := FetchUser(userID)
	if err != nil {
		return models.Outgoing_Requests{}, fmt.Errorf("error fetching user with ID %d: %v", userID, err)
	}
	outgoingRequests.User = &user

	// Fetch sender users
	outgoingRequests.ReceivedUsers = make([]*models.User, 0, len(outgoingRequests.ReceiversIDs))
	for _, receiverID := range outgoingRequests.ReceiversIDs {
		receiver, err := FetchUser(receiverID)
		if err != nil {
			return models.Outgoing_Requests{}, fmt.Errorf("error fetching receiver with ID %d: %v", receiverID, err)
		}
		outgoingRequests.ReceivedUsers = append(outgoingRequests.ReceivedUsers, &receiver)
	}

	return outgoingRequests, nil
}

func FetchBlackList(userID int) (models.Black_List, error) {
	// Query to fetch connections for the user from the database
	query := `
		SELECT blacklisted
		FROM black_list
		WHERE user_id = $1
		`

	var blackList models.Black_List
	blackList.UserID = userID

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return models.Black_List{}, fmt.Errorf("failed to fetch blacklist for user ID %d: %v", userID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var blacklistedArray sql.NullString
		err := rows.Scan(&blacklistedArray)
		if err != nil {
			return models.Black_List{}, fmt.Errorf("error scanning row: %v", err)
		}

		if blacklistedArray.Valid {
			// Extract receiver IDs from the PostgreSQL array string representation
			blacklistedStr := blacklistedArray.String

			// Check if the string representation is "{{} true}"
			if blacklistedStr == "{}" {
				blackList.BlackListedIDs = nil // Treat as empty slice or null
			} else {
				// Process normal array representation
				blacklistedStr = strings.TrimPrefix(blacklistedStr, "{")
				blacklistedStr = strings.TrimSuffix(blacklistedStr, "}")
				blacklistedIDs := strings.Split(blacklistedStr, ",")
				for _, idStr := range blacklistedIDs {
					id, err := strconv.Atoi(strings.TrimSpace(idStr))
					if err != nil {
						return models.Black_List{}, fmt.Errorf("error converting  ID to int: %v", err)
					}
					blackList.BlackListedIDs = append(blackList.BlackListedIDs, id)
				}
			}
		} else {
			blackList.BlackListedIDs = nil // Treat as empty slice or null
		}

	}

	if err := rows.Err(); err != nil {
		return models.Black_List{}, fmt.Errorf("error iterating over rows: %v", err)
	}

	// Fetch the main user (receiver)
	user, err := FetchUser(userID)
	if err != nil {
		return models.Black_List{}, fmt.Errorf("error fetching user with ID %d: %v", userID, err)
	}
	blackList.User = &user

	// Fetch sender users
	blackList.BlackListedUsers = make([]*models.User, 0, len(blackList.BlackListedIDs))
	for _, receiverID := range blackList.BlackListedIDs {
		receiver, err := FetchUser(receiverID)
		if err != nil {
			return models.Black_List{}, fmt.Errorf("error fetching receiver with ID %d: %v", receiverID, err)
		}
		blackList.BlackListedUsers = append(blackList.BlackListedUsers, &receiver)
	}

	return blackList, nil
}

func FetchUserLocation(userID int) (*models.Location, error) {
	var location models.Location
	query := `SELECT user_id, location, radius, latitude, longitude FROM location WHERE user_id = $1`
	err := db.DB.QueryRow(query, userID).Scan(&location.UserID, &location.Location, &location.Radius, &location.Latitude, &location.Longitude)
	if err != nil {
		if err == sql.ErrNoRows {
			// No location found, return default location object
			return &models.Location{
				UserID:    userID,
				Location:  "",
				Radius:    0,
				Latitude:  0.0,
				Longitude: 0.0,
			}, nil
		}
		return nil, fmt.Errorf("failed to fetch location: %v", err)
	}
	return &location, nil
}

func FetchUsersLocationsExcludingIDs(userIDs []int) ([]models.Location, error) {
	var locations []models.Location

	// Prepare placeholders for user IDs
	placeholders := make([]string, len(userIDs))
	for i, _ := range userIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}

	// Construct the query with excluded user IDs
	query := fmt.Sprintf(`
        SELECT user_id, latitude, longitude, radius
        FROM location
        WHERE user_id NOT IN (%s) AND location != ''
    `, strings.Join(placeholders, ","))

	// Append user IDs to the end of the arguments slice
	args := make([]interface{}, len(userIDs))
	for i, id := range userIDs {
		args[i] = id
	}

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users' locations: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var loc models.Location
		if err := rows.Scan(&loc.UserID, &loc.Latitude, &loc.Longitude, &loc.Radius); err != nil {
			return nil, fmt.Errorf("error scanning row: %v", err)
		}
		locations = append(locations, loc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return locations, nil
}

func FetchImportantFields(userID int) (*models.ImportantFields, error) {
	query := `
	SELECT user_id, field_names
	FROM important_fields
	WHERE user_id = $1
`

	var fields models.ImportantFields
	row := db.DB.QueryRow(query, userID)
	var fieldNamesArray sql.NullString

	err := row.Scan(&fields.UserID, &fieldNamesArray)
	if err != nil {
		if err == sql.ErrNoRows {
			return &models.ImportantFields{UserID: userID, FieldNames: []string{}}, nil // Return empty array
		}
		return nil, fmt.Errorf("error retrieving important fields: %v", err)
	}

	// Check if fieldNamesArray is valid (not NULL)
	if fieldNamesArray.Valid {
		// Convert PostgreSQL array string to Go slice
		fieldNames := strings.Split(fieldNamesArray.String, ",")
		fields.FieldNames = fieldNames
	} else {
		fields.FieldNames = []string{} // Empty array if fieldNamesArray is NULL
	}

	return &fields, nil
}
