package main

import (
	"encoding/json"
	"fmt"
	"time"
	"crypto/sha256"
	"net/http"
	"sync"
	"strings"
	"strconv"
	"regexp"
)


type Properties struct {
	Length					int			`json:"length"`
	Is_palindrome			bool			`json:"is_palindrome"`
	Unique_characters		int				`json:"unique_characters"`
	Word_count				int				`json:"word_count"`
	Sha256_hash				string			`json:"sha256_hash"`
	Character_frequency_map	map[string]int	`json:"character_frequency_map"`
}

type AnalyzedString struct {
	Id			string		`json:"id"`
	Value		string		`json:"value"`
	Properties	Properties	`json:"properties"`
	Created_at	time.Time	`json:"created_at"`
}

type StringStore struct {
	mu		sync.RWMutex
	data	map[string]*AnalyzedString
}


// initializes new string storage
func NewStringStore() *StringStore {
	return &StringStore{
		data: make(map[string]*AnalyzedString),
	}
}


// stores the string
func (s *StringStore) Store(id string, str *AnalyzedString) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[id] = str
}

// fetches stored string
func (s *StringStore) Get(id string) (*AnalyzedString, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	str, exists := s.data[id]
	if !exists {
		return nil, fmt.Errorf("string not found")
	}
	return str, nil
}

// fetches all analyzed string
func (s *StringStore) GetAll() []*AnalyzedString {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []*AnalyzedString
	for _, str := range s.data {
		results = append(results, str)
	}
	return results
}

// deletes stored string
func (s *StringStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.data[id]; !exists {
		return fmt.Errorf("string not found")
	}
	delete(s.data, id)
	return nil
}


func AnalyzeString(value string) *AnalyzedString {
	hash := sha256Hash(value)

	return &AnalyzedString{
		Id: hash,
		Value: value,
		Properties: Properties{
			Length:						len(value),
			Is_palindrome:				isPalindrome(value),
			Unique_characters:			uniqueChar(value),
			Word_count:					wordCount(value),
			Sha256_hash:				hash,
			Character_frequency_map:	characterFrequencyMap(value),
		},
		Created_at: time.Now().UTC(),
	}
}

// case insensitive palindrome checker
func isPalindrome(s string) bool {
	lower := strings.ToLower(s)
	for i := 0; i < len(lower)/2; i++ {
		if lower[i] != lower[len(lower)-1-i] {
			return false
		}
	}
	return true
}


// count unique characters
func uniqueChar(s string) int {
	charMap := make(map[rune]bool)
	for _, char := range s {
		charMap[char] = true
	}
	return len(charMap)
}


// Count of words separated by whitespace
func wordCount(s string) int {
	words := strings.Fields(s)
	return len(words)
}


// sha256 hash of the string for unique identification
func sha256Hash(s string) string {
	hash := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", hash)
}


// character occurrence
func characterFrequencyMap(s string) map[string]int {
	freqMap := make(map[string]int)
	for _, char := range s {
		freqMap[string(char)]++
	}
	return freqMap
}

type Filters struct {
	IsPalindrome		*bool		`json:"is_palindrome"`
	MinLength		*int		`json:"min_length"`
	MaxLength		*int		`json:"max_length"`
	WordCount		*int		`json:"word_count"`
	ContainsCharacter	*string		`json:"contains_character"`
}

func applyFilters(analyzedStrings []*AnalyzedString, filters Filters) []*AnalyzedString {
	var filtered []*AnalyzedString
	for _, str := range analyzedStrings {
		if filters.IsPalindrome != nil && *filters.IsPalindrome != str.Properties.Is_palindrome {
			continue
		}
		if filters.MinLength != nil && *filters.MinLength > str.Properties.Length {
			continue
		}
		if filters.MaxLength != nil && *filters.MaxLength < str.Properties.Length {
			continue
		}
		if filters.WordCount != nil && *filters.WordCount != str.Properties.Word_count {
			continue
		}
		if filters.ContainsCharacter != nil && !strings.Contains(str.Value, *filters.ContainsCharacter) {
			continue
		}
		filtered = append(filtered, str)
	}
	return filtered
}

