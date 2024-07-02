package models

import (
	"fmt"
	"match-me-web/db"
)

func (user *User) AddUser() error {
	// Hash the password

	query := `
    INSERT INTO users (name, profile_picture, about_me, email, password)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING id
    `

	var userID int
	err := db.DB.QueryRow(query,
		user.Name,
		user.ProfilePicture,
		user.AboutMe,
		user.Email,
		user.Password, // Use the hashed password
	).Scan(&userID)

	if err != nil {
		return fmt.Errorf("error inserting user into database: %v", err)
	}

	// Optionally, you can update the user's ID if you need it
	user.ID = userID

	return nil
}

func (user User) DeleteUser() error {
	query := `
	DELETE FROM users
	WHERE id=$1
	`
	_, err := db.DB.Exec(query, user.ID)
	if err != nil {
		return fmt.Errorf("error deleting user from database: %v", err)
	}
	return nil
}

// Should probably be refactored into separate functions.
// update bio, about me or profile pic
func (user *User) UpdateUser(userID int, name, aboutMe, profilePicture string) error {
	query := `
        UPDATE users
        SET name = $2, about_me = $3, profile_picture = $4
        WHERE id = $1
    `
	_, err := db.DB.Exec(query, userID, name, aboutMe, profilePicture)
	if err != nil {
		return fmt.Errorf("error updating user in database: %v", err)
	}
	return nil
}

