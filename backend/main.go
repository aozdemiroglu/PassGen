package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
)

type GenerateRequest struct {
	Length    int  `json:"length"`
	Numbers   bool `json:"numbers"`
	Symbols   bool `json:"symbols"`
	MixedCase bool `json:"mixedCase"`
}

type GenerateResponse struct {
	Password string `json:"password"`
	Strength string `json:"strength"`
	Score    int    `json:"score"`
}

const (
	lettersLower = "abcdefghijklmnopqrstuvwxyz"
	lettersUpper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits       = "0123456789"
	symbols      = "!#$%&@?*"
)

func generatePassword(length int, useNumbers, useSymbols, mixedCase bool) (string, string, int) {
	if length < 4 {
		length = 4
	}
	if length > 128 {
		length = 128
	}

	var charset strings.Builder
	charset.WriteString(lettersLower)

	if mixedCase {
		charset.WriteString(lettersUpper)
	}
	if useNumbers {
		charset.WriteString(digits)
	}
	if useSymbols {
		charset.WriteString(symbols)
	}

	charsetStr := charset.String()
	result := make([]byte, length)

	// Ensure at least one of each required type
	pos := 0
	if mixedCase {
		result[pos] = lettersLower[secureRand(len(lettersLower))]
		pos++
		result[pos] = lettersUpper[secureRand(len(lettersUpper))]
		pos++
	}
	if useNumbers {
		result[pos] = digits[secureRand(len(digits))]
		pos++
	}
	if useSymbols {
		result[pos] = symbols[secureRand(len(symbols))]
		pos++
	}

	// Fill remaining with random chars from charset
	for i := pos; i < length; i++ {
		result[i] = charsetStr[secureRand(len(charsetStr))]
	}

	// Shuffle the result
	for i := length - 1; i > 0; i-- {
		j := secureRand(i + 1)
		result[i], result[j] = result[j], result[i]
	}

	password := string(result)
	strength, score := calculateStrength(password, useNumbers, useSymbols, mixedCase)

	return password, strength, score
}

func secureRand(max int) int {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		log.Fatal(err)
	}
	return int(n.Int64())
}

func calculateStrength(password string, useNumbers, useSymbols, mixedCase bool) (string, int) {
	score := 0
	length := len(password)

	// Length scoring
	if length >= 8 {
		score += 25
	}
	if length >= 12 {
		score += 15
	}
	if length >= 16 {
		score += 10
	}
	if length >= 20 {
		score += 10
	}

	// Character variety scoring
	hasLower := strings.ContainsAny(password, lettersLower)
	hasUpper := mixedCase && strings.ContainsAny(password, lettersUpper)
	hasDigit := useNumbers && strings.ContainsAny(password, digits)
	hasSymbol := useSymbols && strings.ContainsAny(password, symbols)

	charTypes := 0
	if hasLower {
		charTypes++
	}
	if hasUpper {
		charTypes++
	}
	if hasDigit {
		charTypes++
	}
	if hasSymbol {
		charTypes++
	}

	score += charTypes * 10

	// Entropy bonus
	if charTypes >= 3 && length >= 12 {
		score += 10
	}

	// Clamp
	if score > 100 {
		score = 100
	}

	var strength string
	switch {
	case score >= 80:
		strength = "Strong"
	case score >= 60:
		strength = "Good"
	case score >= 40:
		strength = "Fair"
	default:
		strength = "Weak"
	}

	return strength, score
}

func handleGenerate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Length == 0 {
		req.Length = 12
	}

	password, strength, score := generatePassword(req.Length, req.Numbers, req.Symbols, req.MixedCase)

	resp := GenerateResponse{
		Password: password,
		Strength: strength,
		Score:    score,
	}

	json.NewEncoder(w).Encode(resp)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "app": "PassGenV01"})
}

func main() {
	port := "8080"

	// Serve frontend
	fs := http.FileServer(http.Dir("/app/frontend/dist"))
	http.Handle("/", fs)

	http.HandleFunc("/api/generate", handleGenerate)
	http.HandleFunc("/api/health", handleHealth)

	fmt.Printf("PassGenV01 starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}