// parseNaturalLanguageQuery uses regex to extract filters from natural language
func parseNaturalLanguageQuery(query string) (Filters, error) {
	filters := Filters{}
	lowerQuery := strings.ToLower(query)

	// Pattern: "palindrome" or "palindromic"
	if matched, _ := regexp.MatchString(`\b(palindrome|palindromic)\b`, lowerQuery); matched {
		palindTrue := true
		filters.IsPalindrome = &palindTrue
	}

	// Pattern: "single word" or "one word" -> word_count = 1
	if matched, _ := regexp.MatchString(`\b(single|one)\s+word\b`, lowerQuery); matched {
		wordCount := 1
		filters.WordCount = &wordCount
	}

	// Pattern: "X words" where X is a number
	wordCountRegex := regexp.MustCompile(`\b(\d+)\s+words?\b`)
	if matches := wordCountRegex.FindStringSubmatch(lowerQuery); len(matches) > 1 {
		if count, err := strconv.Atoi(matches[1]); err == nil {
			filters.WordCount = &count
		}
	}

	// Pattern: "longer than X" or "more than X characters" -> min_length = X + 1
	longerThanRegex := regexp.MustCompile(`\b(?:longer|more)\s+than\s+(\d+)(?:\s+characters?)?\b`)
	if matches := longerThanRegex.FindStringSubmatch(lowerQuery); len(matches) > 1 {
		if length, err := strconv.Atoi(matches[1]); err == nil {
			minLen := length + 1
			filters.MinLength = &minLen
		}
	}

	// Pattern: "shorter than X" or "less than X characters" -> max_length = X - 1
	shorterThanRegex := regexp.MustCompile(`\b(?:shorter|less)\s+than\s+(\d+)(?:\s+characters?)?\b`)
	if matches := shorterThanRegex.FindStringSubmatch(lowerQuery); len(matches) > 1 {
		if length, err := strconv.Atoi(matches[1]); err == nil {
			maxLen := length - 1
			filters.MaxLength = &maxLen
		}
	}

	// Pattern: "at least X characters" -> min_length = X
	atLeastRegex := regexp.MustCompile(`\bat\s+least\s+(\d+)(?:\s+characters?)?\b`)
	if matches := atLeastRegex.FindStringSubmatch(lowerQuery); len(matches) > 1 {
		if length, err := strconv.Atoi(matches[1]); err == nil {
			filters.MinLength = &length
		}
	}

	// Pattern: "at most X characters" -> max_length = X
	atMostRegex := regexp.MustCompile(`\bat\s+most\s+(\d+)(?:\s+characters?)?\b`)
	if matches := atMostRegex.FindStringSubmatch(lowerQuery); len(matches) > 1 {
		if length, err := strconv.Atoi(matches[1]); err == nil {
			filters.MaxLength = &length
		}
	}

	// Pattern: "containing letter X" or "contain the letter X" or "with letter X"
	letterRegex := regexp.MustCompile(`\b(?:contain(?:ing)?|with)(?:\s+the)?\s+letter\s+([a-z])\b`)
	if matches := letterRegex.FindStringSubmatch(lowerQuery); len(matches) > 1 {
		filters.ContainsCharacter = &matches[1]
	}

	// Pattern: "first vowel" -> a
	if matched, _ := regexp.MatchString(`\bfirst\s+vowel\b`, lowerQuery); matched {
		firstVowel := "a"
		filters.ContainsCharacter = &firstVowel
	}

	// Pattern: "last vowel" -> u
	if matched, _ := regexp.MatchString(`\blast\s+vowel\b`, lowerQuery); matched {
		lastVowel := "u"
		filters.ContainsCharacter = &lastVowel
	}

	// Pattern: "strings containing X" where X is a single character
	containingCharRegex := regexp.MustCompile(`\bcontaining\s+(?:the\s+)?([a-z])\b`)
	if matches := containingCharRegex.FindStringSubmatch(lowerQuery); len(matches) > 1 {
		filters.ContainsCharacter = &matches[1]
	}

	return filters, nil
}

// writeJSON writes pretty-printed JSON response
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}
	w.Write(jsonData)
}

