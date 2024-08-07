package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"match-me-web/controllers"
	"match-me-web/graph/model"
	"match-me-web/internal"
	"match-me-web/locations"
	"match-me-web/models"
	"match-me-web/services"
	"match-me-web/utility"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"sync"

	"github.com/99designs/gqlgen/graphql"
	"golang.org/x/crypto/bcrypt"
)

type Resolver struct {
	mu                sync.Mutex
	userUpdateChannel chan *model.User
	bioUpdateChannel  chan *model.Bio
}

// NewResolver initializes a new Resolver
func NewResolver() *Resolver {
	return &Resolver{
		userUpdateChannel: make(chan *model.User),
		bioUpdateChannel:  make(chan *model.Bio),
	}
}

// subscription
func (r *Resolver) UserProfileUpdated(ctx context.Context, userID string) (<-chan *model.User, error) {
	// Create a new channel for this subscription
	ch := make(chan *model.User)

	// Start a goroutine to handle updates and context cancellation
	go func() {
		defer close(ch) // Ensure channel is closed when done

		for {
			select {
			case user, ok := <-r.userUpdateChannel:
				if !ok {
					return // Channel closed
				}
				if user.ID == userID {
					ch <- user
				}
			case <-ctx.Done():
				return // Context done, stop processing
			}
		}
	}()

	return ch, nil
}

// subscription
func (r *Resolver) UserBioUpdated(ctx context.Context, userID string) (<-chan *model.Bio, error) {
	ch := make(chan *model.Bio)

	go func() {
		defer close(ch)
		for {
			select {
			case bio, ok := <-r.bioUpdateChannel:
				if !ok {
					return
				}
				if bio.ID == userID {
					ch <- bio
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	return ch, nil
}

// mutation real time
func (r *Resolver) UpdateUserBio(ctx context.Context, bioInput model.BioInput) (*model.Bio, error) {
	// Extract the user ID from context
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)
	if !ok {
		return nil, fmt.Errorf("invalid context")
	}
	userID := claims.UserID
	existingBio, err := controllers.FetchUserBio(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch existing bio: %v", err)
	}

	updateBioFields(&existingBio, bioInput)

	err = existingBio.UpdateBio(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to update bio: %v", err)
	}

	// Fetch updated user and bio
	graphUser, err := getUserInfo(userID)
	if err != nil {
		log.Printf("Error fetching user ID: %v", err)
		return nil, fmt.Errorf("error fetching user ID: %v", err)
	}
	graphBio := graphUser.Bio
	graphBio.User = graphUser

	// Publish the update to the subscription channel
	r.bioUpdateChannel <- graphBio

	return graphBio, nil
}

// UpdateUserProfile updates a user profile and notifies subscribers
func (r *Resolver) UpdateUserProfile(ctx context.Context, name string, aboutMe *string, profilePicture *graphql.Upload) (*model.User, error) {
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)
	if !ok {
		return nil, fmt.Errorf("invalid context")
	}

	userID := claims.UserID

	// Prepare multipart form data
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("name", name)
	if aboutMe != nil {
		_ = writer.WriteField("aboutMe", *aboutMe)
	}

	if profilePicture != nil {
		fileWriter, err := writer.CreateFormFile("profilePicture", profilePicture.Filename)
		if err != nil {
			return nil, fmt.Errorf("error creating form file: %v", err)
		}

		_, err = io.Copy(fileWriter, profilePicture.File)
		if err != nil {
			return nil, fmt.Errorf("error copying file: %v", err)
		}
	}

	writer.Close()

	// Create the HTTP request
	req, err := http.NewRequest("POST", "/api/users/"+strconv.Itoa(userID)+"/profile", body)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create a dummy response writer
	w := NewDummyResponseWriter()

	// Call the controller
	controllers.UpdateUserProfile(w, req, strconv.Itoa(userID))

	if w.Status != http.StatusOK {
		return nil, fmt.Errorf("error updating user: %s", w.Body.String())
	}

	// Handle JSON response with a temporary struct
	var tempUserResponse UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &tempUserResponse); err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %v", err)
	}

	// Convert to the final User struct
	updatedUser := &model.User{
		ID:             strconv.Itoa(tempUserResponse.ID),
		Name:           tempUserResponse.Name,
		ProfilePicture: &tempUserResponse.ProfilePicture,
	}

	// Notify subscribers about the profile update

	r.userUpdateChannel <- updatedUser

	return updatedUser, nil
}

