package transform

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Δημιουργω την Δομη Δεδομενων Τοκεν στην οποία θα αποθηκεύω το κάθε τοκεν και το identifier θα είναι ανάλογα εαν ειναι λεξη ή κενο ή punctuation
// 0: κενό
// 1: εντολή
// 2: σημείο στίξης
// 3: μονο εισαγωγικό
// 4: λέξη
type Token struct {
	identifier int
	content    string
}

func Tokenize(line string) []Token {

	//πινακας αποθηκευσης τοκενς
	var tokens []Token
	//πινακας με runes του string
	runesLine := []rune(line)
	size := len(runesLine)
	for i := 0; i < size; i++ {
		r := runesLine[i]
		switch {

		//πρωτη περίπτωση να είναι κενό
		case unicode.IsSpace(r):
			//Ξεκινάει απο το 1ο κενό και ελέγχει εαν έχει πολλα συνεχόμενα κενά και απλά δεν τ κρατάει και αποθηκεύει μόνο το ενα
			for i < size && unicode.IsSpace(runesLine[i]) {
				i++
			}
			tokens = append(tokens, Token{identifier: 0, content: " "})
			i--

		// Δεύτερη περίπτωση: πιθανή εντολή
		case r == '(':
			start := i
			end := i + 1

			// Ψάχνουμε για ')' ή για νέα '('
			for end < size &&
				runesLine[end] != ')' &&
				runesLine[end] != '(' {
				end++
			}

			if end < size && runesLine[end] == ')' {
				// Βρέθηκε κλείσιμο πριν από νέα ανοιχτή παρένθεση
				i = end + 1

				tokens = append(tokens, Token{
					identifier: 1,
					content:    string(runesLine[start:i]),
				})

				i--
			} else {
				// Δεν βρέθηκε κλείσιμο ή βρέθηκε νέα '('
				// Η τρέχουσα παρένθεση είναι απλό κείμενο
				tokens = append(tokens, Token{
					identifier: 2,
					content:    "(",
				})
			}

		//Τρίτη περίπτωση να είναι σημείο στίξης
		case strings.ContainsRune(".,!?:;", r):
			//ξεκινάει απο το γράμμα και εαν  βρει σημειο στιξης παει στο επόμενο
			start := i
			for i < size && strings.ContainsRune(".,!?:;", runesLine[i]) {
				i++
			}
			tokens = append(tokens, Token{identifier: 2, content: string(runesLine[start:i])})
			i--

		// Αναγνώριση δεξιάς παρένθεσης
		case r == ')':
			tokens = append(tokens, Token{
				identifier: 2,
				content:    ")",
			})

		//Τέταρτη περίπτωση να είναι μονό εισαγωγικό
		case r == '\'':
			tokens = append(tokens, Token{identifier: 3, content: "'"})

		//Πέμπτη περίπτωση να είναι λέξη
		default:
			start := i
			//ξεκινάει απο το γράμμα και εαν  γραμμα η αριθμό παει στο επόμενο
			for i < size && !unicode.IsSpace(runesLine[i]) && !strings.ContainsRune(".,!?:;'()", runesLine[i]) {
				i++
			}
			tokens = append(tokens, Token{identifier: 4, content: string(runesLine[start:i])})
			i--
		}

	}
	return tokens
}

func Process(line string) string {
	tokens := Tokenize(line)
	tokens = ExecuteCommand(tokens)
	tokens = Punctuation(tokens)
	tokens = SingleQuotes(tokens)
	tokens = ArticleChange(tokens)
	// Στο τέλος, ενώνουμε όλα τα τροποποιημένα tokens
	var result strings.Builder
	for _, tok := range tokens {
		result.WriteString(tok.content)
	}

	return result.String()

}

