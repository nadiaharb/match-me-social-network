package models

import (
	"database/sql"
	"fmt"
	"log"
	"match-me-web/db"
	"match-me-web/internal"
	"match-me-web/utility"
	"strings"

	"github.com/lib/pq"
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

	user.ID = userID
	//set the name field to user+userId e.g. user123
	user.Name = fmt.Sprintf("user%d", userID)
	updateQuery := `
    UPDATE users
    SET name = $1
    WHERE id = $2
    `
	_, err = db.DB.Exec(updateQuery, user.Name, userID)
	if err != nil {
		return fmt.Errorf("error updating user name in database: %v", err)
	}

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

// GetUserNamesByIDs fetches user names by their IDs using the existing GetUserByID function
func GetUserNamesByIDs(userIDs []int) (map[int]string, error) {
	userNames := make(map[int]string)
	for _, userID := range userIDs {
		username, err := getUserByID(userID)
		if err != nil {
			return nil, fmt.Errorf("error fetching user by ID %d: %v", userID, err)
		}
		userNames[userID] = username
	}
	return userNames, nil
}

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
        pronouns = $2,
        occupation = $3,
        company = $4,
        industry = $5,
        education_level = $6,
        alma_mater = $7,
        languages_spoken = $8,
        hometown = $9,
        nationality = $10,
        ethnicity = $11,
        religious_affiliation = $12,
        relationship_status = $13,
        children = $14,
        pets = $15,
        hobbies = $16,
        favorite_books = $17,
        favorite_movies = $18,
        favorite_tv_shows = $19,
        favorite_music_genres = $20,
        favorite_sports = $21,
        favorite_cuisines = $22,
        dietary_preferences = $23,
        travel_experience = $24,
        bucket_list_destinations = $25,
        professional_skills = $26,
        certifications = $27,
        awards_achievements = $28,
        volunteer_experience = $29,
        causes_passionate_about = $30,
        political_views = $31,
        personality_type = $32,
        communication_style_preference = $33,
        learning_style = $34,
        life_goals = $35,
        personal_motto = $36,
        biggest_fear = $37,
        greatest_strength = $38,
        areas_for_personal_growth = $39,
        role_models = $40,
        favorite_quote = $41,
        most_embarrassing_moment = $42,
        proudest_accomplishment = $43,
        ideal_weekend_activity = $44,
        morning_or_night = $45,
        social_media_handles = $46
    WHERE user_id = $1;
`
		_, err := db.DB.Exec(query, userID, bio.Pronouns, bio.Occupation, bio.Company, bio.Industry,
			bio.EducationLevel, bio.AlmaMater, bio.LanguagesSpoken, bio.Hometown, bio.Nationality, bio.Ethnicity,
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
        user_id, pronouns, occupation, company, industry, education_level, alma_mater, 
        languages_spoken, hometown, nationality, ethnicity, religious_affiliation, relationship_status, 
        children, pets, hobbies, favorite_books, favorite_movies, favorite_tv_shows, favorite_music_genres, 
        favorite_sports, favorite_cuisines, dietary_preferences, travel_experience, bucket_list_destinations, 
        professional_skills, certifications, awards_achievements, volunteer_experience, causes_passionate_about, 
        political_views, personality_type, communication_style_preference, learning_style, life_goals, 
        personal_motto, biggest_fear, greatest_strength, areas_for_personal_growth, role_models, favorite_quote, 
        most_embarrassing_moment, proudest_accomplishment, ideal_weekend_activity, morning_or_night, social_media_handles
    ) VALUES (
        $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, 
        $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35, $36, $37, $38, 
        $39, $40, $41, $42, $43, $44, $45, $46
    );
`
		_, err := db.DB.Exec(query, userID, bio.Pronouns, bio.Occupation, bio.Company, bio.Industry,
			bio.EducationLevel, bio.AlmaMater, bio.LanguagesSpoken, bio.Hometown, bio.Nationality, bio.Ethnicity,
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

func (user User) AddRecommendation(recommendationID, points int) error {
	upsertQuery := `
        INSERT INTO recommendations (user_id, recommendation_id, points)
        VALUES ($1, $2, $3)
        ON CONFLICT (user_id, recommendation_id)
        DO UPDATE SET points = EXCLUDED.points
    `
	_, err := db.DB.Exec(upsertQuery, user.ID, recommendationID, points)
	if err != nil {
		return fmt.Errorf("error adding or updating recommendation: %v", err)
	}
	return nil
}

func (user User) AddConnection(userID, connectionID int) error {
	existingConnectionQuery := `
        SELECT COUNT(*)
        FROM connections
        WHERE user_id = $1 AND connection_id = $2
    `

	var count int
	err := db.DB.QueryRow(existingConnectionQuery, userID, connectionID).Scan(&count)
	if err != nil {
		return fmt.Errorf("error checking existing connection: %v", err)
	}

	if count > 0 {
		return fmt.Errorf("connection already exists for user %d", user.ID)
	}
	query := `
        INSERT INTO connections (user_id, connection_id)
        VALUES ($1, $2)
    `
	_, err = db.DB.Exec(query, userID, connectionID)
	if err != nil {
		return fmt.Errorf("error adding connection to user: %v", err)
	}

	return nil
}

func (user User) DeleteConnection(userID, connectionID int) error {
	// Check if connection exists
	existingConnectionQuery := `
        SELECT COUNT(*)
        FROM connections
        WHERE user_id = $1 AND connection_id = $2
    `

	var count int
	err := db.DB.QueryRow(existingConnectionQuery, userID, connectionID).Scan(&count)
	if err != nil {
		return fmt.Errorf("error checking existing connection: %v", err)
	}

	// If count is 0, connection does not exist
	if count == 0 {
		return fmt.Errorf("connection does not exist for user %d", user.ID)
	}

	// Delete the connection
	deleteQuery := `
        DELETE FROM connections
        WHERE user_id = $1 AND connection_id = $2
    `

	_, err = db.DB.Exec(deleteQuery, userID, connectionID)
	if err != nil {
		return fmt.Errorf("error deleting connection: %v", err)
	}

	return nil
}

func (user User) DeleteRecommendation(userID, recommendationID int) error {
	// Check if connection exists
	existingConnectionQuery := `
        SELECT COUNT(*)
        FROM recommendations
        WHERE user_id = $1 AND recommendation_id = $2
    `

	var count int
	err := db.DB.QueryRow(existingConnectionQuery, userID, recommendationID).Scan(&count)
	if err != nil {
		return fmt.Errorf("error checking existing connection: %v", err)
	}

	// If count is 0, connection does not exist
	if count == 0 {
		return fmt.Errorf("recommendation does not exist for user %d", user.ID)
	}

	// Delete the rec
	deleteQuery := `
        DELETE FROM recommendations
        WHERE user_id = $1 AND recommendation_id = $2
    `

	_, err = db.DB.Exec(deleteQuery, userID, recommendationID)
	if err != nil {
		return fmt.Errorf("error deleting recommendation: %v", err)
	}

	return nil
}

func (user *User) DeleteAllRecommendationsByUserID(userID int) error {
	// SQL delete query
	deleteQuery := `
        DELETE FROM recommendations
        WHERE user_id = $1
    `

	// Execute the delete query
	_, err := db.DB.Exec(deleteQuery, userID)
	if err != nil {
		return fmt.Errorf("failed to delete recommendations for user %d: %v", userID, err)
	}

	return nil
}

func (user *User) AddOutgoingRequest(userID int, receiverID int) error {

	// Check if userID is equal to receiverID
	if userID == receiverID {
		return fmt.Errorf("error adding outgoing request: user cannot send a request to themselves")
	}

	// Check if receiverID is already in the array
	existingReceiversQuery := `
        SELECT receivers FROM outgoing_requests WHERE user_id = $1
    `
	var receivers []int
	// Execute query and scan results
	rows, err := db.DB.Query(existingReceiversQuery, userID)
	if err != nil {
		log.Fatal("Error querying database: ", err)
	}
	defer rows.Close()

	// Iterate through rows
	for rows.Next() {
		var receiversArray pq.Int64Array
		if err := rows.Scan(&receiversArray); err != nil {
			log.Fatal("Error scanning row: ", err)
		}

		receivers = make([]int, len(receiversArray))
		for i, v := range receiversArray {
			receivers[i] = int(v)
		}
	}

	if err := rows.Err(); err != nil {
		log.Fatal("Error iterating through rows: ", err)
	}
	for _, id := range receivers {
		//internal.Logger.Print(receiver, id)
		if id == receiverID {
			return fmt.Errorf("receiver %d already exists in outgoing requests", receiverID)
		}
	}

	// Insert or update the outgoing request
	query := `
    INSERT INTO outgoing_requests (user_id, receivers)
        VALUES ($1, ARRAY[$2::integer])
        ON CONFLICT (user_id)
        DO UPDATE SET receivers = array_append(outgoing_requests.receivers, $2::integer)
`

	_, err = db.DB.Exec(query, userID, receiverID)
	internal.Logger.Println(err, userID, receiverID)
	if err != nil {
		return fmt.Errorf("error adding outgoing request: %v", err)
	}

	// Add the corresponding incoming request
	err = user.AddIncomingRequest(receiverID, userID)
	if err != nil {
		return fmt.Errorf("error adding corresponding incoming request: %v", err)
	}

	return nil
}

func (user *User) AddIncomingRequest(userID int, senderID int) error {
	// Check if userID is equal to senderID
	if userID == senderID {
		return fmt.Errorf("error adding incoming request: user cannot send a request to themselves")
	}

	// Check if senderID is already in the array
	existingSendersQuery := `
        SELECT senders FROM incoming_requests WHERE user_id = $1
    `
	var senders []int
	rows, err := db.DB.Query(existingSendersQuery, userID)
	if err != nil {
		log.Fatal("Error querying database: ", err)
	}
	defer rows.Close()
	// Iterate through rows
	for rows.Next() {
		var sendersArray pq.Int64Array // Use pq.Int64Array for integer arrays
		if err := rows.Scan(&sendersArray); err != nil {
			log.Fatal("Error scanning row: ", err)
		}

		// Convert pq.Int64Array to []int
		senders = make([]int, len(sendersArray))
		for i, v := range sendersArray {
			senders[i] = int(v)
		}
	}

	// Check for errors during iteration
	if err := rows.Err(); err != nil {
		log.Fatal("Error iterating through rows: ", err)
	}

	for _, id := range senders {
		if id == senderID {
			return fmt.Errorf("sender %d already exists in incoming requests", senderID)
		}
	}

	query := `
           INSERT INTO incoming_requests (user_id, senders)
        VALUES ($1, ARRAY[$2::integer])
        ON CONFLICT (user_id)
        DO UPDATE SET senders = array_append(incoming_requests.senders, $2::integer)
    `
	_, err = db.DB.Exec(query, userID, senderID)

	if err != nil {
		return fmt.Errorf("error adding incoming request: %v", err)
	}
	/*
		err = user.AddOutgoingRequest(senderID, userID)
		if err != nil {
			return fmt.Errorf("error adding corresponding incoming request: %v", err)
		}
	*/
	return nil
}

func (user *User) DeleteIncomingRequest(userID int, senderID int) error {

	existingRequestQuery := `
        SELECT senders
        FROM incoming_requests
        WHERE user_id = $1
    `

	var sendersArray string

	err := db.DB.QueryRow(existingRequestQuery, userID).Scan(&sendersArray)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("incoming request not found for userID %d", userID)
		}
		return fmt.Errorf("error checking existing incoming request: %v", err)
	}

	senders, err := utility.ParseIntArray(sendersArray)
	if err != nil {
		return fmt.Errorf("error parsing senders array: %v", err)
	}

	indexToDelete := -1
	for i, id := range senders {
		if id == senderID {
			indexToDelete = i
			break
		}
	}

	// If senderID is not found in senders array, return error
	if indexToDelete == -1 {
		return fmt.Errorf("sender %d not found in incoming requests for userID %d", senderID, userID)
	}

	// Remove senderID from senders array
	senders = append(senders[:indexToDelete], senders[indexToDelete+1:]...)

	// Convert senders slice back to PostgreSQL array format
	sendersArray = utility.FormatIntArray(senders)

	// Update the incoming request with the modified senders array
	updateQuery := `
        UPDATE incoming_requests
        SET senders = $1
        WHERE user_id = $2
    `

	_, err = db.DB.Exec(updateQuery, sendersArray, userID)
	if err != nil {
		return fmt.Errorf("error updating incoming request: %v", err)
	}

	// Also delete the corresponding outgoing request
	err = user.DeleteOutgoingRequest(senderID, userID)
	fmt.Println("518 DELETED OUTG from", senderID, "TO", userID)
	if err != nil {
		return fmt.Errorf("error deleting corresponding outgoing request: %v", err)
	}

	return nil
}

