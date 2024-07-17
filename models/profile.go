package models

import "github.com/golang-jwt/jwt/v4"

// Chat implementation should be Real-Time

// Given the spec details, AboutMe needs to be a specific struct contained within User
// Bio also needs to be a specific struct contained within user
type User struct {
	ID             int
	Name           string
	ProfilePicture string
	AboutMe        *string
	Bio            *string
	Email          string // Use pointers to handle null values
	Password       string
	//Recommendations []*User
	//Connections     []*User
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
	//User             *User `json:"user"`
	//RecommendedUser  *User `json:"recommended_user"`
}

type Connection struct {
	UserID       int `json:"user_id"`
	ConnectionID int `json:"connection_id"`
	//User          *User `json:"user"`
	//ConnectedUser *User `json:"connected_user"`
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
	Age                          *int
	Gender                       *string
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
	Children                     *bool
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
