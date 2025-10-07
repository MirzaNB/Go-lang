package user_routes

import (
	"net/http"
	"strings"

	"router_with_http/internal/handlers/user_handler"
)

func UserRoutesHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	userPath := strings.TrimPrefix(path, "/v1/users")
	
	// Handle trailing slash
	if userPath == "/" {
		userPath = ""
	}
	
	// Split the remaining path into segments
	segments := strings.Split(strings.Trim(userPath, "/"), "/")
	
	// Route based on segments
	switch len(segments) {
	case 0, 1:
		if segments[0] == "" {
			// GET /v1/users - List all users
			user_handler.HandleListUsers(w, r)
		} else {
			// GET /v1/users/{id} - Get specific user
			userID := segments[0]
			user_handler.HandleGetUser(w, r, userID)
		}
		
	case 2:
		userID := segments[0]
		action := segments[1]
		
		switch action {
		case "profile":
			user_handler.HandleGetUserProfile(w, r, userID)
		case "posts":
			user_handler.HandleGetUserPosts(w, r, userID)
		default:
			http.Error(w, "Invalid user action", http.StatusNotFound)
		}
		
	default:
		http.Error(w, "Route not found", http.StatusNotFound)
	}
}
