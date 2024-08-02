package controllers

import (
	"encoding/json"
	"fmt"
	"match-me-web/internal"
	"match-me-web/locations"
	"match-me-web/utility"

	"match-me-web/models"
	"match-me-web/services"
	"net/http"
)

// Consider making this an env var
const (
	// Define max memory limit for handling file uploads (in bytes)
	maxMemory = 10 * 1024 * 1024 // 10 MB
)

func UpdateUserProfile(w http.ResponseWriter, r *http.Request, userIDStr string) {
	userID, err := utility.ConvertToInt(userIDStr, w)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Parse multipart form data
	err = r.ParseMultipartForm(maxMemory)
	if err != nil {
		fmt.Println("Error parsing form data:", err)
		http.Error(w, "Failed to parse form data", http.StatusInternalServerError)
		return
	}

	// Access form fields
	name := r.FormValue("name")
	aboutMe := r.FormValue("aboutMe")

	profilePicPath, err := services.HandleFileUpload(r, userIDStr)
	if err != nil && err != http.ErrMissingFile {
		fmt.Println("Error handling file upload:", err)
		http.Error(w, "Failed to handle file upload", http.StatusInternalServerError)
		return
	}

	// Fetch existing user to preserve existing profile picture if not updated
	existingUser, err := FetchUser(userID)
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	// Update user object with form data and profile picture path
	updateUser := models.User{
		ID:             userID,
		Name:           name,
		AboutMe:        &aboutMe,
		ProfilePicture: existingUser.ProfilePicture,
	}

	if profilePicPath != "" {
		updateUser.ProfilePicture = "/" + profilePicPath
	}

	if r.FormValue("resetProfilePic") == "true" {
		updateUser.ProfilePicture = "/" + "public/static/profile_pics/default_user.jpg"
	}

	// Update user in the database
	err = updateUser.UpdateUser(userID, updateUser.Name, *updateUser.AboutMe, updateUser.ProfilePicture)
	if err != nil {
		fmt.Println("Error updating user:", err)
		http.Error(w, "Failed to update user", http.StatusInternalServerError)
		return
	} // Prepare response data
	responseData := struct {
		ID             int    `json:"id"`
		Name           string `json:"name"`
		AboutMe        string `json:"aboutMe"`
		ProfilePicture string `json:"profile_picture"`
	}{
		ID:             updateUser.ID,
		Name:           updateUser.Name,
		AboutMe:        *updateUser.AboutMe,
		ProfilePicture: updateUser.ProfilePicture,
	}

	// Convert response data to JSON
	responseJSON, err := json.Marshal(responseData)
	if err != nil {
		fmt.Println("Error marshalling response:", err)
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return
	}

	// Set content type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(responseJSON)
}

func UpdateUserBio(w http.ResponseWriter, r *http.Request, userID int) {
	// Parse form data from the request body
	// Parse form data from the request body
	var bio models.Bio
	err := json.NewDecoder(r.Body).Decode(&bio)
	if err != nil {
		http.Error(w, "Failed to parse request body", http.StatusBadRequest)
		return
	}
	// Set the UserID in the bio struct
	bio.UserID = userID

	// Update the bio in the database
	err = bio.UpdateBio(userID) // Adjust this according to your db package and instance
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to update bio: %v", err), http.StatusInternalServerError)
		return
	}

	//fmt.Printf("Updated bio for user %d: %+v\n", userID, bio)

	// Respond to the client
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Bio updated successfully"))
}

