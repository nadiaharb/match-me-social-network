package services

import (
	"fmt"
	"io"
	"log"
	"match-me-web/db"
	"match-me-web/internal"
	"match-me-web/models"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
)

const (
	uploadDirectory = "./public/static/profile_pics"
)

// canViewProfile checks if a profile can be viewed by the requesting user.
func canViewProfile(requestingUserID, profileUserID string) bool {
	if requestingUserID == profileUserID {
		return true
	}

	var count int
	// Check if there's a recommendation
	err := db.DB.QueryRow("SELECT COUNT(*) FROM recommendations WHERE user_id = $1 AND recommended_user_id = $2", requestingUserID, profileUserID).Scan(&count)
	if err != nil {
		log.Printf("Error checking recommendations: %v", err)
		return false
	}
	if count > 0 {
		return true
	}

	// Check if there's an outstanding connection request
	err = db.DB.QueryRow("SELECT COUNT(*) FROM connections WHERE user_id = $1 AND connected_user_id = $2", requestingUserID, profileUserID).Scan(&count)
	if err != nil {
		log.Printf("Error checking connections: %v", err)
		return false
	}
	if count > 0 {
		return true
	}

	// Check if they are already connected
	err = db.DB.QueryRow("SELECT COUNT(*) FROM connections WHERE user_id = $1 AND connected_user_id = $2 AND accepted = TRUE", requestingUserID, profileUserID).Scan(&count)
	if err != nil {
		log.Printf("Error checking connections: %v", err)
		return false
	}
	if count > 0 {
		return true
	}

	return false
}

// createNonEmptyBioMap creates a map containing only non-empty fields from the Bio struct.
func CreateNonEmptyBioMap(bio models.Bio) map[string]interface{} {
	bioMap := make(map[string]interface{})
	bioMap["user_id"] = bio.UserID
	if bio.FullName != nil && *bio.FullName != "" {
		bioMap["full_name"] = *bio.FullName
	}
	if bio.Age != nil {
		bioMap["age"] = *bio.Age
	}
	if bio.Gender != nil && *bio.Gender != "" {
		bioMap["gender"] = *bio.Gender
	}
	if bio.Pronouns != nil && *bio.Pronouns != "" {
		bioMap["pronouns"] = *bio.Pronouns
	}
	if bio.Occupation != nil && *bio.Occupation != "" {
		bioMap["occupation"] = *bio.Occupation
	}
	if bio.Company != nil && *bio.Company != "" {
		bioMap["company"] = *bio.Company
	}
	if bio.Industry != nil && *bio.Industry != "" {
		bioMap["industry"] = *bio.Industry
	}
	if bio.EducationLevel != nil && *bio.EducationLevel != "" {
		bioMap["education_level"] = *bio.EducationLevel
	}
	if bio.AlmaMater != nil && *bio.AlmaMater != "" {
		bioMap["alma_mater"] = *bio.AlmaMater
	}
	if bio.LanguagesSpoken != nil && *bio.LanguagesSpoken != "" {
		bioMap["languages_spoken"] = *bio.LanguagesSpoken
	}
	if bio.Location != nil && *bio.Location != "" {
		bioMap["location"] = *bio.Location
	}
	if bio.Hometown != nil && *bio.Hometown != "" {
		bioMap["hometown"] = *bio.Hometown
	}
	if bio.Nationality != nil && *bio.Nationality != "" {
		bioMap["nationality"] = *bio.Nationality
	}
	if bio.Ethnicity != nil && *bio.Ethnicity != "" {
		bioMap["ethnicity"] = *bio.Ethnicity
	}
	if bio.ReligiousAffiliation != nil && *bio.ReligiousAffiliation != "" {
		bioMap["religious_affiliation"] = *bio.ReligiousAffiliation
	}
	if bio.RelationshipStatus != nil && *bio.RelationshipStatus != "" {
		bioMap["relationship_status"] = *bio.RelationshipStatus
	}
	if bio.Children != nil {
		bioMap["children"] = *bio.Children
	}
	if bio.Pets != nil && *bio.Pets != "" {
		bioMap["pets"] = *bio.Pets
	}
	if bio.Hobbies != nil && *bio.Hobbies != "" {
		bioMap["hobbies"] = *bio.Hobbies
	}
	if bio.FavoriteBooks != nil && *bio.FavoriteBooks != "" {
		bioMap["favorite_books"] = *bio.FavoriteBooks
	}
	if bio.FavoriteMovies != nil && *bio.FavoriteMovies != "" {
		bioMap["favorite_movies"] = *bio.FavoriteMovies
	}
	if bio.FavoriteTVShows != nil && *bio.FavoriteTVShows != "" {
		bioMap["favorite_tv_shows"] = *bio.FavoriteTVShows
	}
	if bio.FavoriteMusicGenres != nil && *bio.FavoriteMusicGenres != "" {
		bioMap["favorite_music_genres"] = *bio.FavoriteMusicGenres
	}
	if bio.FavoriteSports != nil && *bio.FavoriteSports != "" {
		bioMap["favorite_sports"] = *bio.FavoriteSports
	}
	if bio.FavoriteCuisines != nil && *bio.FavoriteCuisines != "" {
		bioMap["favorite_cuisines"] = *bio.FavoriteCuisines
	}
	if bio.DietaryPreferences != nil && *bio.DietaryPreferences != "" {
		bioMap["dietary_preferences"] = *bio.DietaryPreferences
	}
	if bio.TravelExperience != nil && *bio.TravelExperience != "" {
		bioMap["travel_experience"] = *bio.TravelExperience
	}
	if bio.BucketListDestinations != nil && *bio.BucketListDestinations != "" {
		bioMap["bucket_list_destinations"] = *bio.BucketListDestinations
	}
	if bio.ProfessionalSkills != nil && *bio.ProfessionalSkills != "" {
		bioMap["professional_skills"] = *bio.ProfessionalSkills
	}
	if bio.Certifications != nil && *bio.Certifications != "" {
		bioMap["certifications"] = *bio.Certifications
	}
	if bio.AwardsAchievements != nil && *bio.AwardsAchievements != "" {
		bioMap["awards_achievements"] = *bio.AwardsAchievements
	}
	if bio.VolunteerExperience != nil && *bio.VolunteerExperience != "" {
		bioMap["volunteer_experience"] = *bio.VolunteerExperience
	}
	if bio.CausesPassionateAbout != nil && *bio.CausesPassionateAbout != "" {
		bioMap["causes_passionate_about"] = *bio.CausesPassionateAbout
	}
	if bio.PoliticalViews != nil && *bio.PoliticalViews != "" {
		bioMap["political_views"] = *bio.PoliticalViews
	}
	if bio.PersonalityType != nil && *bio.PersonalityType != "" {
		bioMap["personality_type"] = *bio.PersonalityType
	}
	if bio.CommunicationStylePreference != nil && *bio.CommunicationStylePreference != "" {
		bioMap["communication_style_preference"] = *bio.CommunicationStylePreference
	}
	if bio.LearningStyle != nil && *bio.LearningStyle != "" {
		bioMap["learning_style"] = *bio.LearningStyle
	}
	if bio.LifeGoals != nil && *bio.LifeGoals != "" {
		bioMap["life_goals"] = *bio.LifeGoals
	}
	if bio.PersonalMotto != nil && *bio.PersonalMotto != "" {
		bioMap["personal_motto"] = *bio.PersonalMotto
	}
	if bio.BiggestFear != nil && *bio.BiggestFear != "" {
		bioMap["biggest_fear"] = *bio.BiggestFear
	}
	if bio.GreatestStrength != nil && *bio.GreatestStrength != "" {
		bioMap["greatest_strength"] = *bio.GreatestStrength
	}
	if bio.AreasForPersonalGrowth != nil && *bio.AreasForPersonalGrowth != "" {
		bioMap["areas_for_personal_growth"] = *bio.AreasForPersonalGrowth
	}
	if bio.RoleModels != nil && *bio.RoleModels != "" {
		bioMap["role_models"] = *bio.RoleModels
	}
	if bio.FavoriteQuote != nil && *bio.FavoriteQuote != "" {
		bioMap["favorite_quote"] = *bio.FavoriteQuote
	}
	if bio.MostEmbarrassingMoment != nil && *bio.MostEmbarrassingMoment != "" {
		bioMap["most_embarrassing_moment"] = *bio.MostEmbarrassingMoment
	}
	if bio.ProudestAccomplishment != nil && *bio.ProudestAccomplishment != "" {
		bioMap["proudest_accomplishment"] = *bio.ProudestAccomplishment
	}
	if bio.IdealWeekendActivity != nil && *bio.IdealWeekendActivity != "" {
		bioMap["ideal_weekend_activity"] = *bio.IdealWeekendActivity
	}
	if bio.MorningOrNight != nil && *bio.MorningOrNight != "" {
		bioMap["morning_or_night"] = *bio.MorningOrNight
	}
	if bio.SocialMediaHandles != nil && *bio.SocialMediaHandles != "" {
		bioMap["social_media_handles"] = *bio.SocialMediaHandles
	}

	return bioMap
}

