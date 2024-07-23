package models

import (
	"bytes"
	"database/sql"
	"fmt"
	"log"
	"match-me-web/db"
	"match-me-web/internal"
	"strconv"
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

func GetUserByID(userID int) (string, error) {
	var username string
	err := db.DB.QueryRow(`SELECT name FROM users WHERE id = $1`, userID).Scan(&username)
	if err != nil {
		return "", fmt.Errorf("error fetching user by ID: %v", err)
	}
	return username, nil
}

// GetUserNamesByIDs fetches user names by their IDs using the existing GetUserByID function
func GetUserNamesByIDs(userIDs []int) (map[int]string, error) {
	userNames := make(map[int]string)
	for _, userID := range userIDs {
		username, err := GetUserByID(userID)
		if err != nil {
			return nil, fmt.Errorf("error fetching user by ID %d: %v", userID, err)
		}
		userNames[userID] = username
	}
	return userNames, nil
}

// Should probably be refactored into separate functions.
// ?? What should be refactored into separate functions?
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

// should be MODIFIED????
func (user User) AddRecommendation(recommendationID, points int) error {
	query := `
        SELECT COUNT(*)
        FROM recommendations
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
        INSERT INTO recommendations (user_id, recommendation_id, points)
        VALUES ($1, $2, $3)
    `
	_, err = db.DB.Exec(insertQuery, user.ID, recommendationID, points)
	if err != nil {
		return fmt.Errorf("error adding recommendation to user: %v", err)
	}
	return nil
}

// should be MODIFIED????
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

	senders, err := ParseIntArray(sendersArray)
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
	sendersArray = FormatIntArray(senders)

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

	receivers, err := ParseIntArray(receiversArray)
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

	receiversArray = FormatIntArray(receivers)

	updateQuery := `
        UPDATE outgoing_requests
        SET receivers = $1
        WHERE user_id = $2
    `

	_, err = db.DB.Exec(updateQuery, receiversArray, userID)
	if err != nil {
		return fmt.Errorf("error updating outgoing request: %v", err)
	}

	/*
		err = user.DeleteIncomingRequest(receiverID, userID)
		if err != nil {
			return fmt.Errorf("error deleting corresponding incoming request: %v", err)
		}
	*/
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

	//Add the corresponding back
	err = user.AddToBlackListReq(blacklistedID, userID)
	if err != nil {
		return fmt.Errorf("error adding to black list: %v", err)
	}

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

	receivers, err := ParseIntArray(blackListedArray)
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

	blackListedArray = FormatIntArray(receivers)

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

//Helpers

// parse PSQL integer array into  slice of integers
func ParseIntArray(arrStr string) ([]int, error) {
	var result []int

	// Remove curly braces and split by comma
	arrStr = strings.Trim(arrStr, "{}")
	if arrStr == "" {
		return result, nil
	}

	arr := strings.Split(arrStr, ",")
	for _, str := range arr {
		num, err := strconv.Atoi(strings.TrimSpace(str))
		if err != nil {
			return nil, err
		}
		result = append(result, num)
	}

	return result, nil
}

// format  slice of ints into PSQL integer array format
func FormatIntArray(arr []int) string {
	var buf bytes.Buffer
	buf.WriteString("{")
	for i, num := range arr {
		if i > 0 {
			buf.WriteString(",")
		}
		buf.WriteString(strconv.Itoa(num))
	}
	buf.WriteString("}")
	return buf.String()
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
