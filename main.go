package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/joho/godotenv"
)

// Data structures
type StringAnalysis struct {
	ID         string     `json:"id"`
	Value      string     `json:"value"`
	Properties Properties `json:"properties"`
	CreatedAt  string     `json:"created_at"`
}

type Properties struct {
	Length           int            `json:"length"`
	IsPalindrome     bool           `json:"is_palindrome"`
	UniqueCharacters int            `json:"unique_characters"`
	WordCount        int            `json:"word_count"`
	SHA256Hash       string         `json:"sha256_hash"`
	CharFrequencyMap map[string]int `json:"character_frequency_map"`
}

type ListResponse struct {
	Data           []*StringAnalysis      `json:"data"`
	Count          int                    `json:"count"`
	FiltersApplied map[string]interface{} `json:"filters_applied,omitempty"`
}

type NLResponse struct {
	Data             []*StringAnalysis `json:"data"`
	Count            int               `json:"count"`
	InterpretedQuery InterpretedQuery  `json:"interpreted_query"`
}

type InterpretedQuery struct {
	Original      string                 `json:"original"`
	ParsedFilters map[string]interface{} `json:"parsed_filters"`
}

// Storage
var (
	store = make(map[string]*StringAnalysis)
	mu    sync.RWMutex
)

func main() {
	// Load env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Routes
	http.HandleFunc("/strings", stringsHandler)
	http.HandleFunc("/strings/filter-by-natural-language", nlFilterHandler)
	http.HandleFunc("/strings/", specificStringHandler)
	http.HandleFunc("/openapi", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-yaml")
		w.Header().Set("Access-Control-Allow-Origin", "*") // Add CORS anyway
		http.ServeFile(w, r, "openapi.yaml")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func stringsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPost:
		createStringHandler(w, r)
	case http.MethodGet:
		listStringsHandler(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func createStringHandler(w http.ResponseWriter, r *http.Request) {
	var rawReq map[string]interface{}

	if err := json.NewDecoder(r.Body).Decode(&rawReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid JSON body",
		})
		return
	}

	valueRaw, exists := rawReq["value"]
	if !exists {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Missing 'value' field",
		})
		return
	}

	value, ok := valueRaw.(string)
	if !ok {
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Value must be a string",
		})
		return
	}

	analysis, err := addString(value)
	if err != nil {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "String already exists",
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(analysis)
}

func listStringsHandler(w http.ResponseWriter, r *http.Request) {
	all := getAllStrings()

	query := r.URL.Query()
	filters := make(map[string]interface{})

	filtered := all

	if isPalin := query.Get("is_palindrome"); isPalin != "" {
		palindrome, err := strconv.ParseBool(isPalin)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid is_palindrome value",
			})
			return
		}
		filters["is_palindrome"] = palindrome
		filtered = filterByPalindrome(filtered, palindrome)
	}

	if minLen := query.Get("min_length"); minLen != "" {
		min, err := strconv.Atoi(minLen)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid min_length value",
			})
			return
		}
		filters["min_length"] = min
		filtered = filterByMinLength(filtered, min)
	}

	if maxLen := query.Get("max_length"); maxLen != "" {
		max, err := strconv.Atoi(maxLen)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid max_length value",
			})
			return
		}
		filters["max_length"] = max
		filtered = filterByMaxLength(filtered, max)
	}

	if wordCnt := query.Get("word_count"); wordCnt != "" {
		count, err := strconv.Atoi(wordCnt)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid word_count value",
			})
			return
		}
		filters["word_count"] = count
		filtered = filterByWordCount(filtered, count)
	}

	if char := query.Get("contains_character"); char != "" {
		filters["contains_character"] = char
		filtered = filterByContainsChar(filtered, char)
	}

	response := ListResponse{
		Data:  filtered,
		Count: len(filtered),
	}

	if len(filters) > 0 {
		response.FiltersApplied = filters
	}

	json.NewEncoder(w).Encode(response)
}

func specificStringHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	path := strings.TrimPrefix(r.URL.Path, "/strings/")

	value, err := url.QueryUnescape(path)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid URL encoding",
		})
		return
	}

	switch r.Method {
	case http.MethodGet:
		getStringHandler(w, value)
	case http.MethodDelete:
		deleteStringHandler(w, value)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getStringHandler(w http.ResponseWriter, value string) {
	analysis, exists := getString(value)
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "String not found",
		})
		return
	}

	json.NewEncoder(w).Encode(analysis)
}

func deleteStringHandler(w http.ResponseWriter, value string) {
	if !deleteString(value) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "String not found",
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func nlFilterHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	query := r.URL.Query().Get("query")
	if query == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Missing query parameter",
		})
		return
	}

	filters, err := parseNaturalLanguage(query)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	all := getAllStrings()
	filtered := applyFilters(all, filters)

	response := NLResponse{
		Data:  filtered,
		Count: len(filtered),
		InterpretedQuery: InterpretedQuery{
			Original:      query,
			ParsedFilters: filters,
		},
	}

	json.NewEncoder(w).Encode(response)
}

