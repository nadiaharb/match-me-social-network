package models

import "github.com/golang-jwt/jwt/v4"

// Chat implementation should be Real-Time

type User struct {
	ID             int
	Name           string
	ProfilePicture string
	AboutMe        *string
	Bio            *string
	Email          string
	Password       string
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Claims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}

type Recommendation struct {
	UserID           int `json:"user_id"`
	RecommendationID int `json:"recommendation_id"`
	Points           int `json:"points"`
}

type Connection struct {
	UserID       int `json:"user_id"`
	ConnectionID int `json:"connection_id"`
}

type Outgoing_Requests struct {
	UserID        int     `json:"user_id"`
	ReceiversIDs  []int   `json:"receivers_ids"`
	User          *User   `json:"user"`
	ReceivedUsers []*User `json:"received_users"`
}

type Incoming_Requests struct {
	UserID      int     `json:"user_id"`
	SendersIDs  []int   `json:"senders_ids"`
	User        *User   `json:"user"`
	SenderUsers []*User `json:"sender_users"`
}

type Black_List struct {
	UserID           int     `json:"user_id"`
	BlackListedIDs   []int   `json:"blacklisted_ids"`
	User             *User   `json:"user"`
	BlackListedUsers []*User `json:"blacklisted_users"`
}

type Bio struct {
	UserID                       int
	Pronouns                     *string
	Occupation                   *string
	Company                      *string
	Industry                     *string
	EducationLevel               *string
	AlmaMater                    *string
	LanguagesSpoken              *string
	Hometown                     *string
	Nationality                  *string
	Ethnicity                    *string
	ReligiousAffiliation         *string
	RelationshipStatus           *string
	Children                     *string
	Pets                         *string
	Hobbies                      *string
	FavoriteBooks                *string
	FavoriteMovies               *string
	FavoriteTVShows              *string
	FavoriteMusicGenres          *string
	FavoriteSports               *string
	FavoriteCuisines             *string
	DietaryPreferences           *string
	TravelExperience             *string
	BucketListDestinations       *string
	ProfessionalSkills           *string
	Certifications               *string
	AwardsAchievements           *string
	VolunteerExperience          *string
	CausesPassionateAbout        *string
	PoliticalViews               *string
	PersonalityType              *string
	CommunicationStylePreference *string
	LearningStyle                *string
	LifeGoals                    *string
	PersonalMotto                *string
	BiggestFear                  *string
	GreatestStrength             *string
	AreasForPersonalGrowth       *string
	RoleModels                   *string
	FavoriteQuote                *string
	MostEmbarrassingMoment       *string
	ProudestAccomplishment       *string
	IdealWeekendActivity         *string
	MorningOrNight               *string
	SocialMediaHandles           *string
}

type Location struct {
	UserID    int     `json:"user_id"`
	Location  string  `json:"location"`
	Radius    int     `json:"radius"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type ImportantFields struct {
	UserID     int      `json:"user_id"`
	FieldNames []string `json:"field_names"`
}

// createNonEmptyBioMap creates a map containing only non-empty fields from the Bio struct.
func CreateNonEmptyBioMap(bio Bio) map[string]interface{} {
	bioMap := make(map[string]interface{})
	bioMap["user_id"] = bio.UserID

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