// User Resolver
func (r *Resolver) User(ctx context.Context, id string) (*model.User, error) {
	// Convert ID from string to int
	idInt, err := strconv.Atoi(id)
	if err != nil {
		log.Printf("Error converting ID to integer: %v", err)
		return nil, fmt.Errorf("invalid user ID: %v", err)
	}

	// Fetch the user by ID

	graphUser, err := getUserInfo(idInt)
	if err != nil {
		log.Printf("Error fetching user ID : %v", err)
		return nil, fmt.Errorf("Error fetching user ID: %v", err)
	}

	return graphUser, nil
}

// Bio Resolver
func (r *Resolver) Bio(ctx context.Context, id string) (*model.Bio, error) {
	// Convert ID from string to int
	idInt, err := strconv.Atoi(id)
	if err != nil {
		log.Printf("Error converting ID to integer: %v", err)
		return nil, fmt.Errorf("invalid bio ID: %v", err)
	}

	graphUser, err := getUserInfo(idInt)
	if err != nil {
		log.Printf("Error fetching user ID : %v", err)
		return nil, fmt.Errorf("Error fetching user ID: %v", err)
	}
	graphBio := graphUser.Bio
	graphBio.User = graphUser

	return graphBio, nil
}

// // Preferences Resolver
func (r *Resolver) Preferences(ctx context.Context, id string) (*model.Bio, error) {
	// Convert ID from string to int
	idInt, err := strconv.Atoi(id)
	if err != nil {
		log.Printf("Error converting ID to integer: %v", err)
		return nil, fmt.Errorf("invalid bio ID: %v", err)
	}

	graphUser, err := getUserInfo(idInt)
	if err != nil {
		log.Printf("Error fetching user ID : %v", err)
		return nil, fmt.Errorf("error fetching user ID: %v", err)
	}

	bio, err := controllers.FetchUserSearchBio(idInt)
	if err != nil {
		log.Printf("Error fetching bio for user %d: %v", idInt, err)
		return nil, fmt.Errorf("failed to fetch user search bio: %v", err)
	}
	graphBio := ConvertBioModelToGraph(&bio)
	graphBio.User = graphUser

	return graphBio, nil
}

// Profile Resolver
func (r *Resolver) Profile(ctx context.Context, id string) (*model.Profile, error) {
	// Convert ID from string to int
	idInt, err := strconv.Atoi(id)
	if err != nil {
		log.Printf("Error converting ID to integer: %v", err)
		return nil, fmt.Errorf("invalid profile ID: %v", err)
	}

	// Fetch the user by ID
	user, err := controllers.FetchUser(idInt)
	if err != nil {
		log.Printf("Error fetching user with ID %d: %v", idInt, err)
		return nil, err
	}
	profile := ConvertProfileModelToGraph(&user)
	profile.User = ConvertUserModelToGraph(&user)
	return profile, nil
}

func (r *Resolver) Me(ctx context.Context) (*model.User, error) {

	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	graphUser, err := getUserInfo(userID)
	if err != nil {
		log.Printf("Error fetching user ID : %v", err)
		return nil, fmt.Errorf("error fetching user ID: %v", err)
	}

	return graphUser, nil
}

func (r *Resolver) MyBio(ctx context.Context) (*model.Bio, error) {

	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	graphUser, err := getUserInfo(userID)
	if err != nil {
		log.Printf("Error fetching user ID : %v", err)
		return nil, fmt.Errorf("error fetching user ID: %v", err)
	}
	graphBio := graphUser.Bio
	graphBio.User = graphUser
	return graphBio, nil
}

func (r *Resolver) MyProfile(ctx context.Context) (*model.Profile, error) {

	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	// Fetch the user by ID
	user, err := controllers.FetchUser(userID)
	if err != nil {
		log.Printf("Error fetching user with ID %d: %v", userID, err)
		return nil, err
	}
	profile := ConvertProfileModelToGraph(&user)
	profile.User = ConvertUserModelToGraph(&user)
	return profile, nil
}

func (r *Resolver) Recommendations(ctx context.Context) ([]*model.User, error) {

	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	// Fetch the user by ID
	recommendations, err := controllers.FetchRecommendations(userID)
	if err != nil {
		log.Printf("Error fetching recommendations with ID %d: %v", userID, err)
		return nil, err
	}
	if len(recommendations) == 0 {
		recommendations = []models.Recommendation{}
	}
	recommended_users := []*model.User{}
	for _, rec := range recommendations {
		graphUser, err := getUserInfo(rec.RecommendationID)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		recommended_users = append(recommended_users, graphUser)
	}

	return recommended_users, nil
}

func (r *Resolver) Connections(ctx context.Context) ([]*model.User, error) {

	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	connections, err := controllers.FetchConnections(userID)

	if err != nil {
		log.Printf("Error fetching connections with ID %d: %v", userID, err)
		return nil, err
	}

	if len(connections) == 0 {
		connections = []models.Connection{}
	}

	connectedUsers := []*model.User{}
	for _, connection := range connections {
		graphUser, err := getUserInfo(connection.ConnectionID)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		connectedUsers = append(connectedUsers, graphUser)
	}

	return connectedUsers, nil
}

