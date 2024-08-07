package graph

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"match-me-web/controllers"
	"match-me-web/graph/model"
	"match-me-web/models"
	"net/http"
	"regexp"
)

func getUserInfo(idInt int) (*model.User, error) {

	// Fetch the user by ID
	user, err := controllers.FetchUser(idInt)
	if err != nil {
		log.Printf("Error fetching user with ID %d: %v", idInt, err)
		return nil, err
	}
	// Fetch the Bio by ID
	bio, err := controllers.FetchUserBio(idInt)
	if err != nil {
		log.Printf("Error fetching bio with ID %d: %v", idInt, err)
		return nil, err
	}

	graphUser := ConvertUserModelToGraph(&user)
	graphBio := ConvertBioModelToGraph(&bio)
	graphUser.Bio = graphBio
	graphUser.Profile = ConvertProfileModelToGraph(&user)

	return graphUser, nil
}

// Utility functions and types
// DummyResponseWriter is a custom implementation of http.ResponseWriter for testing purposes.
type DummyResponseWriter struct {
	Body    *bytes.Buffer
	headers http.Header
	Status  int
}

func (w *DummyResponseWriter) Header() http.Header {
	if w.headers == nil {
		w.headers = make(http.Header)
	}
	return w.headers
}

func (w *DummyResponseWriter) Write(body []byte) (int, error) {
	if w.Body == nil {
		w.Body = &bytes.Buffer{}
	}
	return w.Body.Write(body)
}

func (w *DummyResponseWriter) WriteHeader(statusCode int) {
	w.Status = statusCode
}

func createRequestBody(data map[string]string) io.ReadCloser {
	jsonData, _ := json.Marshal(data)
	return io.NopCloser(bytes.NewReader(jsonData))
}

func NewDummyResponseWriter() *DummyResponseWriter {
	return &DummyResponseWriter{
		headers: http.Header{},
		Body:    new(bytes.Buffer),
	}
}