// POST - Create and analyze new string
func (s* StringStore) CreateStringHandler(w http.ResponseWriter, req *http.Request) {
	var reqBody struct {
		Value string `json:"value"`
	}

	if err := json.NewDecoder(req.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if reqBody.Value == "" {
		http.Error(w, "Missing 'value' field", http.StatusBadRequest)
		return 
	}

	analyzed := AnalyzeString(reqBody.Value)

	if _, err := s.Get(analyzed.Id); err == nil {
		http.Error(w, "String already exists", http.StatusConflict)
		return
	}

	s.Store(analyzed.Id, analyzed)

	writeJSON(w, http.StatusCreated, analyzed)
}

// GET - Get a specific analyzed string
func (s *StringStore) HandleGetString(w http.ResponseWriter, r *http.Request) {
	// extract string value from URL path
	path := strings.TrimPrefix(r.URL.Path, "/strings/")
	if path == "" {
		http.Error(w, "String value required", http.StatusBadRequest)
		return
	}

	id := sha256Hash(path)

	analyzed, err := s.Get(id)
	if err != nil {
		http.Error(w, "String not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, analyzed)
}


// GET - Get all strings with optional filtering
func (s *StringStore) HandleGetAllStrings(w http.ResponseWriter, r *http.Request) {
	allStrings := s.GetAll()

	filters := Filters{}
	query := r.URL.Query()

	if val := query.Get("is_palindrome"); val != "" {
		isPalin, err := strconv.ParseBool(val)
		if err != nil {
			http.Error(w, "Invalid is_palindrome parameter", http.StatusBadRequest)
			return
		}
		filters.IsPalindrome = &isPalin
	}

	if val := query.Get("min_length"); val != "" {
		minLen, err := strconv.Atoi(val)
		if err != nil {
			http.Error(w, "Invalid min_length parameter", http.StatusBadRequest)
			return
		}
		filters.MinLength = &minLen
	}

	if val := query.Get("max_length"); val != "" {
		maxLen, err := strconv.Atoi(val)
		if err != nil {
			http.Error(w, "Invalid max_length parameter", http.StatusBadRequest)
			return
		}
		filters.MaxLength = &maxLen
	}

	if val := query.Get("word_count"); val != "" {
		wordCnt, err := strconv.Atoi(val)
		if err != nil {
			http.Error(w, "Invalid word_count parameter", http.StatusBadRequest)
			return
		}
		filters.WordCount = &wordCnt
	}

	if val := query.Get("contains_character"); val != "" {
		filters.ContainsCharacter = &val
	}

	filteredStrings := applyFilters(allStrings, filters)

	response := map[string]interface{}{
		"data":	filteredStrings,
		"count":	len(filteredStrings),
		"filters_applied":	map[string]interface{}{
			"is_palindrome":	filters.IsPalindrome,
			"min_length":	filters.MinLength,
			"max_length":	filters.MaxLength,
			"word_count":	filters.WordCount,
			"contains_character":	filters.ContainsCharacter,
		},
	}

	writeJSON(w, http.StatusOK, response)
}


// GET - Natural Language Filtering
func (s *StringStore) HandleNLP(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		http.Error(w, "Missing 'query' parameter", http.StatusBadRequest)
		return
	}

	// Parse the natural language query into filters
	filters, err := parseNaturalLanguageQuery(query)
	if err != nil {
		http.Error(w, "Unable to parse natural language query", http.StatusBadRequest)
		return
	}

	// Get all strings and apply filters
	allStrings := s.GetAll()
	filteredStrings := applyFilters(allStrings, filters)

	// Build the parsed filters map for response
	parsedFilters := make(map[string]interface{})
	if filters.IsPalindrome != nil {
		parsedFilters["is_palindrome"] = *filters.IsPalindrome
	}
	if filters.MinLength != nil {
		parsedFilters["min_length"] = *filters.MinLength
	}
	if filters.MaxLength != nil {
		parsedFilters["max_length"] = *filters.MaxLength
	}
	if filters.WordCount != nil {
		parsedFilters["word_count"] = *filters.WordCount
	}
	if filters.ContainsCharacter != nil {
		parsedFilters["contains_character"] = *filters.ContainsCharacter
	}

	response := map[string]interface{}{
		"data":  filteredStrings,
		"count": len(filteredStrings),
		"interpreted_query": map[string]interface{}{
			"original":       query,
			"parsed_filters": parsedFilters,
		},
	}

	writeJSON(w, http.StatusOK, response)
}

// Delete - Delete a string
func (s *StringStore) HandleDeleteString(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/strings/")
	if path == "" {
		http.Error(w, "String value required", http.StatusBadRequest)
		return
	}

	id := sha256Hash(path)

	if err := s.Delete(id); err != nil {
		http.Error(w, "String not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func main() {
	store := NewStringStore()

	http.HandleFunc("/strings", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			store.CreateStringHandler(w, r)
		case http.MethodGet:
			store.HandleGetAllStrings(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/strings/filter-by-natural-language", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			store.HandleNLP(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/strings/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			store.HandleGetString(w, r)
		case http.MethodDelete:
			store.HandleDeleteString(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	port := ":8080"
	fmt.Printf("Server starting on port %s...\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}