func (r *Resolver) IncomingReqs(ctx context.Context) ([]*model.User, error) {

	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	incoming, err := controllers.FetchIncomingRequests(userID)

	if err != nil {
		log.Printf("Error fetching incoming requests for user ID %d: %v", userID, err)
		return nil, err
	}

	if len(incoming.SendersIDs) == 0 {
		return []*model.User{}, nil
	}

	incomingUsers := []*model.User{}
	for _, incoming_id := range incoming.SendersIDs {
		graphUser, err := getUserInfo(incoming_id)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		incomingUsers = append(incomingUsers, graphUser)
	}

	return incomingUsers, nil
}

func (r *Resolver) OutgoingReqs(ctx context.Context) ([]*model.User, error) {

	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	outgoing, err := controllers.FetchOutgoingRequests(userID)

	if err != nil {
		log.Printf("Error fetching outgoing requests for user ID %d: %v", userID, err)
		return nil, err
	}

	if len(outgoing.ReceiversIDs) == 0 {
		return []*model.User{}, nil
	}

	outgoingUsers := []*model.User{}
	for _, outgoing_id := range outgoing.ReceiversIDs {
		graphUser, err := getUserInfo(outgoing_id)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		outgoingUsers = append(outgoingUsers, graphUser)
	}

	return outgoingUsers, nil
}

func (r *Resolver) BlackList(ctx context.Context) ([]*model.User, error) {

	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	blacklist, err := controllers.FetchBlackList(userID)

	if err != nil {
		log.Printf("Error fetching outgoing requests for user ID %d: %v", userID, err)
		return nil, err
	}

	if len(blacklist.BlackListedIDs) == 0 {
		return []*model.User{}, nil
	}

	blacklistedUsers := []*model.User{}
	for _, blacklisted_id := range blacklist.BlackListedIDs {
		graphUser, err := getUserInfo(blacklisted_id)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		blacklistedUsers = append(blacklistedUsers, graphUser)
	}

	return blacklistedUsers, nil
}

func (r *Resolver) ImportantFields(ctx context.Context, userIdStr string) (*model.ImportantFields, error) {

	userID, err := strconv.Atoi(userIdStr)
	if err != nil {
		log.Printf("Error converting ID to integer: %v", err)
		return nil, fmt.Errorf("invalid user ID: %v", err)
	}

	graphUser, err := getUserInfo(userID)
	if err != nil {
		log.Printf("Error fetching user ID : %v", err)
		return nil, fmt.Errorf("error fetching user ID: %v", err)
	}

	importantFields, err := controllers.FetchImportantFields(userID)
	if err != nil {
		log.Printf("Error fetching important fields for user ID %d: %v", userID, err)
		return nil, err
	}

	if len(importantFields.FieldNames) == 0 {
		//add logic
	}

	graphIF := ConvertIFModelToGraph(importantFields)
	graphIF.User = graphUser

	return graphIF, nil
}

func (r *Resolver) Location(ctx context.Context, userIDStr string) (*model.Location, error) {

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		log.Printf("Error converting ID to integer: %v", err)
		return nil, fmt.Errorf("invalid user ID: %v", err)
	}
	graphUser, err := getUserInfo(userID)
	if err != nil {
		log.Printf("Error fetching user ID : %v", err)
		return nil, fmt.Errorf("error fetching user ID: %v", err)
	}

	location, err := controllers.FetchUserLocation(userID)
	if err != nil {
		log.Printf("Error fetching location for user ID %d: %v", userID, err)
		return nil, err
	}

	graphLocation := ConvertLocationModelToGraph(location)
	graphLocation.User = graphUser

	return graphLocation, nil
}

func (r *Resolver) MyLocation(ctx context.Context) (*model.Location, error) {

	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	graphUser, err := getUserInfo(userID)
	if err != nil {
		log.Printf("Error fetching user ID : %v", err)
		return nil, fmt.Errorf("error fetching user ID: %v", err)
	}

	location, err := controllers.FetchUserLocation(userID)
	if err != nil {
		log.Printf("Error fetching location for user ID %d: %v", userID, err)
		return nil, err
	}

	graphLocation := ConvertLocationModelToGraph(location)
	graphLocation.User = graphUser

	return graphLocation, nil
}

func (r *Resolver) ChatSessions(ctx context.Context) ([]*model.ChatSession, error) {
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	sessions, err := models.GetChatSessionsByUser(userID)
	if err != nil {
		log.Printf("Error fetching chat sessions for user ID %d: %v", userID, err)
		return nil, err
	}
	if len(sessions) == 0 {
		return []*model.ChatSession{}, nil

	}

	graphSessions := []*model.ChatSession{}

	for _, session := range sessions {
		graphSession := ConvertChatSessionModelToGraph(&session)
		graphSessions = append(graphSessions, graphSession)
	}

	return graphSessions, nil
}

