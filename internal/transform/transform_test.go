package transform

import (
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		// Απλά ΤΕΣΤ
		{
			name:  "Single word",
			input: "hello",
			expected: []Token{
				{identifier: 4, content: "hello"},
			},
		},

		{
			name:  "Two words",
			input: "hello world",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},

		{
			name:  "Multiple spaces",
			input: "hello     world",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},

		{
			name:     "Empty string",
			input:    "",
			expected: nil,
		},

		// Τεστ για punctuations
		{
			name:  "Single punctuation",
			input: "hello!",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: "!"},
			},
		},
		{
			name:  "Multiple punctuation",
			input: "hello!!!",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: "!!!"},
			},
		},
		{
			name:  "Different punctuation",
			input: "hello,world!",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: ","},
				{identifier: 4, content: "world"},
				{identifier: 2, content: "!"},
			},
		},
		{
			name:  "Only punctuation",
			input: ".,!?:;",
			expected: []Token{
				{identifier: 2, content: ".,!?:;"},
			},
		},

		// Τεστ για τις εντολές

		{
			name:  "Uppercase command",
			input: "(up)",
			expected: []Token{
				{identifier: 1, content: "(up)"},
			},
		},
		{
			name:  "Command with number",
			input: "(up, 3)",
			expected: []Token{
				{identifier: 1, content: "(up, 3)"},
			},
		},
		{
			name:  "Command between words",
			input: "hello (up) world",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 1, content: "(up)"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},

		// τεστ για τα μονά εισαγωγικά

		{
			name:  "Single quote",
			input: "'",
			expected: []Token{
				{identifier: 3, content: "'"},
			},
		},
		{
			name:  "Word inside single quotes",
			input: "'hello'",
			expected: []Token{
				{identifier: 3, content: "'"},
				{identifier: 4, content: "hello"},
				{identifier: 3, content: "'"},
			},
		},
		{
			name:  "Contraction",
			input: "don't",
			expected: []Token{
				{identifier: 4, content: "don"},
				{identifier: 3, content: "'"},
				{identifier: 4, content: "t"},
			},
		},

		// τεστ για ειδικές περιπτώσεις

		{
			name:  "Numbers",
			input: "123 456",
			expected: []Token{
				{identifier: 4, content: "123"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "456"},
			},
		},
		{
			name:  "Tabs and spaces",
			input: "hello\t\tworld",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},
		{
			name:  "Greek words",
			input: "Καλημέρα κόσμε",
			expected: []Token{
				{identifier: 4, content: "Καλημέρα"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "κόσμε"},
			},
		},

		// Edge cases

		{
			name:  "Leading spaces",
			input: "   hello",
			expected: []Token{
				{identifier: 0, content: " "},
				{identifier: 4, content: "hello"},
			},
		},
		{
			name:  "Trailing spaces",
			input: "hello   ",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
			},
		},
		{
			name:  "Newline",
			input: "hello\nworld",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},
		{
			name:  "Word with numbers",
			input: "hello123 world456",
			expected: []Token{
				{identifier: 4, content: "hello123"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world456"},
			},
		},
		{
			name:  "Closing parenthesis only",
			input: "hello)",
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: ")"},
			},
		},
		{
			name:  "Unclosed command",
			input: "(up",
			expected: []Token{
				{identifier: 1, content: "(up"},
			},
		},
		{
			name:  "Multiple commands",
			input: "(up) (low)",
			expected: []Token{
				{identifier: 1, content: "(up)"},
				{identifier: 0, content: " "},
				{identifier: 1, content: "(low)"},
			},
		},
		{
			name:  "Unicode word",
			input: "café",
			expected: []Token{
				{identifier: 4, content: "café"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokenize(tt.input)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Tokenize(%q) = %#v, want %#v",
					tt.input, got, tt.expected)
			}
		})
	}
}