func HandleAcceptRequest(w http.ResponseWriter, r *http.Request, userID int) {
	// Parse incoming JSON payload
	internal.Logger.Printf("Accept Request called!")
	var payload map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error parsing request body: %v", err)
		return
	}

	acceptedUserID, ok := payload["acceptedUserId"].(float64)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error: acceptedUserId is missing or invalid")
		return
	}
	action, ok := payload["action"].(string)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Invalid action type")
		return
	}
	acceptedUser, err := FetchUser(int(acceptedUserID))
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	user, err := FetchUser(userID)
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}
	if action == "accept" {
		user.AddConnection(userID, int(acceptedUserID))
		acceptedUser.AddConnection(int(acceptedUserID), userID)
	}

	user.DeleteIncomingRequest(userID, int(acceptedUserID))
	recommendations, err := FetchRecommendations(userID)
	if err != nil {
		fmt.Println("Error fetching recommendations:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}
	for _, rec := range recommendations {
		if rec.RecommendationID == int(acceptedUserID) {
			user.DeleteRecommendation(userID, int(acceptedUserID))
			user.DeleteRecommendation(int(acceptedUserID), userID)
		}
	}

	// Send response indicating success
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Data accepted successfully for userID: %.0f", acceptedUserID)
}

func HandleOutgoingRequest(w http.ResponseWriter, r *http.Request, userID int) {
	//userIdToDelete
	// Parse incoming JSON payload
	var payload map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error parsing request body: %v", err)
		return
	}

	userIdToDeleteID, ok := payload["userIdToDelete"].(float64)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error: acceptedUserId is missing or invalid")
		return
	}

	deleteUser, err := FetchUser(int(userIdToDeleteID))
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	user, err := FetchUser(userID)
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	user.DeleteOutgoingRequest(userID, int(userIdToDeleteID))
	deleteUser.DeleteIncomingRequest(int(userIdToDeleteID), userID)
	// Send response indicating success
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Data accepted successfully for userID: %.0f", userIdToDeleteID)
}

// Refactored for clarity and legibility.
func HandleIncomingFriendRequest(w http.ResponseWriter, r *http.Request, userID int) {
	//internal.Logger.Print("Entered handleincomingfriendreq handler")

	var payload struct {
		Sender   int `json:"sender"`
		Receiver int `json:"receiver"`
	}

	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error parsing request body: %v", err)
		return
	}

	if payload.Sender == 0 {
		w.WriteHeader(http.StatusBadRequest)
		internal.Logger.Printf("%v Error: Sender likely invalid", w)
		return
	}
	/*
		ITS NOT GONNA WORK CAUSE IN THIS PUT ROUTE WE HAVE LOGGED USER|SO LOGED USER IS THE SENDER
		ITS NEVER GONNA MATCH TO RECEIVER
		// Ensure the receiver ID from the payload matches the userID from the route
		internal.Logger.Printf("UserID input: %v ; Payload.Receiver: %v", userID, payload.Receiver)
		if payload.Sender != userID {
			w.WriteHeader(http.StatusBadRequest)
			internal.Logger.Printf("Error: Sender ID mismatch: %v ", w)
			return
		}
	*/
	receiver, err := FetchUser(payload.Receiver)
	if err != nil {
		internal.Logger.Println("Error fetching receiver:", err)
		http.Error(w, "Failed to fetch receiver", http.StatusInternalServerError)
		return
	}

	sender, err := FetchUser(payload.Sender)
	if err != nil {
		internal.Logger.Println("Error fetching sender:", err)
		http.Error(w, "Failed to fetch sender", http.StatusInternalServerError)
		return
	}
	//get sender incoming reqs
	senderIncomingReqs, err := FetchIncomingRequests(sender.ID)
	if err != nil {
		internal.Logger.Println("Error fetching sender incoming requests:", err)
		http.Error(w, "Failed to fetch sender", http.StatusInternalServerError)
		return
	}
	if utility.ContainsId(senderIncomingReqs.SendersIDs, receiver.ID) {
		sender.DeleteIncomingRequest(sender.ID, receiver.ID)
		receiver.DeleteOutgoingRequest(receiver.ID, sender.ID)
		sender.AddConnection(sender.ID, receiver.ID)
		receiver.AddConnection(receiver.ID, sender.ID)
		recommendations, err := FetchRecommendations(sender.ID)
		if err != nil {
			fmt.Println("Error fetching recommendations:", err)
			http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
			return
		}
		for _, rec := range recommendations {
			if rec.RecommendationID == receiver.ID {
				sender.DeleteRecommendation(sender.ID, receiver.ID)
				receiver.DeleteRecommendation(receiver.ID, sender.ID)
			}
		}
		return
	}
	err = sender.AddOutgoingRequest(sender.ID, receiver.ID)
	if err != nil {
		internal.Logger.Println("Error adding outgoing request:", err)
		http.Error(w, "Failed to add outgoing request", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Friend request sent successfully")
}

func HandleConnectionRequest(w http.ResponseWriter, r *http.Request, userID int) {
	var payload map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&payload)
	internal.Logger.Printf("Payload: %v", err)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error parsing request body: %v", err)
		return
	}

	receiverId, ok := payload["receiverId"].(float64)

	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error: receiver is missing or invalid")
		return
	}

	sender, err := FetchUser(userID)
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}
	receiver, err := FetchUser(int(receiverId))
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	sender.DeleteConnection(sender.ID, receiver.ID)
	receiver.DeleteConnection(receiver.ID, sender.ID)
	sessionId, err := models.GetChatSessionIDByUsers(sender.ID, receiver.ID)
	if err != nil {
		fmt.Println("Error fetching session:", err)
		http.Error(w, "Failed to fetch session", http.StatusInternalServerError)
		return
	}
	models.DeleteSessionAndMessagesByID(sessionId)

}
func HandleRecommendationRequest(w http.ResponseWriter, r *http.Request, userID int) {
	var payload map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error parsing request body: %v", err)
		return
	}
	recommendedUserId, ok := payload["recommendedUserId"].(float64)

	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error: rec user is missing or invalid")
		return
	}

	action, ok := payload["action"].(string)

	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error: action  is missing or invalid")
		return
	}
	sender, err := FetchUser(userID)
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}
	receiver, err := FetchUser(int(recommendedUserId))
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}
	if action == "delete" {
		sender.DeleteRecommendation(sender.ID, receiver.ID)
		receiver.DeleteRecommendation(receiver.ID, sender.ID)
		sender.AddToBlackListReq(sender.ID, receiver.ID)
		receiver.AddToBlackListReq(receiver.ID, sender.ID)
	}
	if action == "add" {
		fmt.Println("add to rec")
	}

}