func (r *Resolver) ChatSessionsWCount(ctx context.Context) ([]*model.ChatSessionWithUnreadCount, error) {
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	chats, err := models.GetSortedChatSessionsByRecentActivity(userID)
	if err != nil {
		log.Printf("Error fetching sorted chat sessions for user ID %d: %v", userID, err)
		return nil, err
	}

	if len(chats) == 0 {
		return []*model.ChatSessionWithUnreadCount{}, nil

	}
	graphSessions := []*model.ChatSessionWithUnreadCount{}

	for _, session := range chats {
		graphSession := ConvertChatSessionCountModelToGraph(&session)
		graphSessions = append(graphSessions, graphSession)
	}

	return graphSessions, nil
}

//messages, totalCount, err := models.GetChatMessages(sessionID, page, pageSize)

func (r *Resolver) ChatMessages(ctx context.Context, sessionID, page, pageSize int) ([]*model.ChatMessage, error) {

	messages, _, err := models.GetChatMessages(sessionID, page, pageSize)
	if err != nil {
		log.Printf("Error fetching chat messages for session ID %d: %v", sessionID, err)
		return nil, err
	}

	if len(messages) == 0 {
		return []*model.ChatMessage{}, nil

	}
	graphMessages := []*model.ChatMessage{}

	for _, msg := range messages {
		graphMessage := ConvertMessageModelToGraph(&msg)
		graphMessages = append(graphMessages, graphMessage)
	}

	return graphMessages, nil
}

////AUTHENTication

func (r *Resolver) Login(ctx context.Context, args struct{ Email, Password string }) (*model.AuthPayload, error) {
	// Create a dummy response writer and request
	w := &DummyResponseWriter{}
	req := &http.Request{
		Body:       createRequestBody(map[string]string{"email": args.Email, "password": args.Password}),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Method:     "POST",
		URL:        &url.URL{},
		Host:       "localhost",
		RemoteAddr: "localhost",
	}

	// Call the actual login function that sets the cookie
	controllers.Login(w, req)

	// Process the response
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %v", err)
	}

	token, ok := resp["token"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	fmt.Println("TOKEN FROM RESOLVER", token)
	userID, ok := resp["userID"].(float64) // JSON unmarshals numbers as float64
	if !ok {
		return nil, fmt.Errorf("invalid user ID")
	}

	// Fetch the user from the database to get the latest details
	user, err := controllers.FetchUser(int(userID))
	if err != nil {
		return nil, fmt.Errorf("error fetching user by ID: %v", err)
	}

	return &model.AuthPayload{
		Token: &token,
		User: &model.User{
			ID:   strconv.Itoa(user.ID),
			Name: user.Name,
		},
	}, nil
}

func (r *Resolver) Register(ctx context.Context, args struct{ Email, Password, Name string }) (*model.AuthPayload, error) {

	newUser := &models.User{
		Email:    args.Email,
		Password: args.Password,
		Name:     args.Name,
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(args.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("error hashing password: %v", err)
	}
	newUser.Password = string(hashedPassword)

	// Add the user to the database
	err = newUser.AddUser()
	if err != nil {
		return nil, fmt.Errorf("error adding user to database: %v", err)
	}

	// Generate a JWT token for the newly created user
	token, err := services.GenerateJWT(newUser)
	if err != nil {
		return nil, fmt.Errorf("error generating JWT: %v", err)
	}

	// Fetch the user from the database to get the latest details
	user, err := controllers.FetchUser(newUser.ID)
	if err != nil {
		return nil, fmt.Errorf("error fetching user by ID: %v", err)
	}

	// Return the AuthPayload
	return &model.AuthPayload{
		Token: &token,
		User: &model.User{
			ID:   strconv.Itoa(user.ID), // Convert ID to string
			Name: user.Name,
		},
	}, nil
}

func (r *Resolver) Logout(ctx context.Context) (bool, error) {
	// Create a dummy ResponseWriter and Request
	w := &DummyResponseWriter{}
	req := &http.Request{
		Method:     "POST",
		URL:        &url.URL{},
		Host:       "localhost",
		RemoteAddr: "localhost",
	}

	// Call the Logout function
	controllers.Logout(w, req)

	// Check the response status
	if w.Status != http.StatusOK {
		return false, fmt.Errorf("logout failed with status: %d", w.Status)
	}

	return true, nil
}

type FileField struct {
	File     multipart.File
	FileName string
}

type UserResponse struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	ProfilePicture string `json:"profile_picture"`
}

