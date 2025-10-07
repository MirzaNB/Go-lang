package user_handler

import(
	"log"
	"net/http"
	"strconv"
)


func HandleListUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	log.Println("Listing all users")
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"users": ["user1", "user2", "user3"]}`))
}

func HandleGetUser(w http.ResponseWriter, r *http.Request, userID string) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Validate userID is numeric (optional)
	if _, err := strconv.Atoi(userID); err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	
	log.Printf("Getting user: %s", userID)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"id": "` + userID + `", "name": "John Doe"}`))
}

func HandleGetUserProfile(w http.ResponseWriter, r *http.Request, userID string) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	log.Printf("Getting profile for user: %s", userID)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"userId": "` + userID + `", "profile": {"email": "john@example.com"}}`))
}

func HandleGetUserPosts(w http.ResponseWriter, r *http.Request, userID string) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	log.Printf("Getting posts for user: %s", userID)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"userId": "` + userID + `", "posts": ["post1", "post2"]}`))
}