func parseNaturalLanguage(query string) (map[string]interface{}, error) {
	filters := make(map[string]interface{})
	lower := strings.ToLower(query)

	if strings.Contains(lower, "single word") || strings.Contains(lower, "one word") {
		filters["word_count"] = 1
	}

	if strings.Contains(lower, "palindrom") {
		filters["is_palindrome"] = true
	}

	if strings.Contains(lower, "first vowel") {
		filters["contains_character"] = "a"
	}

	if strings.Contains(lower, "longer than") {
		parts := strings.Split(lower, "longer than")
		if len(parts) > 1 {
			words := strings.Fields(parts[1])
			if len(words) > 0 {
				if num, err := strconv.Atoi(words[0]); err == nil {
					filters["min_length"] = num + 1
				}
			}
		}
	}

	if strings.Contains(lower, "containing") && strings.Contains(lower, "letter") {
		parts := strings.Split(lower, "letter")
		if len(parts) > 1 {
			words := strings.Fields(parts[1])
			if len(words) > 0 {
				filters["contains_character"] = string(words[0][0])
			}
		}
	}

	return filters, nil
}

func applyFilters(data []*StringAnalysis, filters map[string]interface{}) []*StringAnalysis {
	result := data

	if palin, ok := filters["is_palindrome"]; ok {
		isPalin := palin.(bool)
		result = filterByPalindrome(result, isPalin)
	}

	if minLen, ok := filters["min_length"]; ok {
		min := minLen.(int)
		result = filterByMinLength(result, min)
	}

	if maxLen, ok := filters["max_length"]; ok {
		max := maxLen.(int)
		result = filterByMaxLength(result, max)
	}

	if wordCnt, ok := filters["word_count"]; ok {
		count := wordCnt.(int)
		result = filterByWordCount(result, count)
	}

	if char, ok := filters["contains_character"]; ok {
		charStr := char.(string)
		result = filterByContainsChar(result, charStr)
	}

	return result
}

func filterByPalindrome(data []*StringAnalysis, isPalin bool) []*StringAnalysis {
	result := make([]*StringAnalysis, 0)
	for _, item := range data {
		if item.Properties.IsPalindrome == isPalin {
			result = append(result, item)
		}
	}
	return result
}

func filterByMinLength(data []*StringAnalysis, min int) []*StringAnalysis {
	result := make([]*StringAnalysis, 0)
	for _, item := range data {
		if item.Properties.Length >= min {
			result = append(result, item)
		}
	}
	return result
}

func filterByMaxLength(data []*StringAnalysis, max int) []*StringAnalysis {
	result := make([]*StringAnalysis, 0)
	for _, item := range data {
		if item.Properties.Length <= max {
			result = append(result, item)
		}
	}
	return result
}

func filterByWordCount(data []*StringAnalysis, count int) []*StringAnalysis {
	result := make([]*StringAnalysis, 0)
	for _, item := range data {
		if item.Properties.WordCount == count {
			result = append(result, item)
		}
	}
	return result
}

func filterByContainsChar(data []*StringAnalysis, char string) []*StringAnalysis {
	result := make([]*StringAnalysis, 0)
	for _, item := range data {
		if strings.Contains(item.Value, char) {
			result = append(result, item)
		}
	}
	return result
}

func addString(value string) (*StringAnalysis, error) {
	mu.Lock()
	defer mu.Unlock()

	if _, exists := store[value]; exists {
		return nil, fmt.Errorf("string already exists")
	}

	analysis := newStringAnalysis(value)
	store[value] = analysis

	return analysis, nil
}

func getString(value string) (*StringAnalysis, bool) {
	mu.RLock()
	defer mu.RUnlock()

	analysis, exists := store[value]
	return analysis, exists
}

func getAllStrings() []*StringAnalysis {
	mu.RLock()
	defer mu.RUnlock()

	result := make([]*StringAnalysis, 0, len(store))
	for _, analysis := range store {
		result = append(result, analysis)
	}

	return result
}

func deleteString(value string) bool {
	mu.Lock()
	defer mu.Unlock()

	if _, exists := store[value]; !exists {
		return false
	}

	delete(store, value)
	return true
}

func computeLength(s string) int {
	return len(s)
}

func isPalindrome(s string) bool {
	lower := strings.ToLower(s)
	runes := []rune(lower)

	for i := 0; i < len(runes)/2; i++ {
		if runes[i] != runes[len(runes)-1-i] {
			return false
		}
	}

	return true
}

func countUniqueChars(s string) int {
	charSet := make(map[rune]bool)

	for _, char := range s {
		charSet[char] = true
	}

	return len(charSet)
}

func countWords(s string) int {
	words := strings.Fields(s)
	return len(words)
}

func computeSHA256(s string) string {
	h := sha256.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

func buildCharFrequencyMap(s string) map[string]int {
	freqMap := make(map[string]int)

	for _, char := range s {
		charStr := string(char)
		freqMap[charStr]++
	}

	return freqMap
}

func newStringAnalysis(value string) *StringAnalysis {
	return &StringAnalysis{
		ID:    computeSHA256(value),
		Value: value,
		Properties: Properties{
			Length:           computeLength(value),
			IsPalindrome:     isPalindrome(value),
			UniqueCharacters: countUniqueChars(value),
			WordCount:        countWords(value),
			SHA256Hash:       computeSHA256(value),
			CharFrequencyMap: buildCharFrequencyMap(value),
		},
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}