/*
// UpdateUserProfile handles the update of a user profile in the GraphQL resolver context
func (r *Resolver) UpdateUserProfile(ctx context.Context, name string, aboutMe *string, profilePicture *graphql.Upload) (*model.User, error) {
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID
	// Prepare multipart form data
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("name", name)
	if aboutMe != nil {
		_ = writer.WriteField("aboutMe", *aboutMe)
	}

	if profilePicture != nil {
		fileWriter, err := writer.CreateFormFile("profilePicture", profilePicture.Filename)
		if err != nil {
			return nil, fmt.Errorf("error creating form file: %v", err)
		}

		_, err = io.Copy(fileWriter, profilePicture.File)
		if err != nil {
			return nil, fmt.Errorf("error copying file: %v", err)
		}
	}

	writer.Close()

	// Create the HTTP request
	req, err := http.NewRequest("POST", "/api/users/"+strconv.Itoa(userID)+"/profile", body)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create a dummy response writer
	w := NewDummyResponseWriter()

	// Call the controller
	controllers.UpdateUserProfile(w, req, strconv.Itoa(userID))

	if w.Status != http.StatusOK {
		return nil, fmt.Errorf("error updating user: %s", w.Body.String())
	}

	// Handle JSON response with a temporary struct
	var tempUserResponse UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &tempUserResponse); err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %v", err)
	}

	// Convert to the final User struct
	updatedUser := &model.User{
		ID:             strconv.Itoa(tempUserResponse.ID),
		Name:           tempUserResponse.Name,
		ProfilePicture: &tempUserResponse.ProfilePicture,
	}

	return updatedUser, nil
}
*/
// UpdateUserBio updates a user's bio in the GraphQL resolver context

func (r *Resolver) UpdateUserPreferences(ctx context.Context, bioInput model.BioInput) (*model.Bio, error) {
	// Extract the user ID from context
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)
	if !ok {
		return nil, fmt.Errorf("invalid context")
	}
	userID := claims.UserID
	existingBio, err := controllers.FetchUserSearchBio(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch existing bio: %v", err)
	}
	updateBioFields(&existingBio, bioInput)

	err = existingBio.UpdateSearchBio(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to update bio: %v", err)
	}
	graphUser, err := getUserInfo(userID)
	if err != nil {
		log.Printf("Error fetching user ID : %v", err)
		return nil, fmt.Errorf("error fetching user ID: %v", err)
	}

	searchBio, err := controllers.FetchUserSearchBio(userID)
	if err != nil {
		log.Printf("Error fetching user searchBio ID : %v", err)
		return nil, fmt.Errorf("error fetching user searchBio ID: %v", err)
	}
	graphBio := ConvertBioModelToGraph(&searchBio)
	graphBio.User = graphUser
	return graphBio, nil
}

// UpdateImportantFieldsResolver is the resolver for updating important fields.
func (r *Resolver) UpdateImportantFields(ctx context.Context, fields []string) (*model.ImportantFields, error) {
	// Extract the user ID from context
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)
	if !ok {
		return nil, fmt.Errorf("invalid context")
	}
	userID := claims.UserID

	// Fetch the user
	user, err := controllers.FetchUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}
	graphUser := ConvertUserModelToGraph(&user)
	// Create ImportantFields struct
	importantFields := &model.ImportantFields{
		User:       graphUser, // assuming FetchUser returns a model.User which fits the GraphQL User type
		FieldNames: fields,
	}

	// Update the important fields
	err = user.UpdateImportantFields(fields)
	if err != nil {
		return nil, fmt.Errorf("failed to update important fields: %v", err)
	}

	// Return the important fields
	return importantFields, nil
}

