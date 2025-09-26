package main

import (
	"errors"
	"fmt"
	"testing"
)

//Test the current Game State

// TestIsValidCandidate checks that the function isValidCandidate correctly determines if a word is valid given the current game state:

func TestIsValidCandidate(t *testing.T) {
	state := &GameState{
		confirmedLetters: map[int]rune{0: 's'},
		wrongPositions:   map[rune][]int{'t': {1}},
		excludedLetters:  map[rune]bool{'a': true},
		requiredLetters:  map[rune]bool{'e': true},
	}
	// "spend" is valid because it satisfies all conditions, likewise in the following case, "stand" is invalid because it contains the excluded letter 'a'
	if !isValidCandidate("spend", state) {
		t.Errorf("Expected 'spend' to be valid")
	}

	if isValidCandidate("stand", state) {
		t.Errorf("Expected 'stand' to be invalid due to excluded letter 'a'")
	}
}

// TestUpdateGameState checks that updateGameState correctly updates the game state based on server responses.

func TestUpdateGameState(t *testing.T) {
	state := &GameState{
		confirmedLetters: make(map[int]rune),
		wrongPositions:   make(map[rune][]int),
		excludedLetters:  make(map[rune]bool),
		requiredLetters:  make(map[rune]bool),
	}

	word := "steam"
	marks := []int{2, 0, 2, 2, 0} // example response
	updateGameState(state, word, marks)

	if state.confirmedLetters[0] != 's' {
		t.Errorf("Expected position 0 to be 's'")
	}

	if !state.excludedLetters['t'] {
		t.Errorf("Expected 't' to be excluded")
	}

	if state.confirmedLetters[2] != 'e' || state.confirmedLetters[3] != 'a' {
		t.Errorf("Expected positions 2 and 3 to be 'e' and 'a'")
	}
}

//Checking Argument Parsing:

// parseArgs is a helper function that looks at parsing command-line arguments for hostname, username, port number, and TLS flag.
func parseArgs(args []string) (hostname string, username string, port int, useTLS bool, err error) {
	port = 0
	useTLS = false

	// very simple manual parsing for testing
	i := 0
	for i < len(args) {
		switch args[i] {
		case "-p":
			i++
			if i >= len(args) {
				return "", "", 0, false, errors.New("missing port after -p")
			}
			fmt.Sscanf(args[i], "%d", &port)
		case "-s":
			useTLS = true
		default:
			if hostname == "" {
				hostname = args[i]
			} else if username == "" {
				username = args[i]
			} else {
				return "", "", 0, false, errors.New("too many arguments")
			}
		}
		i++
	}

	if hostname == "" || username == "" {
		return "", "", 0, false, errors.New("missing hostname or username")
	}

	// default ports given
	if port == 0 {
		if useTLS {
			port = 27994
		} else {
			port = 27993
		}
	}

	return hostname, username, port, useTLS, nil
}

// TestParseArgs tests valid and invalid command-line argument attempts
func TestParseArgs(t *testing.T) {
	tests := []struct {
		args      []string
		wantHost  string
		wantUser  string
		wantPort  int
		wantTLS   bool
		wantError bool
	}{
		{[]string{"example.com", "alice"}, "example.com", "alice", 27993, false, false},
		{[]string{"-s", "example.com", "alice"}, "example.com", "alice", 27994, true, false},
		{[]string{"-p", "1234", "example.com", "alice"}, "example.com", "alice", 1234, false, false},
		{[]string{"-p", "1234", "-s", "example.com", "alice"}, "example.com", "alice", 1234, true, false},
		{[]string{"-p"}, "", "", 0, false, true},          // missing port value (Invalid Argument)
		{[]string{"example.com"}, "", "", 0, false, true}, // missing username (Invalid Argument)
	}

	for _, tt := range tests {
		host, user, port, tls, err := parseArgs(tt.args)
		if (err != nil) != tt.wantError {
			t.Errorf("parseArgs(%v) error = %v, wantError %v", tt.args, err, tt.wantError)
		}
		if host != tt.wantHost {
			t.Errorf("parseArgs(%v) host = %s, want %s", tt.args, host, tt.wantHost)
		}
		if user != tt.wantUser {
			t.Errorf("parseArgs(%v) user = %s, want %s", tt.args, user, tt.wantUser)
		}
		if port != tt.wantPort {
			t.Errorf("parseArgs(%v) port = %d, want %d", tt.args, port, tt.wantPort)
		}
		if tls != tt.wantTLS {
			t.Errorf("parseArgs(%v) TLS = %v, want %v", tt.args, tls, tt.wantTLS)
		}
	}
}
