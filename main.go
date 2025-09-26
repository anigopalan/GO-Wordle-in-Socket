package main

import (
	"bufio"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
)

// structs based on different given message types (Ex. Start, Retry, Bye, Hello, Error)
type StartMessage struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type RetryResponse struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Guesses []struct {
		Word  string `json:"word"`
		Marks []int  `json:"marks"`
	} `json:"guesses"`
}

type ByeResponse struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Flag string `json:"flag"`
}

type ErrorResponse struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// Struct representing the different states (green, yellow, gray, required letters)
type GameState struct {
	confirmedLetters map[int]rune   // position -> letter (green)
	wrongPositions   map[rune][]int // letter -> positions where it's wrong (yellow)
	excludedLetters  map[rune]bool  // letters not in word (gray)
	requiredLetters  map[rune]bool  // letters that must be in word
}

// load the wordlist to use for guesses
func loadWordList(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var words []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		word := strings.TrimSpace(scanner.Text())
		if len(word) == 5 {
			words = append(words, word)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return words, nil
}

func main() {
	var port int
	var useTLS bool
	flag.IntVar(&port, "p", 0, "Port number")
	flag.BoolVar(&useTLS, "s", false, "Use TLS")
	flag.Parse()

	args := flag.Args()
	if len(args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: client [-p port] [-s] hostname northeastern_username\n")
		os.Exit(1)
	}

	hostname := args[0]
	username := args[1]

	if port == 0 {
		if useTLS {
			port = 27994
		} else {
			port = 27993
		}
	}

	// Load the word list
	wordList, err := loadWordList("words.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading word list: %v\n", err)
		fmt.Fprintf(os.Stderr, "Please download https://4700.network/projects/project1-words.txt and save as words.txt\n")
		os.Exit(1)
	}

	serverAddr := fmt.Sprintf("%s:%d", hostname, port)

	var conn net.Conn

	if useTLS {
		conn, err = tls.Dial("tcp", serverAddr, &tls.Config{})
	} else {
		conn, err = net.Dial("tcp", serverAddr)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Connection failed: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	// send hello message
	helloMsg := fmt.Sprintf(`{"type": "hello", "northeastern_username": "%s"}`, username) + "\n"
	conn.Write([]byte(helloMsg))

	// wait for start message
	gameID := ""
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading: %v\n", err)
			os.Exit(1)
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var startMsg StartMessage
		if json.Unmarshal([]byte(line), &startMsg) == nil && startMsg.Type == "start" {
			gameID = startMsg.ID
			break
		}

		var errorMsg ErrorResponse
		if json.Unmarshal([]byte(line), &errorMsg) == nil && errorMsg.Type == "error" {
			fmt.Fprintf(os.Stderr, "Server error: %s\n", errorMsg.Message)
			os.Exit(1)
		}
	}

	// Initialize game state
	state := &GameState{
		confirmedLetters: make(map[int]rune),
		wrongPositions:   make(map[rune][]int),
		excludedLetters:  make(map[rune]bool),
		requiredLetters:  make(map[rune]bool),
	}

	tried := make(map[string]bool)

	// Try words until we find the answer
	for _, word := range wordList {
		if !tried[word] && isValidCandidate(word, state) {
			if makeGuess(conn, reader, gameID, word, state, tried) {
				return
			}
		}
	}

	fmt.Fprintf(os.Stderr, "Exhausted word list\n")
	os.Exit(1)
}

func isValidCandidate(word string, state *GameState) bool {
	if len(word) != 5 {
		return false
	}

	runes := []rune(word)

	// Check confirmed letters (green)
	for pos, letter := range state.confirmedLetters {
		if pos < len(runes) && runes[pos] != letter {
			return false
		}
	}

	// Check excluded letters (gray)
	for _, r := range runes {
		if state.excludedLetters[r] {
			return false
		}
	}

	// Check required letters (yellow) - must be present
	for letter := range state.requiredLetters {
		found := false
		for _, r := range runes {
			if r == letter {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check wrong positions (yellow) - letter can't be in these positions
	for i, r := range runes {
		if positions, exists := state.wrongPositions[r]; exists {
			for _, pos := range positions {
				if i == pos {
					return false
				}
			}
		}
	}

	return true
}

func makeGuess(conn net.Conn, reader *bufio.Reader, gameID, word string, state *GameState, tried map[string]bool) bool {
	tried[word] = true

	guessMsg := fmt.Sprintf(`{"type": "guess", "id": "%s", "word": "%s"}`, gameID, word) + "\n"
	_, err := conn.Write([]byte(guessMsg))
	if err != nil {
		return false
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return false
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Check if we won
		var byeMsg ByeResponse
		if json.Unmarshal([]byte(line), &byeMsg) == nil && byeMsg.Type == "bye" {
			fmt.Println(byeMsg.Flag)
			return true
		}

		// Process feedback
		var retryMsg RetryResponse
		if json.Unmarshal([]byte(line), &retryMsg) == nil && retryMsg.Type == "retry" {
			if len(retryMsg.Guesses) > 0 {
				lastGuess := retryMsg.Guesses[len(retryMsg.Guesses)-1]
				updateGameState(state, lastGuess.Word, lastGuess.Marks)
			}
			return false
		}

		// Invalid word or other error
		var errorMsg ErrorResponse
		if json.Unmarshal([]byte(line), &errorMsg) == nil && errorMsg.Type == "error" {
			return false
		}
	}
}

func updateGameState(state *GameState, word string, marks []int) {
	runes := []rune(word)

	for i, mark := range marks {
		if i >= len(runes) {
			continue
		}

		letter := runes[i]

		switch mark {
		case 2: // Green - correct position
			state.confirmedLetters[i] = letter
			state.requiredLetters[letter] = true
		case 1: // Yellow - wrong position
			state.wrongPositions[letter] = append(state.wrongPositions[letter], i)
			state.requiredLetters[letter] = true
		case 0: // Gray - not in word (unless it appears elsewhere with 1/2)
			if !state.requiredLetters[letter] {
				state.excludedLetters[letter] = true
			}
		}
	}
}