func (bio *Bio) UpdateBio(userID int) error {
	var exists int
	err := db.DB.QueryRow("SELECT COUNT(1) FROM bio WHERE user_id = $1", userID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("error checking bio existence: %v", err)
	}

	if exists > 0 {
		// Bio exists, update it
		query := `
			UPDATE bio
			SET 
				full_name = $2, age = $3, gender = $4, pronouns = $5, occupation = $6,
				company = $7, industry = $8, education_level = $9, alma_mater = $10, 
				languages_spoken = $11, location = $12, hometown = $13, nationality = $14, 
				ethnicity = $15, religious_affiliation = $16, relationship_status = $17, 
				children = $18, pets = $19, hobbies = $20, favorite_books = $21, 
				favorite_movies = $22, favorite_tv_shows = $23, favorite_music_genres = $24, 
				favorite_sports = $25, favorite_cuisines = $26, dietary_preferences = $27, 
				travel_experience = $28, bucket_list_destinations = $29, professional_skills = $30, 
				certifications = $31, awards_achievements = $32, volunteer_experience = $33, 
				causes_passionate_about = $34, political_views = $35, personality_type = $36, 
				communication_style_preference = $37, learning_style = $38, life_goals = $39, 
				personal_motto = $40, biggest_fear = $41, greatest_strength = $42, 
				areas_for_personal_growth = $43, role_models = $44, favorite_quote = $45, 
				most_embarrassing_moment = $46, proudest_accomplishment = $47, 
				ideal_weekend_activity = $48, morning_or_night = $49, social_media_handles = $50
			WHERE user_id = $1
		`
		_, err := db.DB.Exec(query, userID, bio.FullName, bio.Age, bio.Gender, bio.Pronouns, bio.Occupation, bio.Company, bio.Industry,
			bio.EducationLevel, bio.AlmaMater, bio.LanguagesSpoken, bio.Location, bio.Hometown, bio.Nationality, bio.Ethnicity,
			bio.ReligiousAffiliation, bio.RelationshipStatus, bio.Children, bio.Pets, bio.Hobbies, bio.FavoriteBooks,
			bio.FavoriteMovies, bio.FavoriteTVShows, bio.FavoriteMusicGenres, bio.FavoriteSports, bio.FavoriteCuisines,
			bio.DietaryPreferences, bio.TravelExperience, bio.BucketListDestinations, bio.ProfessionalSkills, bio.Certifications,
			bio.AwardsAchievements, bio.VolunteerExperience, bio.CausesPassionateAbout, bio.PoliticalViews, bio.PersonalityType,
			bio.CommunicationStylePreference, bio.LearningStyle, bio.LifeGoals, bio.PersonalMotto, bio.BiggestFear,
			bio.GreatestStrength, bio.AreasForPersonalGrowth, bio.RoleModels, bio.FavoriteQuote, bio.MostEmbarrassingMoment,
			bio.ProudestAccomplishment, bio.IdealWeekendActivity, bio.MorningOrNight, bio.SocialMediaHandles)

		if err != nil {
			return fmt.Errorf("error updating bio in database: %v", err)
		}
	} else {
		// Bio does not exist, insert it
		query := `
			INSERT INTO bio (
				user_id, full_name, age, gender, pronouns, occupation, company, industry, education_level, alma_mater, 
				languages_spoken, location, hometown, nationality, ethnicity, religious_affiliation, relationship_status, 
				children, pets, hobbies, favorite_books, favorite_movies, favorite_tv_shows, favorite_music_genres, 
				favorite_sports, favorite_cuisines, dietary_preferences, travel_experience, bucket_list_destinations, 
				professional_skills, certifications, awards_achievements, volunteer_experience, causes_passionate_about, 
				political_views, personality_type, communication_style_preference, learning_style, life_goals, 
				personal_motto, biggest_fear, greatest_strength, areas_for_personal_growth, role_models, favorite_quote, 
				most_embarrassing_moment, proudest_accomplishment, ideal_weekend_activity, morning_or_night, social_media_handles
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, 
				$26, $27, $28, $29, $30, $31, $32, $33, $34, $35, $36, $37, $38, $39, $40, $41, $42, $43, $44, $45, $46, $47, $48, $49, $50)
		`
		_, err := db.DB.Exec(query, userID, bio.FullName, bio.Age, bio.Gender, bio.Pronouns, bio.Occupation, bio.Company, bio.Industry,
			bio.EducationLevel, bio.AlmaMater, bio.LanguagesSpoken, bio.Location, bio.Hometown, bio.Nationality, bio.Ethnicity,
			bio.ReligiousAffiliation, bio.RelationshipStatus, bio.Children, bio.Pets, bio.Hobbies, bio.FavoriteBooks,
			bio.FavoriteMovies, bio.FavoriteTVShows, bio.FavoriteMusicGenres, bio.FavoriteSports, bio.FavoriteCuisines,
			bio.DietaryPreferences, bio.TravelExperience, bio.BucketListDestinations, bio.ProfessionalSkills, bio.Certifications,
			bio.AwardsAchievements, bio.VolunteerExperience, bio.CausesPassionateAbout, bio.PoliticalViews, bio.PersonalityType,
			bio.CommunicationStylePreference, bio.LearningStyle, bio.LifeGoals, bio.PersonalMotto, bio.BiggestFear,
			bio.GreatestStrength, bio.AreasForPersonalGrowth, bio.RoleModels, bio.FavoriteQuote, bio.MostEmbarrassingMoment,
			bio.ProudestAccomplishment, bio.IdealWeekendActivity, bio.MorningOrNight, bio.SocialMediaHandles)

		if err != nil {
			return fmt.Errorf("error inserting bio into database: %v", err)
		}
	}

	return nil
}

// Idk, don't these guys need some sort of check to see if any
// recommendations/connections already exist?

// should be MODIFIED????
func (user User) AddRecommendation(recommendationID int) error {

	query := `
        SELECT COUNT(*)
        FROM user_recommendations
        WHERE user_id = $1 AND recommendation_id = $2
    `
	var count int
	err := db.DB.QueryRow(query, user.ID, recommendationID).Scan(&count)
	if err != nil {
		return fmt.Errorf("error checking existing recommendation: %v", err)
	}

	if count > 0 {
		return fmt.Errorf("recommendation already exists for user %d", user.ID)
	}

	insertQuery := `
        INSERT INTO user_recommendations (user_id, recommendation_id)
        VALUES ($1, $2)
    `
	_, err = db.DB.Exec(insertQuery, user.ID, recommendationID)
	if err != nil {
		return fmt.Errorf("error adding recommendation to user: %v", err)
	}
	return nil
}

// should be MODIFIED????
func (user User) AddConnection(connectionID int) error {
	query := `
        INSERT INTO user_connections (user_id, connection_id)
        VALUES ($1, $2)
    `
	_, err := db.DB.Exec(query, user.ID, connectionID)
	if err != nil {
		return fmt.Errorf("error adding connection to user: %v", err)
	}
	return nil
}
