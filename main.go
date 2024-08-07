package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"match-me-web/controllers"
	"match-me-web/db"
	errors_middleware "match-me-web/errorsMiddleware"
	"match-me-web/graph"
	"match-me-web/internal"
	loadusers "match-me-web/loadUsers"
	"net/http"
	"os"
	"strings"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/joho/godotenv"
	"golang.org/x/net/websocket"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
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

	if promptYesNo("Would you like to clear the database? (y/n): ") {
		err = loadusers.DeleteDb()
		if err != nil {
			internal.Logger.Fatalf("Failed to clear database: %v", err)
		}
		internal.Logger.Println("Database cleared successfully.")
	} else {
		err = db.CreateTables()
		if err != nil {
			internal.Logger.Fatalf("Database setup failed: %v", err)
		}
		// Prompt user to load users
		if promptYesNo("Would you like to load users? (y/n): ") {
			loadusers.GenerateData()
			internal.Logger.Println("Users loaded successfully.")
		}
	}

	defer db.DB.Close()
	// Parse command-line flags
	debugMode := flag.Bool("d", false, "Run server in debug mode")
	flag.Parse()

	startServer(*debugMode)

}

func startServer(debugMode bool) {
	// Initialize custom resolver
	customResolver := graph.NewResolver()

	// Create the GraphQL server
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: customResolver,
	}))

	// Add WebSocket transport for subscriptions
	srv.AddTransport(&transport.Websocket{}) // Add WebSocket transport

	// Create HTTP mux
	mux := http.NewServeMux()
	corsMux := corsMiddleware(mux)

	if debugMode {
		// GraphQL Playground
		mux.Handle("/", withMiddleware(playground.Handler("GraphQL playground", "/query")))
		mux.Handle("/query", withMiddleware(graph.BypassJWTForSpecificMutations(graph.HandlerToHandlerFunc(srv))))

	}

	// Apply ErrorHandler middleware
	http.Handle("/", errors_middleware.ErrorHandler(mux))

	// Serve static files from the public directory
	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("./public"))))
	// Route to serve the diagram
	mux.HandleFunc("/diagram", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "db/diagram.png")
	})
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
	mux.HandleFunc("/update_recommendations", controllers.JwtMiddleware(controllers.UpdateRecommendations))

	// USERS ROUTE
	mux.Handle("/api/users/", controllers.JwtMiddleware(controllers.ValidateProfileViewWrapper(http.HandlerFunc(controllers.UserHandler))))

	// CHAT ROUTES
	mux.Handle("/ws/chat/", websocket.Handler(controllers.ChatSession))
	mux.Handle("/ws/users", websocket.Handler(controllers.WsHandler))
	mux.HandleFunc("/api/chat/sessions/init", controllers.JwtMiddleware(controllers.InitSession))
	mux.HandleFunc("/api/chat/sessions/", controllers.JwtMiddleware(controllers.GetSessionMessages))

	internal.Logger.Print("Starting server...", os.Getenv("GO_SERVER_PORT"))
	internal.Logger.Print(http.ListenAndServe(os.Getenv("GO_SERVER_PORT"), corsMux))
}

func promptYesNo(prompt string) bool {
	var response string
	for {
		internal.Logger.Print(prompt)
		_, err := fmt.Scanln(&response)
		if err != nil {
			internal.Logger.Printf("Error reading input: %v", err)
			continue
		}
		response = strings.ToLower(strings.TrimSpace(response))
		if response == "y" || response == "yes" {
			return true
		} else if response == "n" || response == "no" {
			return false
		}
		internal.Logger.Println("Please enter 'y' or 'n'")
	}
}

func withMiddleware(h http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
	for _, m := range middleware {
		h = m(h)
	}
	return h
}

/*
go get golang.org/x/tools/go/packages
go get golang.org/x/tools/imports
go get golang.org/x/text/cases
go get golang.org/x/text/language
go get github.com/urfave/cli/v2

go run github.com/99designs/gqlgen generate
*/