func TestParseCommand(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedOp  int
		expectedNum int
	}{
		// Απλα τεστ για να δουμε εαν αναγνωριζει τις βασικές εντολές

		{
			name:        "Hex command",
			input:       "(hex)",
			expectedOp:  1,
			expectedNum: 1,
		},
		{
			name:        "Bin command",
			input:       "(bin)",
			expectedOp:  2,
			expectedNum: 1,
		},
		{
			name:        "Up command",
			input:       "(up)",
			expectedOp:  3,
			expectedNum: 1,
		},
		{
			name:        "Low command",
			input:       "(low)",
			expectedOp:  4,
			expectedNum: 1,
		},
		{
			name:        "Cap command",
			input:       "(cap)",
			expectedOp:  5,
			expectedNum: 1,
		},

		// τεστ για να δουμε εαν ανγνωριζει την εντολη και το ποσες φορες πρέπει να εκτελεστεί

		{
			name:        "Up three words",
			input:       "(up, 3)",
			expectedOp:  3,
			expectedNum: 3,
		},
		{
			name:        "Hex two words",
			input:       "(hex, 2)",
			expectedOp:  1,
			expectedNum: 2,
		},
		{
			name:        "Bin five words",
			input:       "(bin, 5)",
			expectedOp:  2,
			expectedNum: 5,
		},
		{
			name:        "Spaces around arguments",
			input:       "(  up  ,  4  )",
			expectedOp:  3,
			expectedNum: 4,
		},
		{
			name:        "Large number",
			input:       "(up, 1000)",
			expectedOp:  3,
			expectedNum: 1000,
		},

		// τεστ για λάθος εντολές

		{
			name:        "Unknown command",
			input:       "(unknown)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Empty command",
			input:       "()",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Invalid command name",
			input:       "(uppercase)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Uppercase command",
			input:       "(UP)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Empty input",
			input:       "",
			expectedOp:  0,
			expectedNum: 0,
		},

		// τεστ για λάθος αριθμούς

		{
			name:        "Zero words",
			input:       "(up, 0)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Negative words",
			input:       "(up, -3)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Letters instead of number",
			input:       "(up, abc)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Decimal number",
			input:       "(up, 2.5)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Empty number",
			input:       "(up, )",
			expectedOp:  0,
			expectedNum: 0,
		},

		// τεστ για λάθος σύνταξη

		{
			name:        "Too many arguments",
			input:       "(up, 2, 3)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Missing opening parenthesis",
			input:       "up)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Missing closing parenthesis",
			input:       "(up",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Missing comma",
			input:       "(up 3)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Only comma",
			input:       "(,)",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Extra opening parenthesis",
			input:       "((up))",
			expectedOp:  0,
			expectedNum: 0,
		},
		{
			name:        "Extra closing parenthesis",
			input:       "(up))",
			expectedOp:  0,
			expectedNum: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotOp, gotNum := ParseCommand(tt.input)

			if gotOp != tt.expectedOp || gotNum != tt.expectedNum {
				t.Errorf(
					"ParseCommand(%q) = (%d, %d), want (%d, %d)",
					tt.input,
					gotOp,
					gotNum,
					tt.expectedOp,
					tt.expectedNum,
				)
			}
		})
	}
}