func (user *User) DeleteOutgoingRequest(userID int, receiverID int) error {
	// Check if the outgoing request exists
	existingRequestQuery := `
        SELECT receivers
        FROM outgoing_requests
        WHERE user_id = $1
    `

	var receiversArray string

	err := db.DB.QueryRow(existingRequestQuery, userID).Scan(&receiversArray)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("outgoing request not found for userID %d", userID)
		}
		return fmt.Errorf("error checking existing outgoing request: %v", err)
	}

	receivers, err := utility.ParseIntArray(receiversArray)
	if err != nil {
		return fmt.Errorf("error parsing receivers array: %v", err)
	}

	// Find index of receiverID in receivers array
	indexToDelete := -1
	for i, id := range receivers {
		if id == receiverID {
			indexToDelete = i
			break
		}
	}

	if indexToDelete == -1 {
		return fmt.Errorf("receiver %d not found in outgoing requests for userID %d", receiverID, userID)
	}

	receivers = append(receivers[:indexToDelete], receivers[indexToDelete+1:]...)

	receiversArray = utility.FormatIntArray(receivers)

	updateQuery := `
        UPDATE outgoing_requests
        SET receivers = $1
        WHERE user_id = $2
    `

	_, err = db.DB.Exec(updateQuery, receiversArray, userID)
	if err != nil {
		return fmt.Errorf("error updating outgoing request: %v", err)
	}

	return nil
}

