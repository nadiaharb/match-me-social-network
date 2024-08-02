package loadusers

import (
	"fmt"
	"match-me-web/db"
	"time"

	"github.com/brianvoe/gofakeit/v6"
)

var cityCoordinates = map[string][2]float64{
	"Tallinn":    {59.437, 24.7535},
	"Tartu":      {58.3776, 26.729},
	"Pärnu":      {58.3859, 24.4971},
	"Narva":      {59.3772, 28.1903},
	"Viljandi":   {58.3639, 25.59},
	"Paide":      {58.8856, 25.5575},
	"Rakvere":    {59.3464, 26.3555},
	"Võru":       {57.8442, 27.017},
	"Jõhvi":      {59.3592, 27.4211},
	"Haapsalu":   {58.9431, 23.5415},
	"Keila":      {59.3039, 24.4136},
	"Kuressaare": {58.2528, 22.4856},
	"Valga":      {57.7742, 26.0319},
	"Tapa":       {59.2622, 25.9586},
	"Põlva":      {58.0614, 27.0683},
	"Jõgeva":     {58.7467, 26.3939},
	"Türi":       {58.8081, 25.4317},
	"Elva":       {58.2222, 26.4211},
	"Rapla":      {58.9917, 24.7986},
	"Paldiski":   {59.3569, 24.0539},
}