func TestExecuteCommand(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "Uppercase command",
			input: "hello (up)",
			expected: []Token{
				{4, "HELLO"},
			},
		},
		{
			name:  "Lowercase command",
			input: "HELLO (low)",
			expected: []Token{
				{4, "hello"},
			},
		},
		{
			name:  "Capitalize command",
			input: "hELLO (cap)",
			expected: []Token{
				{4, "Hello"},
			},
		},
		{
			name:  "Hex command",
			input: "1E (hex)",
			expected: []Token{
				{4, "30"},
			},
		},
		{
			name:  "Binary command",
			input: "1010 (bin)",
			expected: []Token{
				{4, "10"},
			},
		},
		{
			name:  "Uppercase two words",
			input: "hello world (up, 2)",
			expected: []Token{
				{4, "HELLO"},
				{0, " "},
				{4, "WORLD"},
			},
		},
		{
			name:  "Uppercase last three words",
			input: "one two three (up, 3)",
			expected: []Token{
				{4, "ONE"},
				{0, " "},
				{4, "TWO"},
				{0, " "},
				{4, "THREE"},
			},
		},
		{
			name:  "Convert only last two words",
			input: "HELLO WORLD EXAMPLE (low, 2)",
			expected: []Token{
				{4, "HELLO"},
				{0, " "},
				{4, "world"},
				{0, " "},
				{4, "example"},
			},
		},
		{
			name:  "Command with punctuation",
			input: "hello, world! (up, 2)",
			expected: []Token{
				{4, "HELLO"},
				{2, ","},
				{0, " "},
				{4, "WORLD"},
				{2, "!"},
			},
		},
		{
			name:  "Remove command and preceding space",
			input: "hello (up)",
			expected: []Token{
				{4, "HELLO"},
			},
		},
		{
			name:  "Multiple commands",
			input: "hello (up) WORLD (low)",
			expected: []Token{
				{4, "HELLO"},
				{0, " "},
				{4, "world"},
			},
		},
		{
			name:  "Invalid command",
			input: "hello (unknown)",
			expected: []Token{
				{4, "hello"},
				{0, " "},
				{1, "(unknown)"},
			},
		},
		{
			name:  "Invalid hexadecimal number",
			input: "hello (hex)",
			expected: []Token{
				{4, "hello"},
			},
		},
		{
			name:  "Fewer words than requested",
			input: "hello (up, 3)",
			expected: []Token{
				{4, "hello"},
				{0, " "},
				{1, "(up, 3)"},
			},
		},
		{
			name:     "Empty input",
			input:    "",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := Tokenize(tt.input)
			got := ExecuteCommand(tokens)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf(
					"ExecuteCommand(%q) = %#v, want %#v",
					tt.input,
					got,
					tt.expected,
				)
			}
		})
	}
}

func TestSingleQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    []Token
		expected []Token
	}{
		{
			name: "Opening quote removes following space",
			input: []Token{
				{identifier: 3, content: "'"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "hello"},
			},
			expected: []Token{
				{identifier: 3, content: "'"},
				{identifier: 4, content: "hello"},
			},
		},
		{
			name: "Closing quote removes preceding space",
			input: []Token{
				{identifier: 3, content: "'"},
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 3, content: "'"},
			},
			expected: []Token{
				{identifier: 3, content: "'"},
				{identifier: 4, content: "hello"},
				{identifier: 3, content: "'"},
			},
		},
		{
			name: "Contraction remains unchanged",
			input: []Token{
				{identifier: 4, content: "don"},
				{identifier: 3, content: "'"},
				{identifier: 4, content: "t"},
			},
			expected: []Token{
				{identifier: 4, content: "don"},
				{identifier: 3, content: "'"},
				{identifier: 4, content: "t"},
			},
		},
		{
			name: "Multiple spaces after opening quote",
			input: []Token{
				{identifier: 3, content: "'"},
				{identifier: 0, content: " "},
				{identifier: 0, content: " "},
				{identifier: 4, content: "hello"},
			},
			expected: []Token{
				{identifier: 3, content: "'"},
				{identifier: 4, content: "hello"},
			},
		},
		{
			name: "Multiple spaces before closing quote",
			input: []Token{
				{identifier: 3, content: "'"},
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 0, content: " "},
				{identifier: 3, content: "'"},
			},
			expected: []Token{
				{identifier: 3, content: "'"},
				{identifier: 4, content: "hello"},
				{identifier: 3, content: "'"},
			},
		},
		{
			name: "Unclosed opening quote",
			input: []Token{
				{identifier: 3, content: "'"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
			expected: []Token{
				{identifier: 3, content: "'"},
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},
		{
			name: "Two consecutive quotes",
			input: []Token{
				{identifier: 3, content: "'"},
				{identifier: 3, content: "'"},
			},
			expected: []Token{
				{identifier: 3, content: "'"},
				{identifier: 3, content: "'"},
			},
		},
		{
			name:     "Nil input",
			input:    nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SingleQuotes(tt.input)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf(
					"SingleQuotes() = %#v, want %#v",
					got,
					tt.expected,
				)
			}
		})
	}
}