// Is there any reason we need this instead of strconv.Atoi?
// err handling? or ?
func ConvertToInt(value string, w http.ResponseWriter) (int, error) {

	userID, err := strconv.Atoi(value)
	if err != nil {
		internal.Logger.Printf("Error: %v\nInvalid user ID: %v", err, userID)
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return 0, err
	}

	return userID, nil
}

func HandleFileUpload(r *http.Request, userIDStr string) (string, error) {
	// Handle file upload
	file, fileHeader, err := r.FormFile("profilePic")
	if err != nil {
		if err == http.ErrMissingFile {
			// No file was uploaded, return an empty string
			return "", nil
		}
		return "", fmt.Errorf("error uploading profile picture: %v", err)
	}
	defer file.Close()

	// Generate a unique filename for the uploaded file
	profilePicFileName := userIDStr + "_" + fileHeader.Filename
	profilePicPath := filepath.Join(uploadDirectory, profilePicFileName)

	// Create a new file on the server to store the uploaded profile picture
	outFile, err := os.Create(profilePicPath)
	if err != nil {
		return "", fmt.Errorf("error creating profile picture file: %v", err)
	}
	defer outFile.Close()

	// Copy the uploaded file data into the newly created file
	_, err = io.Copy(outFile, file)
	if err != nil {
		return "", fmt.Errorf("error saving profile picture: %v", err)
	}

	return profilePicPath, nil
}

func ExtractErrorMessage(err error) string {
	if err == nil {
		return ""
	}

	// Convert the error to a string
	errStr := err.Error()

	// Split the string using the colon as the delimiter
	parts := strings.SplitN(errStr, ":", 2)

	// Check if there are at least two parts
	if len(parts) < 2 {
		return errStr // Return the whole error if there's no colon
	}

	// Return the part after the colon, trimmed of leading and trailing spaces
	return strings.TrimSpace(parts[1])
}