func (user *User) AddToBlackListReq(userID int, blacklistedID int) error {

	if userID == blacklistedID {
		return fmt.Errorf("error adding to black list: user cannot send a request to themselves")
	}

	existingReceiversQuery := `
        SELECT blacklisted FROM black_list WHERE user_id = $1
    `
	var black_listed []int
	rows, err := db.DB.Query(existingReceiversQuery, userID)
	if err != nil {
		log.Fatal("Error querying database: ", err)
	}
	defer rows.Close()

	// Iterate through rows
	for rows.Next() {
		var blackListedArray pq.Int64Array
		if err := rows.Scan(&blackListedArray); err != nil {
			log.Fatal("Error scanning row: ", err)
		}

		black_listed = make([]int, len(blackListedArray))
		for i, v := range blackListedArray {
			black_listed[i] = int(v)
		}
	}

	if err := rows.Err(); err != nil {
		log.Fatal("Error iterating through rows: ", err)
	}
	for _, id := range black_listed {
		if id == blacklistedID {
			return fmt.Errorf("receiver %d already exists in black list", blacklistedID)
		}
	}
	query := `
    INSERT INTO black_list (user_id, blacklisted)
        VALUES ($1, ARRAY[$2::integer])
        ON CONFLICT (user_id)
        DO UPDATE SET blacklisted = array_append(black_list.blacklisted, $2::integer)
`

	_, err = db.DB.Exec(query, userID, blacklistedID)
	fmt.Println(err, userID, blacklistedID)
	if err != nil {
		return fmt.Errorf("error adding to black list: %v", err)
	}
	/*
		//Add the corresponding back
		err = user.AddToBlackListReq(blacklistedID, userID)
		if err != nil {
			return fmt.Errorf("error adding to black list: %v", err)
		}
	*/
	return nil
}

