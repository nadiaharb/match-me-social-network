package controllers

import (
	"database/sql"
	"fmt"
	"match-me-web/db"
	"match-me-web/models"
	"match-me-web/services"
)

/*

   /users/{id}: which returns the user's name and link to the profile picture.
   /users/{id}/profile: which returns the users "about me" type information.
   /users/{id}/bio: which returns the users biographical data (the data used to power recommendations).
   /me: which is a shortcut to /users/{id} for the authenticated user. You should also implement /me/profile and /me/bio.
   /recommendations: which returns a maximum of 10 recommendations, containing only the id and nothing else.
   /connections: which returns a list connected profiles, containing only the id and nothing else.


*/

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

// /api/recommendations
func FetchRecommendations(userID int) ([]models.Recommendation, error) {
	// Query to fetch recommended user IDs for the user from the database
	query := `
         SELECT user_id, recommendation_id
        FROM recommendations
        WHERE user_id = $1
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
		err := rows.Scan(&recommendation.UserID, &recommendation.RecommendationID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan recommendation row: %v", err)
		}
		recommendations = append(recommendations, recommendation)
	}

	// Check for errors during rows iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over recommendation rows: %v", err)
	}
	if len(recommendations) > 10 {
		//ADd functionality to return best matched
		recommendations = recommendations[:10]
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

func FetchUserBio(userID int) (map[string]interface{}, error) {
	// Query to check if user exists
	userExistsQuery := `SELECT COUNT(1) FROM users WHERE id = $1`
	var userExists int
	err := db.DB.QueryRow(userExistsQuery, userID).Scan(&userExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check if user exists: %v", err)
	}

	if userExists == 0 {
		return nil, fmt.Errorf("user not found for user ID %d", userID)
	}
	query := `
        SELECT 
            user_id, full_name, age, gender, pronouns, occupation, company, industry, 
            education_level, alma_mater, languages_spoken, location, hometown, nationality, 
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
		&bio.UserID, &bio.FullName, &bio.Age, &bio.Gender, &bio.Pronouns, &bio.Occupation,
		&bio.Company, &bio.Industry, &bio.EducationLevel, &bio.AlmaMater, &bio.LanguagesSpoken,
		&bio.Location, &bio.Hometown, &bio.Nationality, &bio.Ethnicity, &bio.ReligiousAffiliation,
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
			return nil, nil
		}
		return nil, fmt.Errorf("failed to fetch bio for user ID %d: %v", userID, err)
	}

	// Create a map to hold non-empty fields
	bioMap := services.CreateNonEmptyBioMap(bio)

	return bioMap, nil
}