func HandleBlacklistRequest(w http.ResponseWriter, r *http.Request, userID int) {
	// Parse incoming JSON payload
	var payload map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error parsing request body: %v", err)
		return
	}

	blacklistedUserID, ok := payload["blacklistedUserId"].(float64)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error: blacklistedUserId is missing or invalid")
		return
	}
	action, ok := payload["action"].(string)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Invalid action type")
		return
	}
	blacklistedUser, err := FetchUser(int(blacklistedUserID))
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}

	user, err := FetchUser(userID)
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}
	if action == "add" {
		//should be added to both black lists?????
		user.AddToBlackListReq(userID, int(blacklistedUserID))
		blacklistedUser.AddToBlackListReq(int(blacklistedUserID), userID)

	} else if action == "delete" {
		//if one user want to remove someone from black list but the other will not remove ???? how to handle

		user.DeleteFromBlackList(userID, int(blacklistedUserID))
		blacklistedUser.DeleteFromBlackList(int(blacklistedUserID), userID)
	}

	// Send response indicating success
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Data accepted successfully for userID: %.0f", blacklistedUserID)
}

func UpdateUserLocation(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	user, err := FetchUser(userID)
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}
	var location models.Location
	if err := json.NewDecoder(r.Body).Decode(&location); err != nil {
		http.Error(w, fmt.Sprintf("Failed to decode JSON: %v", err), http.StatusBadRequest)
		return
	}
	//add error handling
	lat, lng, _ := locations.GetLatLngByCity(location.Location)
	location.Latitude = lat
	location.Longitude = lng
	user.UpdateLocation(location.Location, location.Radius, location.Latitude, location.Longitude)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"message": "Location updated successfully"}`)
}

func UpdateImportantFields(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		http.Error(w, "Failed to get user ID", http.StatusInternalServerError)
		return
	}
	user, err := FetchUser(userID)
	if err != nil {
		fmt.Println("Error fetching user:", err)
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}
	var payload struct {
		Fields []string `json:"fields"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, fmt.Sprintf("Failed to decode JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Create ImportantFields struct
	importantFields := models.ImportantFields{
		UserID:     userID,
		FieldNames: payload.Fields,
	}

	//fmt.Printf("Received fields for User ID %d: %v\n", userID, importantFields.FieldNames)
	user.UpdateImportantFields(importantFields.FieldNames)
	// Respond with success message
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"message": "Important fields updated successfully"}`)
}

func UpdateUserSearchBio(w http.ResponseWriter, r *http.Request, userID int) {
	// Parse form data from the request body
	// Parse form data from the request body
	var bio models.Bio
	err := json.NewDecoder(r.Body).Decode(&bio)
	if err != nil {
		http.Error(w, "Failed to parse request body", http.StatusBadRequest)
		return
	}
	// Set the UserID in the bio struct
	bio.UserID = userID

	// Update the bio in the database
	err = bio.UpdateSearchBio(userID) // Adjust this according to your db package and instance
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to update bio: %v", err), http.StatusInternalServerError)
		return
	}

	//fmt.Printf("Updated bio for user %d: %+v\n", userID, bio)

	// Respond to the client
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Search Bio updated successfully"))
}