func (user *User) DeleteFromBlackList(userID int, blacklistedID int) error {
	// Check if the outgoing request exists
	existingRequestQuery := `
        SELECT blacklisted
        FROM black_list
        WHERE user_id = $1
    `

	var blackListedArray string

	err := db.DB.QueryRow(existingRequestQuery, userID).Scan(&blackListedArray)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("black list not found for userID %d", userID)
		}
		return fmt.Errorf("error checking existing black list: %v", err)
	}

	receivers, err := utility.ParseIntArray(blackListedArray)
	if err != nil {
		return fmt.Errorf("error parsing receivers array: %v", err)
	}

	// Find index of receiverID in receivers array
	indexToDelete := -1
	for i, id := range receivers {
		if id == blacklistedID {
			indexToDelete = i
			break
		}
	}

	if indexToDelete == -1 {
		return fmt.Errorf("receiver %d not found in black list requests for userID %d", blacklistedID, userID)
	}

	receivers = append(receivers[:indexToDelete], receivers[indexToDelete+1:]...)

	blackListedArray = utility.FormatIntArray(receivers)

	updateQuery := `
        UPDATE black_list
        SET blacklisted = $1
        WHERE user_id = $2
    `

	_, err = db.DB.Exec(updateQuery, blackListedArray, userID)
	if err != nil {
		return fmt.Errorf("error updating black list: %v", err)
	}

	return nil
}

