package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"recipe-scraper/internal/engine"
	"recipe-scraper/internal/storage"
)

func main() {
	// Load recipes from output directory
	store, err := storage.New("./output")
	if err != nil {
		log.Fatal("Failed to initialize storage:", err)
	}

	recipes, err := store.LoadAll()
	if err != nil {
		log.Fatal("Failed to load recipes:", err)
	}

	log.Printf("Loaded %d recipes", len(recipes))
	eng := engine.New(recipes)

	// Enable CORS for frontend
	corsMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next(w, r)
		}
	}

	// Endpoint: /suggest?ingredients=chicken,garlic,yogurt&minMatch=2&top=10
	http.HandleFunc("/suggest", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		ingredientsStr := query.Get("ingredients")
		if ingredientsStr == "" {
			http.Error(w, "missing 'ingredients' parameter", http.StatusBadRequest)
			return
		}

		ingredients := strings.Split(ingredientsStr, ",")
		for i := range ingredients {
			ingredients[i] = strings.TrimSpace(ingredients[i])
		}

		minMatch := 1
		if mm := query.Get("minMatch"); mm != "" {
			if v, err := strconv.Atoi(mm); err == nil && v > 0 {
				minMatch = v
			}
		}

		top := 10
		if t := query.Get("top"); t != "" {
			if v, err := strconv.Atoi(t); err == nil && v > 0 {
				top = v
			}
		}

		results := eng.SuggestByIngredients(ingredients, minMatch, top)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(results); err != nil {
			log.Printf("JSON encode error: %v", err)
		}
	}))

	// Endpoint: /recipes (optional: list all recipes)
	http.HandleFunc("/recipes", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(recipes)
	}))

	port := ":8080"
	log.Printf("API server listening on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}