func updateBioFields(existingBio *models.Bio, bioInput model.BioInput) {
	if bioInput.Pronouns != nil && *bioInput.Pronouns != "" {
		existingBio.Pronouns = bioInput.Pronouns
	}
	if bioInput.Occupation != nil && *bioInput.Occupation != "" {
		existingBio.Occupation = bioInput.Occupation
	}
	if bioInput.Company != nil && *bioInput.Company != "" {
		existingBio.Company = bioInput.Company
	}
	if bioInput.Industry != nil && *bioInput.Industry != "" {
		existingBio.Industry = bioInput.Industry
	}
	if bioInput.EducationLevel != nil && *bioInput.EducationLevel != "" {
		existingBio.EducationLevel = bioInput.EducationLevel
	}
	if bioInput.AlmaMater != nil && *bioInput.AlmaMater != "" {
		existingBio.AlmaMater = bioInput.AlmaMater
	}
	if bioInput.LanguagesSpoken != nil && *bioInput.LanguagesSpoken != "" {
		existingBio.LanguagesSpoken = bioInput.LanguagesSpoken
	}
	if bioInput.Hometown != nil && *bioInput.Hometown != "" {
		existingBio.Hometown = bioInput.Hometown
	}
	if bioInput.Nationality != nil && *bioInput.Nationality != "" {
		existingBio.Nationality = bioInput.Nationality
	}
	if bioInput.Ethnicity != nil && *bioInput.Ethnicity != "" {
		existingBio.Ethnicity = bioInput.Ethnicity
	}
	if bioInput.ReligiousAffiliation != nil && *bioInput.ReligiousAffiliation != "" {
		existingBio.ReligiousAffiliation = bioInput.ReligiousAffiliation
	}
	if bioInput.RelationshipStatus != nil && *bioInput.RelationshipStatus != "" {
		existingBio.RelationshipStatus = bioInput.RelationshipStatus
	}
	if bioInput.Children != nil && *bioInput.Children != "" {
		existingBio.Children = bioInput.Children
	}
	if bioInput.Pets != nil && *bioInput.Pets != "" {
		existingBio.Pets = bioInput.Pets
	}
	if bioInput.Hobbies != nil && *bioInput.Hobbies != "" {
		existingBio.Hobbies = bioInput.Hobbies
	}
	if bioInput.FavoriteBooks != nil && *bioInput.FavoriteBooks != "" {
		existingBio.FavoriteBooks = bioInput.FavoriteBooks
	}
	if bioInput.FavoriteMovies != nil && *bioInput.FavoriteMovies != "" {
		existingBio.FavoriteMovies = bioInput.FavoriteMovies
	}
	if bioInput.FavoriteTVShows != nil && *bioInput.FavoriteTVShows != "" {
		existingBio.FavoriteTVShows = bioInput.FavoriteTVShows
	}
	if bioInput.FavoriteMusicGenres != nil && *bioInput.FavoriteMusicGenres != "" {
		existingBio.FavoriteMusicGenres = bioInput.FavoriteMusicGenres
	}
	if bioInput.FavoriteSports != nil && *bioInput.FavoriteSports != "" {
		existingBio.FavoriteSports = bioInput.FavoriteSports
	}
	if bioInput.FavoriteCuisines != nil && *bioInput.FavoriteCuisines != "" {
		existingBio.FavoriteCuisines = bioInput.FavoriteCuisines
	}
	if bioInput.DietaryPreferences != nil && *bioInput.DietaryPreferences != "" {
		existingBio.DietaryPreferences = bioInput.DietaryPreferences
	}
	if bioInput.TravelExperience != nil && *bioInput.TravelExperience != "" {
		existingBio.TravelExperience = bioInput.TravelExperience
	}
	if bioInput.BucketListDestinations != nil && *bioInput.BucketListDestinations != "" {
		existingBio.BucketListDestinations = bioInput.BucketListDestinations
	}
	if bioInput.ProfessionalSkills != nil && *bioInput.ProfessionalSkills != "" {
		existingBio.ProfessionalSkills = bioInput.ProfessionalSkills
	}
	if bioInput.Certifications != nil && *bioInput.Certifications != "" {
		existingBio.Certifications = bioInput.Certifications
	}
	if bioInput.AwardsAchievements != nil && *bioInput.AwardsAchievements != "" {
		existingBio.AwardsAchievements = bioInput.AwardsAchievements
	}
	if bioInput.VolunteerExperience != nil && *bioInput.VolunteerExperience != "" {
		existingBio.VolunteerExperience = bioInput.VolunteerExperience
	}
	if bioInput.CausesPassionateAbout != nil && *bioInput.CausesPassionateAbout != "" {
		existingBio.CausesPassionateAbout = bioInput.CausesPassionateAbout
	}
	if bioInput.PoliticalViews != nil && *bioInput.PoliticalViews != "" {
		existingBio.PoliticalViews = bioInput.PoliticalViews
	}
	if bioInput.PersonalityType != nil && *bioInput.PersonalityType != "" {
		existingBio.PersonalityType = bioInput.PersonalityType
	}
	if bioInput.CommunicationStylePreference != nil && *bioInput.CommunicationStylePreference != "" {
		existingBio.CommunicationStylePreference = bioInput.CommunicationStylePreference
	}
	if bioInput.LearningStyle != nil && *bioInput.LearningStyle != "" {
		existingBio.LearningStyle = bioInput.LearningStyle
	}
	if bioInput.LifeGoals != nil && *bioInput.LifeGoals != "" {
		existingBio.LifeGoals = bioInput.LifeGoals
	}
	if bioInput.PersonalMotto != nil && *bioInput.PersonalMotto != "" {
		existingBio.PersonalMotto = bioInput.PersonalMotto
	}
	if bioInput.BiggestFear != nil && *bioInput.BiggestFear != "" {
		existingBio.BiggestFear = bioInput.BiggestFear
	}
	if bioInput.GreatestStrength != nil && *bioInput.GreatestStrength != "" {
		existingBio.GreatestStrength = bioInput.GreatestStrength
	}
	if bioInput.AreasForPersonalGrowth != nil && *bioInput.AreasForPersonalGrowth != "" {
		existingBio.AreasForPersonalGrowth = bioInput.AreasForPersonalGrowth
	}
	if bioInput.RoleModels != nil && *bioInput.RoleModels != "" {
		existingBio.RoleModels = bioInput.RoleModels
	}
	if bioInput.FavoriteQuote != nil && *bioInput.FavoriteQuote != "" {
		existingBio.FavoriteQuote = bioInput.FavoriteQuote
	}
	if bioInput.MostEmbarrassingMoment != nil && *bioInput.MostEmbarrassingMoment != "" {
		existingBio.MostEmbarrassingMoment = bioInput.MostEmbarrassingMoment
	}
	if bioInput.ProudestAccomplishment != nil && *bioInput.ProudestAccomplishment != "" {
		existingBio.ProudestAccomplishment = bioInput.ProudestAccomplishment
	}
	if bioInput.IdealWeekendActivity != nil && *bioInput.IdealWeekendActivity != "" {
		existingBio.IdealWeekendActivity = bioInput.IdealWeekendActivity
	}
	if bioInput.MorningOrNight != nil && *bioInput.MorningOrNight != "" {
		existingBio.MorningOrNight = bioInput.MorningOrNight
	}
	if bioInput.SocialMediaHandles != nil && *bioInput.SocialMediaHandles != "" {
		existingBio.SocialMediaHandles = bioInput.SocialMediaHandles
	}
}

func HandlerToHandlerFunc(h http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
	}
}

func BypassJWTForSpecificMutations(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log request details
		//fmt.Println("Request Path:", r.URL.Path)
		//fmt.Println("Request Method:", r.Method)

		if r.URL.Path == "/query" && r.Method == http.MethodPost {
			// Create a copy of the request body to read it
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "Failed to read request body", http.StatusInternalServerError)
				return
			}

			// Reset the request body to allow further processing
			r.Body = io.NopCloser(bytes.NewBuffer(body))

			// Parse the body
			var bodyData map[string]interface{}
			if err := json.Unmarshal(body, &bodyData); err != nil {
				http.Error(w, "Failed to parse request body", http.StatusBadRequest)
				return
			}

			// Extract the query
			if query, ok := bodyData["query"].(string); ok {
				//	fmt.Println("GraphQL Query:", query)

				// Regular expressions to match login and register mutations
				loginPattern := `(?i)mutation\s*\{\s*login\s*\(`
				registerPattern := `(?i)mutation\s*\{\s*register\s*\(`

				loginMatch, _ := regexp.MatchString(loginPattern, query)
				registerMatch, _ := regexp.MatchString(registerPattern, query)
				if loginMatch || registerMatch {
					// Skip JWT validation for login and register mutations

					next.ServeHTTP(w, r)
					return
				}
			}
		}

		// Apply JWT Middleware for all other requests
		controllers.JwtMiddlewareGraphql(HandlerToHandlerFunc(next)).ServeHTTP(w, r)
	})
}