// UpsertLocation inserts or updates a location record in the database
func (user *User) UpdateLocation(location string, radius int, latitude, longitude float64) error {
	// Check if the location exists for the user
	var existingLocation Location
	query := `SELECT user_id, location, radius, latitude, longitude FROM location WHERE user_id = $1`
	err := db.DB.QueryRow(query, user.ID).Scan(&existingLocation.UserID, &existingLocation.Location, &existingLocation.Radius, &existingLocation.Latitude, &existingLocation.Longitude)
	if err != nil {
		if err == sql.ErrNoRows {
			// No existing location found, insert a new record
			insertQuery := `INSERT INTO location (user_id, location, radius, latitude, longitude) VALUES ($1, $2, $3, $4, $5)`
			_, err := db.DB.Exec(insertQuery, user.ID, location, radius, latitude, longitude)
			if err != nil {
				return fmt.Errorf("failed to insert location: %v", err)
			}
			return nil
		}
		return fmt.Errorf("failed to fetch location: %v", err)
	}

	// If existing location found, update the record
	updateQuery := `UPDATE location SET location = $2, radius = $3, latitude = $4, longitude = $5 WHERE user_id = $1`
	_, err = db.DB.Exec(updateQuery, user.ID, location, radius, latitude, longitude)
	if err != nil {
		return fmt.Errorf("failed to update location: %v", err)
	}

	return nil
}

func (user *User) UpdateImportantFields(fieldNames []string) error {
	user.DeleteImportantFields()
	// Convert the slice of field names to a PostgreSQL array string
	fieldNamesArray := "{" + strings.Join(fieldNames, ",") + "}"

	query := `
        INSERT INTO important_fields (user_id, field_names)
        VALUES ($1, $2)
        ON CONFLICT (user_id) DO UPDATE
        SET field_names = array_cat(important_fields.field_names, EXCLUDED.field_names)
    `

	_, err := db.DB.Exec(query, user.ID, fieldNamesArray)
	if err != nil {
		return fmt.Errorf("error updating important fields: %v", err)
	}

	return nil
}