// accept or decline incoming req
func (r *Resolver) ResolveAcceptRequest(ctx context.Context, acceptedUserID int, action string) (*model.MutationsResponse, error) {
	// Extract the user ID from context
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)
	if !ok {
		return nil, fmt.Errorf("invalid context")
	}
	userID := claims.UserID

	// Fetch the users
	user, err := controllers.FetchUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}

	acceptedUser, err := controllers.FetchUser(acceptedUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch accepted user: %v", err)
	}

	// Handle the action
	if action == "accept" {
		err := user.AddConnection(userID, acceptedUserID)
		if err != nil {
			return nil, fmt.Errorf("failed to add connection: %v", err)
		}
		err = acceptedUser.AddConnection(acceptedUserID, userID)
		if err != nil {
			return nil, fmt.Errorf("failed to add connection for accepted user: %v", err)
		}
	}

	err = user.DeleteIncomingRequest(userID, acceptedUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to delete incoming request: %v", err)
	}

	// Handle recommendations
	recommendations, err := controllers.FetchRecommendations(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch recommendations: %v", err)
	}
	for _, rec := range recommendations {
		if rec.RecommendationID == acceptedUserID {
			err := user.DeleteRecommendation(userID, acceptedUserID)
			if err != nil {
				return nil, fmt.Errorf("failed to delete recommendation: %v", err)
			}
			err = acceptedUser.DeleteRecommendation(acceptedUserID, userID)
			if err != nil {
				return nil, fmt.Errorf("failed to delete recommendation for accepted user: %v", err)
			}
		}
	}

	connections, err := controllers.FetchConnections(userID)

	if err != nil {
		log.Printf("Error fetching connections with ID %d: %v", userID, err)
		return nil, err
	}

	if len(connections) == 0 {
		connections = []models.Connection{}
	}

	connectedUsers := []*model.User{}
	for _, connection := range connections {
		graphUser, err := getUserInfo(connection.ConnectionID)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		connectedUsers = append(connectedUsers, graphUser)
	}
	success := true
	message := fmt.Sprintf("Data accepted successfully for userID: %d", acceptedUserID)

	return &model.MutationsResponse{
		Success: success,
		Message: message,
		Users:   connectedUsers,
	}, nil
}

// delete outgoing
func (r *Resolver) HandleOutgoingRequest(ctx context.Context, userID int, userIdToDelete int) (*model.MutationsResponse, error) {
	deleteUser, err := controllers.FetchUser(userIdToDelete)
	if err != nil {
		fmt.Println("Error fetching user:", err)
		return &model.MutationsResponse{Success: false, Message: "Failed to fetch user"}, err
	}

	/*
		user, err := controllers.FetchUser(userID)
		if err != nil {
			fmt.Println("Error fetching user:", err)
			return &model.MutationResponse{Success: false, Message: "Failed to fetch user"}, err
		}
			err = user.DeleteOutgoingRequest(userID, userIdToDelete)
			if err != nil {
				return &model.MutationResponse{Success: false, Message: "Failed to delete outgoing request"}, err
			}
	*/
	err = deleteUser.DeleteIncomingRequest(userIdToDelete, userID)
	if err != nil {
		return &model.MutationsResponse{Success: false, Message: "Failed to delete incoming request"}, err
	}
	incoming, err := controllers.FetchIncomingRequests(userID)

	if err != nil {
		log.Printf("Error fetching incoming requests for user ID %d: %v", userID, err)
		return nil, err
	}
	incomingUsers := []*model.User{}

	for _, incoming_id := range incoming.SendersIDs {
		graphUser, err := getUserInfo(incoming_id)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		incomingUsers = append(incomingUsers, graphUser)
	}

	return &model.MutationsResponse{
		Success: true,
		Message: fmt.Sprintf("Data accepted successfully for userID: %d", userIdToDelete),
		Users:   incomingUsers,
	}, nil
}