func TestPunctuation(t *testing.T) {
	tests := []struct {
		name     string
		input    []Token
		expected []Token
	}{
		{
			name: "Remove space before punctuation",
			input: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 2, content: "!"},
			},
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: "!"},
			},
		},
		{
			name: "Add space after punctuation",
			input: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: ","},
				{identifier: 4, content: "world"},
			},
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: ","},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},
		{
			name: "Remove space and add space around punctuation",
			input: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 2, content: ","},
				{identifier: 4, content: "world"},
			},
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: ","},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},
		{
			name: "Multiple punctuation marks",
			input: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: "!!!"},
				{identifier: 4, content: "world"},
			},
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: "!!!"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},
		{
			name: "Punctuation at the beginning",
			input: []Token{
				{identifier: 2, content: "!"},
				{identifier: 4, content: "hello"},
			},
			expected: []Token{
				{identifier: 2, content: "!"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "hello"},
			},
		},
		{
			name: "Punctuation at the end",
			input: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: "."},
			},
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: "."},
			},
		},
		{
			name: "Multiple spaces before punctuation",
			input: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 0, content: " "},
				{identifier: 2, content: "!"},
			},
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 2, content: "!"},
			},
		},
		{
			name: "Multiple words and punctuation",
			input: []Token{
				{identifier: 4, content: "Hello"},
				{identifier: 2, content: ","},
				{identifier: 4, content: "how"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "are"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "you"},
				{identifier: 0, content: " "},
				{identifier: 2, content: "?"},
			},
			expected: []Token{
				{identifier: 4, content: "Hello"},
				{identifier: 2, content: ","},
				{identifier: 0, content: " "},
				{identifier: 4, content: "how"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "are"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "you"},
				{identifier: 2, content: "?"},
			},
		},
		{
			name: "No punctuation",
			input: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
			expected: []Token{
				{identifier: 4, content: "hello"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "world"},
			},
		},
		{
			name:     "Empty input",
			input:    []Token{},
			expected: []Token{},
		},
		{
			name:     "Nil input",
			input:    nil,
			expected: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := Punctuation(test.input)

			if !reflect.DeepEqual(result, test.expected) {
				t.Errorf(
					"Punctuation() = %v, want %v",
					result,
					test.expected,
				)
			}
		})
	}
}