// Συνάρτηση που εκτελεί την εντολή
func ExecuteCommand(tokens []Token) []Token {
	var newComm int
	var num int
	for i := 0; i < len(tokens); i++ {
		//ΕΛΕγχος εαν είναι εντολη
		if tokens[i].identifier == 1 {
			newComm, num = ParseCommand(tokens[i].content)
			//Aπο την ParseCommand εαν έχουμε δώσει λάθος εντολή τοτε θα επιστρέψει 0 οποτε εαν εχει λάθος εντολή δεν κάνουμε τπτ
			if newComm == 0 {
				continue
			}
			//μεταβλητη που δηλώνουμε ποσες Λεξεις εχουν αλλαχθεί
			wordsChanged := 0
			if num <= i {
				for j := i - 1; j >= 0 && wordsChanged < num; j-- {
					/*Ελεγχει εαν το προηγούμενο token ειναι Λεξη ώστε νε ελεγθει αρα αφου γινει σε αυτο καποια αλλαγη τοτε αυξανει το
					των λέξεων που έχουν ελεγθει και αυτο γίνεται μεχρι να αλλαχθούν όσες λέξεις λεει η εντολή*/
					if tokens[j].identifier == 4 {
						switch newComm {
						case 1:
							{
								tokens[j].content = HexToDec(tokens[j].content)
							}
						case 2:
							{
								tokens[j].content = BinToDec(tokens[j].content)
							}
						case 3:
							{
								tokens[j].content = ToUpperWord(tokens[j].content)
							}
						case 4:
							{
								tokens[j].content = ToLowerWord(tokens[j].content)
							}
						case 5:
							{
								tokens[j].content = CapitalizeWord(tokens[j].content)
							}
						}
						wordsChanged++
					}
				}

				// Διαγράφουμε την εντολή από τα tokens
				tokens = slices.Delete(tokens, i, i+1)
				i-- // Μειώνουμε το i κατά 1 επειδή διαγράψαμε στοιχείο

				// Αν ακριβώς πριν την εντολή υπήρχε κενό (identifier == 0), το αφαιρούμε
				// για να μην μείνει διπλό κενό (π.χ. "word (up) ." -> "WORD .")
				if i >= 0 && tokens[i].identifier == 0 {
					tokens = slices.Delete(tokens, i, i+1)
					i--
				}
			} else {
				fmt.Println("Warning More arguments in Command than Words!")
			}
		}
	}
	return tokens
}

// Συνάρτηση που κάνει τα απλά εισαγωγικά
func SingleQuotes(tokens []Token) []Token {
	isOpen := false // Κρατάει αν περιμένουμε το κλείσιμο ενός εισαγωγικού

	for i := 0; i < len(tokens); i++ {
		if tokens[i].identifier != 3 {
			continue
		}

		// 1. Έλεγχος αν είναι απόστροφος μέσα σε λέξη (π.χ'. dont, it's)
		isContraction := i > 0 && i+1 < len(tokens) &&
			tokens[i-1].identifier == 4 && tokens[i+1].identifier == 4

		if isContraction {
			continue // Δεν το πειράζουμε και δεν αλλάζουμε το isOpen
		}

		// 2. Αν είναι εισαγωγικό ΑΝΟΙΓΜΑΤΟΣ
		if !isOpen {
			isOpen = true
			// Διαγράφουμε τυχόν κενά αμέσως ΜΕΤΑ το εισαγωγικό
			for i+1 < len(tokens) && tokens[i+1].identifier == 0 {
				tokens = slices.Delete(tokens, i+1, i+2)
			}
		} else {
			// 3. Αν είναι εισαγωγικό ΚΛΕΙΣΙΜΑΤΟΣ
			isOpen = false
			// Διαγράφουμε τυχόν κενά αμέσως ΠΡΙΝ το εισαγωγικό
			for i > 0 && tokens[i-1].identifier == 0 {
				tokens = slices.Delete(tokens, i-1, i)
				i-- // Μειώνουμε το i γιατί διαγράψαμε στοιχείο αριστερά του
			}
		}
	}

	return tokens
}

// Συνάρτηση που εννοποιεί τα σημεία στίξης
func Punctuation(tokens []Token) []Token {
	//Διόρθωση κενο και σημείο στίξης
	for i := 0; i < len(tokens); i++ {

		// Εντοπίζουμε το σημείο στίξης (identifier == 2)
		if tokens[i].identifier == 2 && strings.ContainsAny(tokens[i].content, ".,!?:;") {
			// 1. Αν μετά το σημείο στίξης υπάρχει λέξη (4), προσθέτουμε κενό ανάμεσά τους
			if i+1 < len(tokens) && tokens[i+1].identifier == 4 {
				tokens = slices.Insert(tokens, i+1, Token{identifier: 0, content: " "})
			}

			// 2. Αν πριν το σημείο στίξης υπάρχουν κενά, τα διαγράφουμε
			//Κανονικά δεν χρειάζεται for γιατι η Tokenize() απαλείφει τα κενα
			for i > 0 && tokens[i-1].identifier == 0 {
				tokens = slices.Delete(tokens, i-1, i)
				i-- // Μειώνουμε το i επειδή διαγράφηκε στοιχείο αριστερά
			}
		}
	}
	return tokens
}