func (user *User) DeleteImportantFields() error {
	query := `
        DELETE FROM important_fields
        WHERE user_id = $1
    `

	_, err := db.DB.Exec(query, user.ID)
	if err != nil {
		return fmt.Errorf("error deleting important fields: %v", err)
	}

	return nil
}

func getUserByID(userID int) (string, error) {
	var username string
	err := db.DB.QueryRow(`SELECT name FROM users WHERE id = $1`, userID).Scan(&username)
	if err != nil {
		return "", fmt.Errorf("error fetching user by ID: %v", err)
	}
	return username, nil
}

func (bio *Bio) UpdateSearchBio(userID int) error {
	var exists int
	err := db.DB.QueryRow("SELECT COUNT(1) FROM search_bio WHERE user_id = $1", userID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("error checking bio existence: %v", err)
	}
	if exists > 0 {
		// Bio exists, update it
		query := `
    UPDATE search_bio
    SET 
        pronouns = $2,
        occupation = $3,
        company = $4,
        industry = $5,
        education_level = $6,
        alma_mater = $7,
        languages_spoken = $8,
        hometown = $9,
        nationality = $10,
        ethnicity = $11,
        religious_affiliation = $12,
        relationship_status = $13,
        children = $14,
        pets = $15,
        hobbies = $16,
        favorite_books = $17,
        favorite_movies = $18,
        favorite_tv_shows = $19,
        favorite_music_genres = $20,
        favorite_sports = $21,
        favorite_cuisines = $22,
        dietary_preferences = $23,
        travel_experience = $24,
        bucket_list_destinations = $25,
        professional_skills = $26,
        certifications = $27,
        awards_achievements = $28,
        volunteer_experience = $29,
        causes_passionate_about = $30,
        political_views = $31,
        personality_type = $32,
        communication_style_preference = $33,
        learning_style = $34,
        life_goals = $35,
        personal_motto = $36,
        biggest_fear = $37,
        greatest_strength = $38,
        areas_for_personal_growth = $39,
        role_models = $40,
        favorite_quote = $41,
        most_embarrassing_moment = $42,
        proudest_accomplishment = $43,
        ideal_weekend_activity = $44,
        morning_or_night = $45,
        social_media_handles = $46
    WHERE user_id = $1;
`
		_, err := db.DB.Exec(query, userID, bio.Pronouns, bio.Occupation, bio.Company, bio.Industry,
			bio.EducationLevel, bio.AlmaMater, bio.LanguagesSpoken, bio.Hometown, bio.Nationality, bio.Ethnicity,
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
    INSERT INTO search_bio (
        user_id, pronouns, occupation, company, industry, education_level, alma_mater, 
        languages_spoken, hometown, nationality, ethnicity, religious_affiliation, relationship_status, 
        children, pets, hobbies, favorite_books, favorite_movies, favorite_tv_shows, favorite_music_genres, 
        favorite_sports, favorite_cuisines, dietary_preferences, travel_experience, bucket_list_destinations, 
        professional_skills, certifications, awards_achievements, volunteer_experience, causes_passionate_about, 
        political_views, personality_type, communication_style_preference, learning_style, life_goals, 
        personal_motto, biggest_fear, greatest_strength, areas_for_personal_growth, role_models, favorite_quote, 
        most_embarrassing_moment, proudest_accomplishment, ideal_weekend_activity, morning_or_night, social_media_handles
    ) VALUES (
        $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, 
        $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35, $36, $37, $38, 
        $39, $40, $41, $42, $43, $44, $45, $46
    );
`
		_, err := db.DB.Exec(query, userID, bio.Pronouns, bio.Occupation, bio.Company, bio.Industry,
			bio.EducationLevel, bio.AlmaMater, bio.LanguagesSpoken, bio.Hometown, bio.Nationality, bio.Ethnicity,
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