func TestArticleChange(t *testing.T) {
	tests := []struct {
		name     string
		input    []Token
		expected []Token
	}{
		{
			name: "A before word starting with a",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
			},
		},
		{
			name: "A before word starting with e",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "elephant"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "elephant"},
			},
		},
		{
			name: "A before word starting with i",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "island"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "island"},
			},
		},
		{
			name: "A before word starting with o",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "orange"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "orange"},
			},
		},
		{
			name: "A before word starting with u",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "umbrella"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "umbrella"},
			},
		},
		{
			name: "A before word starting with h",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "house"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "house"},
			},
		},
		{
			name: "Uppercase A before vowel",
			input: []Token{
				{identifier: 4, content: "A"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
			},
			expected: []Token{
				{identifier: 4, content: "An"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
			},
		},
		{
			name: "A before consonant remains unchanged",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "banana"},
			},
			expected: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "banana"},
			},
		},
		{
			name: "Uppercase A before consonant remains unchanged",
			input: []Token{
				{identifier: 4, content: "A"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "book"},
			},
			expected: []Token{
				{identifier: 4, content: "A"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "book"},
			},
		},
		{
			name: "Skip spaces before next word",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
			},
		},
		{
			name: "Skip single quote before next word",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 3, content: "'"},
				{identifier: 4, content: "apple"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 3, content: "'"},
				{identifier: 4, content: "apple"},
			},
		},
		{
			name: "Punctuation stops the search",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 2, content: ","},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
			},
			expected: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 2, content: ","},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
			},
		},
		{
			name: "Punctuation after next word",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
				{identifier: 2, content: "!"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
				{identifier: 2, content: "!"},
			},
		},
		{
			name: "A without following word",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
			},
			expected: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
			},
		},
		{
			name: "Greek word remains unchanged",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "ελληνικά"},
			},
			expected: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "ελληνικά"},
			},
		},
		{
			name: "Multiple articles",
			input: []Token{
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "and"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "book"},
			},
			expected: []Token{
				{identifier: 4, content: "an"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "apple"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "and"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "a"},
				{identifier: 0, content: " "},
				{identifier: 4, content: "book"},
			},
		},
		{
			name:     "Empty input",
			input:    []Token{},
			expected: []Token{},
		},
		{
			name:     "Nil input",
			input:    nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ArticleChange(tt.input)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf(
					"ArticleChange() = %#v, want %#v",
					got,
					tt.expected,
				)
			}
		})
	}
}

//INTEGRATION TESTS PROCESS

func TestProcess(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Simple text",
			input:    "hello world",
			expected: "hello world",
		},
		{
			name:     "Multiple spaces",
			input:    "hello     world",
			expected: "hello world",
		},
		{
			name:     "Uppercase command",
			input:    "hello (up)",
			expected: "HELLO",
		},
		{
			name:     "Lowercase command",
			input:    "HELLO (low)",
			expected: "hello",
		},
		{
			name:     "Capitalize command",
			input:    "hELLO (cap)",
			expected: "Hello",
		},
		{
			name:     "Hexadecimal conversion",
			input:    "1E (hex)",
			expected: "30",
		},
		{
			name:     "Binary conversion",
			input:    "10 (bin)",
			expected: "2",
		},
		{
			name:     "Uppercase two words",
			input:    "hello world (up, 2)",
			expected: "HELLO WORLD",
		},
		{
			name:     "Punctuation correction",
			input:    "hello ,world!",
			expected: "hello, world!",
		},
		{
			name:     "Single quotes correction",
			input:    "' hello world '",
			expected: "'hello world'",
		},
		{
			name:     "Article change",
			input:    "a apple",
			expected: "an apple",
		},
		{
			name:     "Combined transformations",
			input:    "a apple (up)",
			expected: "an APPLE",
		},
		{
			name:     "Empty line",
			input:    "",
			expected: "",
		},
		{
			name:     "Whitespace line",
			input:    " ",
			expected: " ",
		},
		{
			name:     "Multiple commands on the same sentence",
			input:    "one TWO three (up, 3) FOUR FIVE (low, 2)",
			expected: "ONE TWO THREE four five",
		},
		{
			name:     "Repeated commands on the same word",
			input:    "hello world (up, 2) (low, 1)",
			expected: "HELLO world",
		},
		{
			name:     "Uppercase command before punctuation",
			input:    "hello world (up, 2)!",
			expected: "HELLO WORLD!",
		},
		{
			name:     "Multiple punctuation groups",
			input:    "hello,world...again?yes!",
			expected: "hello, world... again? yes!",
		},
		{
			name:     "Hex and binary with punctuation",
			input:    "1E (hex), 101 (bin)!",
			expected: "30, 5!",
		},
		{
			name:     "Capitalize followed by article change",
			input:    "a elephant (cap)",
			expected: "an Elephant",
		},
		{
			name:     "Uppercase followed by article change",
			input:    "a apple (up, 2)",
			expected: "An APPLE",
		},
		{
			name:     "Multiple article changes",
			input:    "a apple and a orange and a banana",
			expected: "an apple and an orange and a banana",
		},
		{
			name:     "Contraction with uppercase command",
			input:    "don't stop (up)",
			expected: "don't STOP",
		},
		{
			name:     "Quotes with punctuation",
			input:    "' hello,world ! '",
			expected: "'hello, world!'",
		},
		{
			name:     "Command inside quotes",
			input:    "'hello world (up)'",
			expected: "'hello WORLD'",
		},
		{
			name:     "Invalid command remains unchanged",
			input:    "hello (unknown)",
			expected: "hello (unknown)",
		},
		{
			name:     "Multiple spaces before command",
			input:    "hello     world     (up, 2)",
			expected: "HELLO WORLD",
		},
		{
			name:     "Complex sentence with multiple transformations",
			input:    "a apple, hello WORLD (up, 2)!",
			expected: "an apple, HELLO WORLD!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Process(tt.input)

			if got != tt.expected {
				t.Errorf(
					"Process(%q) = %q, want %q",
					tt.input,
					got,
					tt.expected,
				)
			}
		})
	}
}

