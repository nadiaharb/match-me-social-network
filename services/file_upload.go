package services

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	_ "github.com/lib/pq"
)

const (
	uploadDirectory = "./public/static/profile_pics"
)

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