// user send friend request
func (r *Resolver) HandleIncomingFriendRequest(ctx context.Context, senderID int, receiverID int) (*model.MutationsResponse, error) {
	receiver, err := controllers.FetchUser(receiverID)
	if err != nil {
		internal.Logger.Println("Error fetching receiver:", err)
		return &model.MutationsResponse{Success: false, Message: "Failed to fetch receiver"}, err
	}

	sender, err := controllers.FetchUser(senderID)
	if err != nil {
		internal.Logger.Println("Error fetching sender:", err)
		return &model.MutationsResponse{Success: false, Message: "Failed to fetch sender"}, err
	}

	// get sender incoming requests
	senderIncomingReqs, err := controllers.FetchIncomingRequests(sender.ID)
	if err != nil {
		internal.Logger.Println("Error fetching sender incoming requests:", err)
		return &model.MutationsResponse{Success: false, Message: "Failed to fetch sender incoming requests"}, err
	}

	if utility.ContainsId(senderIncomingReqs.SendersIDs, receiver.ID) {
		err = sender.DeleteIncomingRequest(sender.ID, receiver.ID)
		if err != nil {
			internal.Logger.Println("Error deleting incoming request:", err)
			return &model.MutationsResponse{Success: false, Message: "Failed to delete incoming request"}, err
		}
		/*
			err = receiver.DeleteOutgoingRequest(receiver.ID, sender.ID)
			if err != nil {
				internal.Logger.Println("Error deleting outgoing request:", err)
				return &model.MutationResponse{Success: false, Message: "Failed to delete outgoing request"}, err
			}
		*/
		err = sender.AddConnection(sender.ID, receiver.ID)
		if err != nil {
			internal.Logger.Println("Error adding connection:", err)
			return &model.MutationsResponse{Success: false, Message: "Failed to add connection"}, err
		}

		err = receiver.AddConnection(receiver.ID, sender.ID)
		if err != nil {
			internal.Logger.Println("Error adding connection:", err)
			return &model.MutationsResponse{Success: false, Message: "Failed to add connection"}, err
		}

		recommendations, err := controllers.FetchRecommendations(sender.ID)
		if err != nil {
			internal.Logger.Println("Error fetching recommendations:", err)
			return &model.MutationsResponse{Success: false, Message: "Failed to fetch recommendations"}, err
		}

		for _, rec := range recommendations {
			if rec.RecommendationID == receiver.ID {
				err = sender.DeleteRecommendation(sender.ID, receiver.ID)
				if err != nil {
					internal.Logger.Println("Error deleting recommendation:", err)
					return &model.MutationsResponse{Success: false, Message: "Failed to delete recommendation"}, err
				}

				err = receiver.DeleteRecommendation(receiver.ID, sender.ID)
				if err != nil {
					internal.Logger.Println("Error deleting recommendation:", err)
					return &model.MutationsResponse{Success: false, Message: "Failed to delete recommendation"}, err
				}
			}
		}

		return &model.MutationsResponse{
			Success: true,
			Message: fmt.Sprintf("Friend request accepted and connection added for receiverID: %d", receiver.ID),
		}, nil
	}

	err = sender.AddOutgoingRequest(sender.ID, receiver.ID)
	if err != nil {
		internal.Logger.Println("Error adding outgoing request:", err)
		return &model.MutationsResponse{Success: false, Message: "Failed to add outgoing request"}, err
	}
	outgoing, err := controllers.FetchOutgoingRequests(sender.ID)

	if err != nil {
		log.Printf("Error fetching outgoing requests for user ID %d: %v", sender.ID, err)
		return nil, err
	}
	outgoingUsers := []*model.User{}

	for _, out_id := range outgoing.ReceiversIDs {
		graphUser, err := getUserInfo(out_id)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		outgoingUsers = append(outgoingUsers, graphUser)
	}

	return &model.MutationsResponse{
		Success: true,
		Message: "Friend request sent successfully",
		Users:   outgoingUsers,
	}, nil
}

// delete connection
func (r *Resolver) HandleConnectionRequest(ctx context.Context, userID int, receiverID int) (*model.MutationsResponse, error) {
	sender, err := controllers.FetchUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}
	receiver, err := controllers.FetchUser(receiverID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}

	sender.DeleteConnection(sender.ID, receiver.ID)
	receiver.DeleteConnection(receiver.ID, sender.ID)
	sessionId, err := models.GetChatSessionByParticipants(sender.ID, receiver.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch session: %v", err)
	}
	models.DeleteSessionAndMessagesByID(sessionId.ID)
	connections, err := controllers.FetchConnections(userID)

	if err != nil {
		log.Printf("Error fetching connections with ID %d: %v", userID, err)
		return nil, err
	}

	if len(connections) == 0 {
		connections = []models.Connection{}
	}

	connectedUsers := []*model.User{}
	for _, connection := range connections {
		graphUser, err := getUserInfo(connection.ConnectionID)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		connectedUsers = append(connectedUsers, graphUser)
	}

	return &model.MutationsResponse{
		Success: true,
		Message: "Connection and associated session/messages deleted successfully",
		Users:   connectedUsers,
	}, nil
}

// delete from recomend and add to bl
func (r *Resolver) HandleRecommendationRequest(ctx context.Context, userID int, recommendedUserID int, action string) (*model.MutationsResponse, error) {
	sender, err := controllers.FetchUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}
	receiver, err := controllers.FetchUser(recommendedUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}

	if action == "delete" {
		sender.DeleteRecommendation(sender.ID, receiver.ID)
		receiver.DeleteRecommendation(receiver.ID, sender.ID)
		sender.AddToBlackListReq(sender.ID, receiver.ID)
		receiver.AddToBlackListReq(receiver.ID, sender.ID)
	} else if action == "add" {

		fmt.Println("Add to recommendations")
	} else {
		return nil, fmt.Errorf("invalid action: %s", action)
	}

	// Fetch updated recommendations
	recommendations, err := controllers.FetchRecommendations(userID)
	if err != nil {
		log.Printf("Error fetching recommendations for user ID %d: %v", userID, err)
		return nil, fmt.Errorf("error fetching recommendations: %v", err)
	}

	// Transform recommendations into GraphQL User objects
	var users []*model.User
	for _, rec := range recommendations {
		graphUser, err := getUserInfo(rec.RecommendationID)
		if err != nil {
			log.Printf("Error fetching user ID %d: %v", rec.RecommendationID, err)
			return nil, fmt.Errorf("error fetching user ID %d: %v", rec.RecommendationID, err)
		}
		users = append(users, graphUser)
	}

	return &model.MutationsResponse{
		Success: true,
		Message: fmt.Sprintf("Recommendation %sed successfully between userID: %d and recommendedUserID: %d", action, userID, recommendedUserID),
		Users:   users,
	}, nil
}