//Τεστ Βοηθητικών Συναρτήσεων

func TestHexToDec(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Simple hex", "1E", "30"},
		{"Lowercase hex", "ff", "255"},
		{"Uppercase hex", "ABC", "2748"},
		{"Zero", "0", "0"},
		{"Invalid hex", "hello", "hello"},
		{"Empty string", "", ""},
		{"Negative hex", "-A", "-10"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HexToDec(tt.input)

			if got != tt.expected {
				t.Errorf("HexToDec(%q) = %q, want %q",
					tt.input, got, tt.expected)
			}
		})
	}
}

func TestBinToDec(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Simple binary", "10", "2"},
		{"Binary eight", "1000", "8"},
		{"Binary fifteen", "1111", "15"},
		{"Zero", "0", "0"},
		{"Invalid binary", "102", "102"},
		{"Letters", "hello", "hello"},
		{"Empty string", "", ""},
		{"Negative binary", "-10", "-2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BinToDec(tt.input)

			if got != tt.expected {
				t.Errorf("BinToDec(%q) = %q, want %q",
					tt.input, got, tt.expected)
			}
		})
	}
}

func TestToUpperWord(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Lowercase word", "hello", "HELLO"},
		{"Mixed case", "HeLLo", "HELLO"},
		{"Already uppercase", "HELLO", "HELLO"},
		{"Empty string", "", ""},
		{"Greek word", "καλημέρα", "ΚΑΛΗΜΈΡΑ"},
		{"Number", "123", "123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToUpperWord(tt.input)

			if got != tt.expected {
				t.Errorf("ToUpperWord(%q) = %q, want %q",
					tt.input, got, tt.expected)
			}
		})
	}
}

func TestToLowerWord(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Uppercase word", "HELLO", "hello"},
		{"Mixed case", "HeLLo", "hello"},
		{"Already lowercase", "hello", "hello"},
		{"Empty string", "", ""},
		{"Greek word", "ΚΑΛΗΜΈΡΑ", "καλημέρα"},
		{"Number", "123", "123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToLowerWord(tt.input)

			if got != tt.expected {
				t.Errorf("ToLowerWord(%q) = %q, want %q",
					tt.input, got, tt.expected)
			}
		})
	}
}

func TestCapitalizeWord(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Lowercase word", "hello", "Hello"},
		{"Uppercase word", "HELLO", "Hello"},
		{"Mixed case", "hELLo", "Hello"},
		{"Single letter", "a", "A"},
		{"Empty string", "", ""},
		{"Greek word", "καλημέρα", "Καλημέρα"},
		{"Number", "123", "123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CapitalizeWord(tt.input)

			if got != tt.expected {
				t.Errorf("CapitalizeWord(%q) = %q, want %q",
					tt.input, got, tt.expected)
			}
		})
	}
}
