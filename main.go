package main

import (
	"database/sql"
	"fmt"
	"log"
	"match-me-web/controllers"
	"match-me-web/db"
	"match-me-web/internal"
	"match-me-web/models"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

//var jwtKey = []byte(os.Getenv("JWT_SECRET_KEY"))

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000") // Replace with your React app's URL
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-CSRF-Token")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Call the next handler
		next.ServeHTTP(w, r)
	})
}

func main() {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Print("No .env file found!")
	}

	// Initialize logger
	//logger := log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)

	// Fetch database connection string from environment
	dataSourceName := os.Getenv("MATCHER_DB")
	// Check if database connection string is empty
	if dataSourceName == "" {
		internal.Logger.Println("MATCHER_DB environment variable is not set")
		os.Exit(1)
	}

	// Connect to PostgreSQL database as superuser (postgres)
	mainDb, err := sql.Open("postgres", dataSourceName+"postgres?sslmode=disable")
	if err != nil {
		internal.Logger.Fatalf("Failed to connect to the database: %v", err)
	}
	defer mainDb.Close()
	//set up db
	err = db.InitDb(internal.Logger, mainDb, dataSourceName)
	if err != nil {
		internal.Logger.Fatalf("Database setup failed: %v", err)
	}
	err = db.CreateTables()
	if err != nil {
		internal.Logger.Fatalf("Database setup failed: %v", err)
	}
	defer db.DB.Close()
	//TEST LOCATIONS
	//locations.IsWithinRadius(59.3261331, 27.4192555, 59.3796931, 28.179075, 70)
	//controllers.CompareUsersLocations(2)

	//start Server
	startServer()
}

func startServer() {

	mux := http.NewServeMux()
	corsMux := corsMiddleware(mux)

	// Serve the login.html and register.html files
	// Serve static files from the public directory
	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("./public"))))

	// Unprotected routes!
	mux.HandleFunc("/api/login", controllers.Login)
	mux.HandleFunc("/api/logout", controllers.Logout)
	mux.HandleFunc("/api/register", controllers.Register)
	mux.HandleFunc("/api/validate-token", controllers.ValidateToken)

	// ME ROUTES
	mux.HandleFunc("/me", controllers.JwtMiddleware(controllers.GetMe))
	mux.HandleFunc("/me/profile", controllers.JwtMiddleware(controllers.GetMeProfile))
	mux.HandleFunc("/me/bio", controllers.JwtMiddleware(controllers.GetMeBio))
	mux.HandleFunc("/recommendations", controllers.JwtMiddleware(controllers.GetRecommendations))
	mux.HandleFunc("/connections", controllers.JwtMiddleware(controllers.GetMeConnections))
	mux.HandleFunc("/blacklist", controllers.JwtMiddleware(controllers.GetMeBlackList))
	mux.HandleFunc("/me/location", controllers.JwtMiddleware(controllers.GetMeLocation))

	// API ROUTES
	// USERS ROUTE
	mux.HandleFunc("/api/users/", controllers.JwtMiddleware(controllers.UserHandler))

	// CHAT ROUTES
	mux.HandleFunc("/api/chat/sessions/", controllers.JwtMiddleware(controllers.ChatSession))
	//mux.HandleFunc("/api/chat/sessions/{sessionId}/messages", controllers.JwtMiddleware(controllers.InitSession))
	mux.HandleFunc("/api/chat/sessions/init", controllers.JwtMiddleware(controllers.InitSession))

	// Shouldn't the above handler actually theoretically handle all of the below cases?
	/*
			mux.HandleFunc("/api/users", controllers.JwtMiddleware(controllers.UserHandler))
			mux.HandleFunc("/api/users/{id}/profile", controllers.JwtMiddleware(controllers.UserHandler))
			mux.HandleFunc("/api/users/{id}/bio", controllers.JwtMiddleware(controllers.UserHandler))
			mux.HandleFunc("/api/users/{id}/location", controllers.JwtMiddleware(controllers.UserHandler))

			mux.HandleFunc("/api/users/{id}/incomingreq", controllers.JwtMiddleware(controllers.UserHandler)) //put

		mux.HandleFunc("/api/users/{id}/incominglist", controllers.JwtMiddleware(controllers.UserHandler))
		/*mux.HandleFunc("/api/users/{id}/outgoinglist", controllers.JwtMiddleware(controllers.UserHandler))
		// Connections route for requesting other users connections
		mux.HandleFunc("/api/users/{id}/connections", controllers.JwtMiddleware(controllers.UserHandler))
		mux.HandleFunc("/api/users/{id}/blacklist", controllers.JwtMiddleware(controllers.UserHandler))
	*/
	// Apply JWT middleware to protected routes!!
	// These need to be tested with React itself to actually properly emulate JWT interactivity.
	//mux.HandleFunc("/", controllers.MainPageHandler)
	// This works

	//test functionality
	mux.HandleFunc("/add-user", AddUser)
	internal.Logger.Print("Starting server...", os.Getenv("GO_SERVER_PORT"))
	internal.Logger.Print(http.ListenAndServe(os.Getenv("GO_SERVER_PORT"), corsMux))
}

// test function
func AddUser(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Error parsing form", http.StatusBadRequest)
		}
		name := r.FormValue("name")
		email := r.FormValue("email")
		about := r.FormValue("aboutMe")
		password := r.FormValue("password")
		bio := r.FormValue("bio")
		picture := r.FormValue("profilePicture")

		user := models.User{
			Name:           name,
			Email:          email,
			AboutMe:        &about,
			Bio:            &bio,
			ProfilePicture: picture,
			Password:       password,
		}
		// Moved user methods to model layer, change made here too.
		// Please check I did not break anything
		err = user.AddUser()
		if err != nil {
			http.Error(w, "Failed to save user data", http.StatusInternalServerError)
			return
		}
		// Respond to the client
		fmt.Fprintf(w, "User '%s' added successfully!", name)

	}
}