func (r *Resolver) HandleBlacklistRequest(ctx context.Context, userID int, blacklistedUserID int, action string) (*model.MutationsResponse, error) {
	user, err := controllers.FetchUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}

	blacklistedUser, err := controllers.FetchUser(blacklistedUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}

	if action == "add" {
		// Add both users to each other's blacklist
		err := user.AddToBlackListReq(userID, blacklistedUserID)
		if err != nil {
			return nil, fmt.Errorf("failed to add to blacklist: %v", err)
		}

		err = user.AddToBlackListReq(blacklistedUserID, userID)
		if err != nil {
			return nil, fmt.Errorf("failed to add to blacklist: %v", err)
		}

	} else if action == "delete" {
		// Remove both users from each other's blacklist
		err := user.DeleteFromBlackList(userID, blacklistedUserID)
		if err != nil {
			return nil, fmt.Errorf("failed to remove from blacklist: %v", err)
		}
		err = blacklistedUser.DeleteFromBlackList(blacklistedUserID, userID)
		if err != nil {
			return nil, fmt.Errorf("failed to remove from blacklist: %v", err)
		}
	} else {
		return nil, fmt.Errorf("invalid action: %s", action)
	}
	blacklist, err := controllers.FetchBlackList(userID)

	if err != nil {
		log.Printf("Error fetching outgoing requests for user ID %d: %v", userID, err)
		return nil, err
	}

	blacklistedUsers := []*model.User{}
	for _, blacklisted_id := range blacklist.BlackListedIDs {
		graphUser, err := getUserInfo(blacklisted_id)
		if err != nil {
			log.Printf("Error fetching user ID : %v", err)
			return nil, fmt.Errorf("error fetching user ID: %v", err)
		}

		blacklistedUsers = append(blacklistedUsers, graphUser)
	}

	return &model.MutationsResponse{
		Success: true,

		Message: fmt.Sprintf("Action %s executed successfully for userID: %d and blacklistedUserID: %d", action, userID, blacklistedUserID),
		Users:   blacklistedUsers,
	}, nil
}

func (r *Resolver) UpdateUserLocation(ctx context.Context, location string, radius int) (*model.MutationsResponse, error) {
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)

	if !ok {
		internal.Logger.Printf("Invalid context")

	}
	userID := claims.UserID

	// Fetch the user from the database
	user, err := controllers.FetchUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}

	// Get latitude and longitude from the location
	lat, lng, err := locations.GetLatLngByCity(location)
	if err != nil {
		return nil, fmt.Errorf("failed to get latitude and longitude: %v", err)
	}

	// Update the user's location
	err = user.UpdateLocation(location, radius, lat, lng)
	if err != nil {
		return nil, fmt.Errorf("failed to update location: %v", err)
	}
	users := []*model.User{}
	users = append(users, ConvertUserModelToGraph(&user))
	// Return the response
	return &model.MutationsResponse{
		Success: true,
		Message: "Location updated successfully",
		Users:   users,
	}, nil
}

// UpdateAndFetchRecommendations is the resolver for the updateAndFetchRecommendations mutation.
func (r *Resolver) UpdateAndFetchRecommendations(ctx context.Context) (*model.MutationsResponse, error) {
	// Retrieve user claims from context
	claims, ok := ctx.Value(controllers.UserCtx).(*models.Claims)
	if !ok {
		log.Println("Invalid context")
		return nil, fmt.Errorf("invalid context")
	}

	userID := claims.UserID

	// Update recommendations
	err := controllers.SettleRecommendations(userID)
	if err != nil {
		log.Printf("Error settling recommendations for user ID %d: %v", userID, err)
		return nil, fmt.Errorf("error settling recommendations: %v", err)
	}

	// Fetch updated recommendations
	recommendations, err := controllers.FetchRecommendations(userID)
	if err != nil {
		log.Printf("Error fetching recommendations for user ID %d: %v", userID, err)
		return nil, fmt.Errorf("error fetching recommendations: %v", err)
	}

	// Transform recommendations into GraphQL User objects
	var users []*model.User
	for _, rec := range recommendations {
		graphUser, err := getUserInfo(rec.RecommendationID)
		if err != nil {
			log.Printf("Error fetching user ID %d: %v", rec.RecommendationID, err)
			return nil, fmt.Errorf("error fetching user ID %d: %v", rec.RecommendationID, err)
		}
		users = append(users, graphUser)
	}

	return &model.MutationsResponse{
		Success: true,
		Message: "Recommendations updated and fetched successfully",
		Users:   users,
	}, nil
}