// Συνάρτηση που αλλάζει το a σε an οταν ξεκινάει η λέξη απο φωνήεν
func ArticleChange(tokens []Token) []Token {
	for i := 0; i < len(tokens); i++ {
		// 1. Ελέγχουμε και για "a" και για "A"
		if tokens[i].identifier == 4 && (tokens[i].content == "a" || tokens[i].content == "A") {

			// 2. Ψάχνουμε προς τα εμπρός προσπερνώντας κενά (0) και εισαγωγικά (3)
			for j := i + 1; j < len(tokens); j++ {
				if tokens[j].identifier == 2 {
					break // Αν υπάρχει σημείο στίξης ενδιάμεσα, σταματάμε
				}
				if tokens[j].identifier == 4 {
					runes := []rune(strings.ToLower(tokens[j].content))
					if len(runes) > 0 && strings.ContainsRune("aeiouh", runes[0]) {
						if tokens[i].content == "a" {
							tokens[i].content = "an"
						} else {
							tokens[i].content = "An"
						}
					}
					break // Βρήκαμε την επόμενη λέξη, σταματάμε
				}
			}
		}
	}
	return tokens
}

//ΒΟΗΘΗΤΙΚΕΣ ΣΥΝΑΡΤΗΣΕΙΣ

// Συνάρτηση που απομωνόνει την εντολή και το αριθμό που θα εκτελεστεί
func ParseCommand(comm string) (int, int) {
	var CommCode int
	var NumOfWords int

	// Ελέγχω αν υπάρχουν και οι δύο παρενθέσεις
	if len(comm) < 2 || comm[0] != '(' || comm[len(comm)-1] != ')' {
		return 0, 0
	}
	//βγαζω αρχικα απο το string τις παρενθεσεις
	operation := strings.TrimPrefix(comm, "(")
	operation = strings.TrimSuffix(operation, ")")
	//Χωρίζω με βάση το κομμα την εντολη σε δυο κομμάτια
	parts := strings.Split(operation, ",")
	//Ελεγχος εαν η εντολή έχει 2 ορισματα ειναι έγκυρη ή όχι
	if len(parts) > 2 {
		return 0, 0
	}

	// 3. Αντιστοιχίζω το όνομα της εντολής σε κωδικό (CommCode)
	parts[0] = strings.TrimSpace(parts[0])
	switch parts[0] {
	case "hex":
		CommCode = 1
	case "bin":
		CommCode = 2
	case "up":
		CommCode = 3
	case "low":
		CommCode = 4
	case "cap":
		CommCode = 5
	default:
		return 0, 0 // Δεν αναγνωρίστηκε εντολή
	}

	// 4. Παίρνω τον αριθμό λέξεων (NumOfWords) με strconv.Atoi
	if len(parts) == 2 {
		parts[1] = strings.TrimSpace(parts[1])
		n, err := strconv.Atoi(parts[1])
		if err != nil || n <= 0 {
			return 0, 0 // Αν μετά το κόμμα δεν υπάρχει θετικός αριθμός
		}
		NumOfWords = n
	} else {
		NumOfWords = 1
	}

	return CommCode, NumOfWords

}

// 1. HexToDec: Μετατρέπει δεκαεξαδικό string σε δεκαδικό (π.χ. "1E" -> "30")
func HexToDec(word string) string {
	val, err := strconv.ParseInt(word, 16, 64)
	if err != nil {
		return word // Αν δεν είναι έγκυρος hex αριθμός, επιστρέφει τη λέξη όπως είναι
	}
	return strconv.FormatInt(val, 10)
}

// 2. BinToDec: Μετατρέπει δυαδικό string σε δεκαδικό (π.χ. "10" -> "2")
func BinToDec(word string) string {
	val, err := strconv.ParseInt(word, 2, 64)
	if err != nil {
		return word // Αν δεν είναι έγκυρος δυαδικός αριθμός, επιστρέφει τη λέξη όπως είναι
	}
	return strconv.FormatInt(val, 10)
}

// 3. ToUpperWord: Μετατρέπει όλη τη λέξη σε ΚΕΦΑΛΑΙΑ (π.χ. "go" -> "GO")
func ToUpperWord(word string) string {
	return strings.ToUpper(word)
}

// 4. ToLowerWord: Μετατρέπει όλη τη λέξη σε πεζά (π.χ. "SHOUTING" -> "shouting")
func ToLowerWord(word string) string {
	return strings.ToLower(word)
}

// 5. CapitalizeWord: Μετατρέπει το 1ο γράμμα σε κεφαλαίο και τα υπόλοιπα σε πεζά (π.χ. "bRiDgE" -> "Bridge")
func CapitalizeWord(word string) string {
	runes := []rune(word)
	if len(runes) == 0 {
		return word
	}
	first := strings.ToUpper(string(runes[0]))
	rest := strings.ToLower(string(runes[1:]))
	return first + rest
}
