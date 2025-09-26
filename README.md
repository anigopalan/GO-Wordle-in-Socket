A Go-based client that connects to a Wordle game server and automatically solves worlde using feedback from server. 

High Level Approach:
- First, establishes TCP or TLS connections to the game server
- Implements the JSON-based communication protocol (hello, start, guess, retry, bye messages)
- Maintains game state based on server feedback about letter positions and whether or not they are valid 
- Lastly, uses the responses and knowledge to filter and select the best word candidates

Guessing Strategy Used:

The client uses a constraint-based guessing strategy. 
Uses different states:
Green letters -> Track confirmed letters in correct positions
Yellow letters -> Records letters that exist in the word but are in wrong positions
Gray letters -> Maintains a list of letters not present in the target word
Required Letters -> Keeps track of letters that must appear in valid guesses (used as a shortcut)

The main strategy consists of loading the word_list then reading the 5 letter words. From there, for each potential guess, the client checks against current constraints:

Must contain all confirmed letters in their correct positions
Must include all required letters (from yellow feedback)
Cannot contain excluded letters (from gray feedback)
Cannot place letters in positions marked as wrong

From then on, the client attempts words in order from the word list until finding the solution

Challenges Faced:
Throughout this project, I faced a number of challenges. One of the first hurdles was understanding how socket programming in Go. I was relatively new to GO so learning the syntax along with the new concept of socket programming proved to be a real challenge as I was messing up syntax frequently. 

Along with that, I also struggled with incorporating a large word list efficiently. I didn’t want to paste thousands of words directly into my code, so I had to figure out how to read them from an external file and integrate them into my guessing logic.

Finally, the algroithmic part of the project was a challenge. At first I was trying to find the word without really incorporating server feedback because I thought I could brute force it but later realized that it was a foolish idea. Eventually, I updated the game state based on the server’s feedback—adding green letters to confirmedLetters and requiredLetters, updating yellow letters in wrongPositions and requiredLetters, and marking gray letters as excluded unless they appeared elsewhere as required.


Overview of Tests:

To test my Wordle client, I wrote tests to cover the most of the main parts of the program. I checked the game logic to see that it handled the rules: 
for instance, that words with excluded letters were rejected and words meeting all constraints were accepted. I also tested the function that updates the game state after each guess to ensure it correctly tracked confirmed letters, letters in the wrong positions, and letters that should be excluded. On top of that, I tested command-line argument parsing to make sure the program correctly interpreted hostnames, usernames, ports, and the TLS flag, and that it gave errors when the input was invalid. 