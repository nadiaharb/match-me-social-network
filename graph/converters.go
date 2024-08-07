package graph

import (
	"log"
	"match-me-web/graph/model"
	"match-me-web/models"
	"strconv"
	"time"
)

func ConvertProfileModelToGraph(user *models.User) *model.Profile {
	// Create the profile instance
	if user.AboutMe == nil {
		return &model.Profile{
			AboutMe: "",
		}
	}
	profile := &model.Profile{

		AboutMe: *user.AboutMe,
	}

	return profile

}

func ConvertUserModelToGraph(user *models.User) *model.User {
	// Convert models.User to GraphQL User type
	graphUser := &model.User{
		ID:             strconv.Itoa(user.ID),
		Name:           user.Name,
		ProfilePicture: &user.ProfilePicture,
	}

	return graphUser
}

func ConvertBioModelToGraph(bio *models.Bio) *model.Bio {
	if bio == nil || *bio == (models.Bio{}) {
		return &model.Bio{}
	}
	return &model.Bio{
		ID:                           strconv.Itoa(bio.UserID),
		Pronouns:                     bio.Pronouns,
		Occupation:                   bio.Occupation,
		Company:                      bio.Company,
		Industry:                     bio.Industry,
		EducationLevel:               bio.EducationLevel,
		AlmaMater:                    bio.AlmaMater,
		LanguagesSpoken:              bio.LanguagesSpoken,
		Hometown:                     bio.Hometown,
		Nationality:                  bio.Nationality,
		Ethnicity:                    bio.Ethnicity,
		ReligiousAffiliation:         bio.ReligiousAffiliation,
		RelationshipStatus:           bio.RelationshipStatus,
		Children:                     bio.Children,
		Pets:                         bio.Pets,
		Hobbies:                      bio.Hobbies,
		FavoriteBooks:                bio.FavoriteBooks,
		FavoriteMovies:               bio.FavoriteMovies,
		FavoriteTVShows:              bio.FavoriteTVShows,
		FavoriteMusicGenres:          bio.FavoriteMusicGenres,
		FavoriteSports:               bio.FavoriteSports,
		FavoriteCuisines:             bio.FavoriteCuisines,
		DietaryPreferences:           bio.DietaryPreferences,
		TravelExperience:             bio.TravelExperience,
		BucketListDestinations:       bio.BucketListDestinations,
		ProfessionalSkills:           bio.ProfessionalSkills,
		Certifications:               bio.Certifications,
		AwardsAchievements:           bio.AwardsAchievements,
		VolunteerExperience:          bio.VolunteerExperience,
		CausesPassionateAbout:        bio.CausesPassionateAbout,
		PoliticalViews:               bio.PoliticalViews,
		PersonalityType:              bio.PersonalityType,
		CommunicationStylePreference: bio.CommunicationStylePreference,
		LearningStyle:                bio.LearningStyle,
		LifeGoals:                    bio.LifeGoals,
		PersonalMotto:                bio.PersonalMotto,
		BiggestFear:                  bio.BiggestFear,
		GreatestStrength:             bio.GreatestStrength,
		AreasForPersonalGrowth:       bio.AreasForPersonalGrowth,
		RoleModels:                   bio.RoleModels,
		FavoriteQuote:                bio.FavoriteQuote,
		MostEmbarrassingMoment:       bio.MostEmbarrassingMoment,
		ProudestAccomplishment:       bio.ProudestAccomplishment,
		IdealWeekendActivity:         bio.IdealWeekendActivity,
		MorningOrNight:               bio.MorningOrNight,
		SocialMediaHandles:           bio.SocialMediaHandles,
	}
}

func ConvertIFModelToGraph(important_fields *models.ImportantFields) *model.ImportantFields {

	graphIF := &model.ImportantFields{

		FieldNames: important_fields.FieldNames,
	}

	return graphIF
}

func ConvertLocationModelToGraph(location *models.Location) *model.Location {

	graphLocation := &model.Location{
		Location:  &location.Location,
		Latitude:  &location.Latitude,
		Longitude: &location.Longitude,
		Radius:    &location.Radius,
	}

	return graphLocation
}

func ConvertChatSessionCountModelToGraph(chatSession *models.ChatSessionWithUnreadCount) *model.ChatSessionWithUnreadCount {

	// Return the GraphQL ChatSession object with formatted date-time values and converted participants
	graphChatSessionWCount := &model.ChatSessionWithUnreadCount{
		ChatSession:         ConvertChatSessionModelToGraph(&chatSession.ChatSession),
		UnreadMessagesCount: &chatSession.UnreadMessagesCount,
	}
	return graphChatSessionWCount
}

func ConvertChatSessionModelToGraph(chatSession *models.ChatSession) *model.ChatSession {

	// Convert time.Time to string in ISO 8601 format
	createdAt := chatSession.CreatedAt.Format(time.RFC3339)
	updatedAt := chatSession.UpdatedAt.Format(time.RFC3339)

	participants := []*model.User{}
	for _, participant := range chatSession.Participants {
		// Convert each participant using getUserInfo
		graphUser, err := getUserInfo(participant.UserID)
		if err != nil {
			log.Printf("Error fetching user info for participant ID %d: %v", participant.UserID, err)

			continue
		}
		participants = append(participants, graphUser)
	}

	// Return the GraphQL ChatSession object with formatted date-time values and converted participants
	graphChatSession := &model.ChatSession{
		ID:            &chatSession.ID,
		CreatedAt:     &createdAt, // Use string value
		UpdatedAt:     &updatedAt, // Use string value
		LastMessageID: chatSession.LastMessageID,
		Participants:  participants, // Use the converted participants
	}
	return graphChatSession
}

func ConvertMessageModelToGraph(chatMessage *models.ChatMessage) *model.ChatMessage {

	// Convert time.Time to string in ISO 8601 format
	timestamp := chatMessage.Timestamp.Format(time.RFC3339)
	graphSender, err := getUserInfo(chatMessage.SenderID)
	if err != nil {
		log.Printf("Error fetching user info for participant ID %d: %v", chatMessage.SenderID, err)

	}
	graphReceiver, err := getUserInfo(chatMessage.ReceiverID)
	if err != nil {
		log.Printf("Error fetching user info for participant ID %d: %v", chatMessage.ReceiverID, err)

	}

	// Return the GraphQL ChatMessage object with formatted date-time values and converted participants
	graphChatMessage := &model.ChatMessage{
		ID:        chatMessage.ID,
		Sender:    graphSender,
		Receiver:  graphReceiver,
		Message:   chatMessage.Message,
		Timestamp: timestamp,
		Read:      chatMessage.Read,
		ReadBy:    chatMessage.ReadBy,
	}
	return graphChatMessage
}