func GenerateData() error {

	// Seed for random data generation
	seed := time.Now().UnixNano()
	gofakeit.Seed(seed)

	for i := 1; i <= 100; i++ {
		// Generate fake user data
		name := gofakeit.Name()
		email := gofakeit.Email()
		password := name // Using name as password for simplicity
		profilePicture := "/public/static/profile_pics/default_user.jpg"
		var userID int
		err := db.DB.QueryRow(`
            INSERT INTO users (name, profile_picture, about_me, email, password)
            VALUES ($1, $2, $3, $4, $5)
            RETURNING id
        `, name, profilePicture, gofakeit.Sentence(10), email, password).Scan(&userID)
		if err != nil {
			return fmt.Errorf("error inserting user: %w", err)
		}

		// Generate fake location data
		city := gofakeit.RandomString([]string{
			"Tallinn", "Tartu", "Pärnu", "Narva", "Viljandi", "Paide",
			"Rakvere", "Võru", "Jõhvi", "Haapsalu", "Keila", "Kuressaare",
			"Valga", "Tapa", "Põlva", "Jõgeva", "Türi", "Elva", "Rapla", "Paldiski",
		})
		coords := cityCoordinates[city]
		latitude, longitude := coords[0], coords[1]

		_, err = db.DB.Exec(`
            INSERT INTO location (user_id, location, radius, latitude, longitude)
            VALUES ($1, $2, $3, $4, $5)
        `, userID, city, 200, latitude, longitude)
		if err != nil {
			return fmt.Errorf("error inserting location: %w", err)
		}

		// Generate fake bio data
		_, err = db.DB.Exec(`
    INSERT INTO bio (
        user_id, pronouns, occupation, company, industry, education_level,
        alma_mater, languages_spoken, hometown, nationality, ethnicity, religious_affiliation,
        relationship_status, children, pets, hobbies, favorite_books, favorite_movies, 
        favorite_tv_shows, favorite_music_genres, favorite_sports, favorite_cuisines, 
        dietary_preferences, travel_experience, bucket_list_destinations, professional_skills, 
        certifications, awards_achievements, volunteer_experience, causes_passionate_about, 
        political_views, personality_type, communication_style_preference, learning_style, 
        life_goals, personal_motto, biggest_fear, greatest_strength, areas_for_personal_growth, 
        role_models, favorite_quote, most_embarrassing_moment, proudest_accomplishment, 
        ideal_weekend_activity, morning_or_night, social_media_handles
    ) VALUES (
        $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, 
        $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35, $36, $37, $38, 
        $39, $40, $41, $42, $43, $44, $45, $46
    )`, userID,

			gofakeit.RandomString([]string{"She,Her", "He,His", "Them,They"}), //pronouns
			gofakeit.RandomString(Occupations),                                //occupation
			gofakeit.Company(),                                                //company
			gofakeit.RandomString(Industries),                                 //industry
			gofakeit.RandomString(EducationLevels),                            //education
			gofakeit.RandomString(AlmaMaters),                                 //alma mater
			gofakeit.RandomString(Languages),                                  //languages spoken
			gofakeit.RandomString(Cities),                                     //hometown
			gofakeit.RandomString(Nationalities),                              //nationality
			gofakeit.RandomString(Ethnicities),                                //ethnicity
			gofakeit.RandomString(Religions),                                  //religious affiliation
			gofakeit.RandomString([]string{"Single", "Married", "Divorced", "In a Relationship", "Other"}),                                  //relationship status
			gofakeit.RandomString([]string{"Yes", "No"}),                                                                                    //children
			gofakeit.RandomString([]string{"dog", "cat", "hamster", "rabbit", "guinea pig", "parrot", "fish", "turtle", "snake", "ferret"}), //pets
			gofakeit.Hobby(),                                //hobby
			gofakeit.Book().Title,                           //favorite books
			gofakeit.Movie().Name,                           //favorite movies
			gofakeit.RandomString(TvShows),                  //favorite tv shows
			gofakeit.RandomString(MusicGenres),              //favorite music genres
			gofakeit.RandomString(Sports),                   //favorite sports
			gofakeit.RandomString(Cuisines),                 //favorite cuisines
			gofakeit.RandomString(Diets),                    //dietary preferences
			gofakeit.RandomString(TravelDestinations),       //travel experience
			gofakeit.RandomString(FutureTravelDestinations), //bucket list destinations
			gofakeit.RandomString(ProfessionalSkills),       //professional skills
			gofakeit.Sentence(3),                            //certifications
			gofakeit.Sentence(3),                            //awards achievements
			gofakeit.RandomString(VolunteerExperience),      //volunteer experience
			gofakeit.Sentence(3),                            //causes passionate about
			gofakeit.RandomString(PoliticalViews),           //political views
			gofakeit.RandomString([]string{"Introvert", "Extrovert", "Ambivert", "Analytical", "Driver", "Amiable", "Expressive", "Perfectionist", "Reformer", "Helper", "Achiever", "Individualist", "Investigator", "Loyalist", "Enthusiast", "Challenger", "Peacemaker", "Innovator", "Realist", "Dreamer", "Leader", "Supporter", "Creative", "Organizer", "Strategist"}), //personality type
			gofakeit.Sentence(3),                     //communication style preference
			gofakeit.Sentence(3),                     //learning style
			gofakeit.Sentence(3),                     //life goals
			gofakeit.Sentence(3),                     //personal motto
			gofakeit.RandomString(BiggestFears),      //biggest fear
			gofakeit.Sentence(3),                     //greatest strength
			gofakeit.Sentence(3),                     //areas for personal growth
			gofakeit.Sentence(3),                     //role models
			gofakeit.Quote(),                         //favorite quote
			gofakeit.Sentence(3),                     //most embarrassing moment
			gofakeit.Sentence(3),                     //proudest accomplishment
			gofakeit.RandomString(WeekendActivities), //ideal weekend activity
			gofakeit.RandomString([]string{"Day", "Night", "Morning", "Evening"}),                                                                        //morning or night preference
			gofakeit.RandomString([]string{"Facebook", "Instagram", "YouTube", "Reddit", "TikTok", "FaceTime", "Twitter", "Telegram", "VK", "LinkedIn"}), //social media handles
		)
		if err != nil {
			fmt.Println(err)
			return fmt.Errorf("error inserting bio: %w", err)
		}

		// Generate fake search_bio data
		_, err = db.DB.Exec(`
		INSERT INTO search_bio (
			user_id, pronouns, occupation, company, industry, education_level,
			alma_mater, languages_spoken, hometown, nationality, ethnicity, religious_affiliation,
			relationship_status, children, pets, hobbies, favorite_books, favorite_movies, 
			favorite_tv_shows, favorite_music_genres, favorite_sports, favorite_cuisines, 
			dietary_preferences, travel_experience, bucket_list_destinations, professional_skills, 
			certifications, awards_achievements, volunteer_experience, causes_passionate_about, 
			political_views, personality_type, communication_style_preference, learning_style, 
			life_goals, personal_motto, biggest_fear, greatest_strength, areas_for_personal_growth, 
			role_models, favorite_quote, most_embarrassing_moment, proudest_accomplishment, 
			ideal_weekend_activity, morning_or_night, social_media_handles
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, 
			$21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35, $36, $37, $38, 
			$39, $40, $41, $42, $43, $44, $45, $46
		)`, userID,

			gofakeit.RandomString([]string{"She,Her", "He,His", "Them,They"}), //pronouns
			gofakeit.RandomString(Occupations),                                //occupation
			gofakeit.Company(),                                                //company
			gofakeit.RandomString(Industries),                                 //industry
			gofakeit.RandomString(EducationLevels),                            //education
			gofakeit.RandomString(AlmaMaters),                                 //alma mater
			gofakeit.RandomString(Languages),                                  //languages spoken
			gofakeit.RandomString(Cities),                                     //hometown
			gofakeit.RandomString(Nationalities),                              //nationality
			gofakeit.RandomString(Ethnicities),                                //ethnicity
			gofakeit.RandomString(Religions),                                  //religious affiliation
			gofakeit.RandomString([]string{"Single", "Married", "Divorced", "In a Relationship", "Other"}),                                  //relationship status
			gofakeit.RandomString([]string{"Yes", "No"}),                                                                                    //children
			gofakeit.RandomString([]string{"dog", "cat", "hamster", "rabbit", "guinea pig", "parrot", "fish", "turtle", "snake", "ferret"}), //pets
			gofakeit.Hobby(),                                //hobby
			gofakeit.Book().Title,                           //favorite books
			gofakeit.Movie().Name,                           //favorite movies
			gofakeit.RandomString(TvShows),                  //favorite tv shows
			gofakeit.RandomString(MusicGenres),              //favorite music genres
			gofakeit.RandomString(Sports),                   //favorite sports
			gofakeit.RandomString(Cuisines),                 //favorite cuisines
			gofakeit.RandomString(Diets),                    //dietary preferences
			gofakeit.RandomString(TravelDestinations),       //travel experience
			gofakeit.RandomString(FutureTravelDestinations), //bucket list destinations
			gofakeit.RandomString(ProfessionalSkills),       //professional skills
			gofakeit.Sentence(3),                            //certifications
			gofakeit.Sentence(3),                            //awards achievements
			gofakeit.RandomString(VolunteerExperience),      //volunteer experience
			gofakeit.Sentence(3),                            //causes passionate about
			gofakeit.RandomString(PoliticalViews),           //political views
			gofakeit.RandomString([]string{"Introvert", "Extrovert", "Ambivert", "Analytical", "Driver", "Amiable", "Expressive", "Perfectionist", "Reformer", "Helper", "Achiever", "Individualist", "Investigator", "Loyalist", "Enthusiast", "Challenger", "Peacemaker", "Innovator", "Realist", "Dreamer", "Leader", "Supporter", "Creative", "Organizer", "Strategist"}), //personality type
			gofakeit.Sentence(3),                     //communication style preference
			gofakeit.Sentence(3),                     //learning style
			gofakeit.Sentence(3),                     //life goals
			gofakeit.Sentence(3),                     //personal motto
			gofakeit.RandomString(BiggestFears),      //biggest fear
			gofakeit.Sentence(3),                     //greatest strength
			gofakeit.Sentence(3),                     //areas for personal growth
			gofakeit.Sentence(3),                     //role models
			gofakeit.Quote(),                         //favorite quote
			gofakeit.Sentence(3),                     //most embarrassing moment
			gofakeit.Sentence(3),                     //proudest accomplishment
			gofakeit.RandomString(WeekendActivities), //ideal weekend activity
			gofakeit.RandomString([]string{"Day", "Night", "Morning", "Evening"}),                                                                        //morning or night preference
			gofakeit.RandomString([]string{"Facebook", "Instagram", "YouTube", "Reddit", "TikTok", "FaceTime", "Twitter", "Telegram", "VK", "LinkedIn"}), //social media handles
		)
		if err != nil {
			fmt.Println(err)
			return fmt.Errorf("error inserting bio: %w", err)
		}
	}

	return nil
}

// DeleteDb drops all tables in the database.
func DeleteDb() error {
	// List of tables to be dropped
	tables := []string{
		"bio",
		"location",
		"users",
		"chat_sessions",
		"chat_messages",
		"recommendations",
		"connections",
		"outgoing_requests",
		"incoming_requests",
		"black_list",
		"read_receipts",
		"important_fields",
		"search_bio",
	}

	// Begin a transaction
	tx, err := db.DB.Begin()
	if err != nil {
		return fmt.Errorf("error starting transaction: %w", err)
	}

	// Iterate over tables and drop them
	for _, table := range tables {
		query := fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", table)
		_, err := tx.Exec(query)
		if err != nil {
			tx.Rollback() // Rollback transaction in case of an error
			return fmt.Errorf("error dropping table %s: %w", table, err)
		}
	}

	// Commit the transaction
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}

	return nil
}
