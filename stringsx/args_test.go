// LLM usage: generated with deepseek-v4-pro and modifed manually.
package stringsx

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestSplitArgs_SimpleTokens(t *testing.T) {
	result, err := SplitArgs("a b c")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("got %v, want %v", result, want)
	}
}

func TestSplitArgs_SingleQuotedToken(t *testing.T) {
	result, err := SplitArgs("'hello world'")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"hello world"}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("got %v, want %v", result, want)
	}
}

func TestSplitArgs_DoubleQuotedEscapes(t *testing.T) {
	// Test various double-quote escape sequences.
	result, err := SplitArgs(`"\0\a\b\t\n\v\f\r\e\N\_\L\P"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"\x00\a\b\t\n\v\f\r\x1b\u0085\u00a0\u2028\u2029"}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("got %#v, want %#v", result, want)
	}
}

func TestSplitArgs_DoubleQuotedHexEscapes(t *testing.T) {
	// Test \x, \u, \U hex escapes with mixed-case digits.
	result, err := SplitArgs(`"\x4a\u00Ab\U000000aB"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"J\u00ab\u00ab"}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("got %#v, want %#v", result, want)
	}
}

func TestSplitArgs_DoubleQuotedLiteralEscapes(t *testing.T) {
	// Characters that escape to themselves: \" \\ \/ \ (escaped space).
	result, err := SplitArgs(`"\"\\\/\ "`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{`"\/ `}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("got %#v, want %#v", result, want)
	}
}

func TestSplitArgs_MixedQuotedAndUnquoted(t *testing.T) {
	result, err := SplitArgs("a 'b c' d")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"a", "b c", "d"}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("got %v, want %v", result, want)
	}
}

func TestSplitArgs_EscapedSingleQuote(t *testing.T) {
	// Two adjacent single quotes inside single quotes = one literal single quote.
	result, err := SplitArgs("'it''s'")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"it's"}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("got %v, want %v", result, want)
	}
}

func TestSplitArgs_EmptyInput(t *testing.T) {
	result, err := SplitArgs("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("got %v, want empty slice", result)
	}
}

func TestSplitArgs_OnlyWhitespace(t *testing.T) {
	result, err := SplitArgs("   \t  \n  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("got %v, want empty slice", result)
	}
}

func TestSplitArgs_UnterminatedSingleQuote(t *testing.T) {
	_, err := SplitArgs("'unterminated")
	if err == nil {
		t.Fatal("expected error for unterminated single quote")
	}
}

func TestSplitArgs_UnterminatedDoubleQuote(t *testing.T) {
	_, err := SplitArgs(`"unterminated`)
	if err == nil {
		t.Fatal("expected error for unterminated double quote")
	}
}

func TestSplitArgs_BadEscapeInDoubleQuotes(t *testing.T) {
	_, err := SplitArgs(`"\z"`)
	if err == nil {
		t.Fatal("expected error for bad escape sequence")
	}
}

func TestSplitArgs_EarlyEOIInHexEscape(t *testing.T) {
	// \x, \u, \U with fewer hex digits than required before EOI.
	tests := []string{
		`"\x"`,        // no hex digits
		`"\x4"`,       // only 1 of 2 required
		`"\u"`,        // no hex digits
		`"\u004"`,     // only 3 of 4 required
		`"\U"`,        // no hex digits
		`"\U0000004"`, // only 7 of 8 required
	}
	for _, input := range tests {
		_, err := SplitArgs(input)
		if err == nil {
			t.Errorf("expected error for early EOI in hex escape: %q", input)
		}
	}
}

func TestSplitArgs_BadHexDigit(t *testing.T) {
	// Non-hex characters in hex escape sequences.
	tests := []string{
		`"\xGG"`,
		`"\uGGGG"`,
		`"\UGGGGGGGG"`,
	}
	for _, input := range tests {
		_, err := SplitArgs(input)
		if err == nil {
			t.Errorf("expected error for bad hex digit: %q", input)
		}
	}
}

func TestSplitArgs_EarlyEOIInDoubleQuoteEscape(t *testing.T) {
	// Backslash is the last byte inside double quotes.
	_, err := SplitArgs(`"\`)
	if err == nil {
		t.Fatal("expected error for backslash at EOI in double quotes")
	}
}

func TestSingleQuote_SimpleString(t *testing.T) {
	result := SingleQuote("hello")
	if result != "'hello'" {
		t.Errorf("got %q, want %q", result, "'hello'")
	}
}

func TestSingleQuote_ContainsSingleQuote(t *testing.T) {
	result := SingleQuote("it's")
	if result != "'it''s'" {
		t.Errorf("got %q, want %q", result, "'it''s'")
	}
}

func TestSingleQuote_EmptyString(t *testing.T) {
	result := SingleQuote("")
	if result != "''" {
		t.Errorf("got %q, want %q", result, "''")
	}
}

func TestDoubleQuote_SimpleString(t *testing.T) {
	result := DoubleQuote("hello")
	if result != `"hello"` {
		t.Errorf("got %q, want %q", result, `"hello"`)
	}
}

func TestDoubleQuote_SpecialCharacters(t *testing.T) {
	result := DoubleQuote("tab:\tnewline:\n")
	want := `"tab:\tnewline:\n"`
	if result != want {
		t.Errorf("got %q, want %q", result, want)
	}
}

func TestDoubleQuote_EmptyString(t *testing.T) {
	result := DoubleQuote("")
	if result != `""` {
		t.Errorf("got %q, want %q", result, `""`)
	}
}

// roundtripTest is a helper that verifies SingleQuote and DoubleQuote are inverses
// of SplitArgs using a seeded RNG to generate random tokens.
func roundtripTest(t *testing.T, seed uint64, numTokens int) {
	rng := rand.New(rand.NewPCG(seed, seed))

	randomRune := func() rune {
		switch rng.IntN(6) {
		case 0: // ASCII printable
			return rune(rng.IntN(0x7e-0x20) + 0x20)
		case 1: // ASCII control (including null)
			return rune(rng.IntN(0x20))
		case 2: // Latin-1 supplement
			return rune(rng.IntN(0xff-0x80) + 0x80)
		case 3: // BMP (various scripts)
			return rune(rng.IntN(0xffff-0x100) + 0x100)
		case 4: // Supplementary planes (emoji etc.)
			return rune(rng.IntN(0x1ffff-0x10000) + 0x10000)
		default: // Specifically test troublesome chars
			chars := []rune{'\'', '"', '\\', ' ', '\t', '\n', '\r', '\x00', '\x1b'}
			return chars[rng.IntN(len(chars))]
		}
	}

	for i := range numTokens {
		tokenLen := rng.IntN(31)
		var token []rune
		for range tokenLen {
			token = append(token, randomRune())
		}
		tokenStr := string(token)

		// SingleQuote roundtrip.
		quoted := SingleQuote(tokenStr)
		result, err := SplitArgs(quoted)
		if err != nil {
			t.Errorf("seed=%d token %d: SplitArgs(SingleQuote(%q)) error: %v", seed, i, tokenStr, err)
			continue
		}
		if len(result) != 1 || result[0] != tokenStr {
			t.Errorf("seed=%d token %d: SplitArgs(SingleQuote(%q)) = %v, want [%q]", seed, i, tokenStr, result, tokenStr)
		}

		// DoubleQuote roundtrip.
		quoted = DoubleQuote(tokenStr)
		result, err = SplitArgs(quoted)
		if err != nil {
			t.Errorf("seed=%d token %d: SplitArgs(DoubleQuote(%q)) error: %v", seed, i, tokenStr, err)
			continue
		}
		if len(result) != 1 || result[0] != tokenStr {
			t.Errorf("seed=%d token %d: SplitArgs(DoubleQuote(%q)) = %v, want [%q]", seed, i, tokenStr, result, tokenStr)
		}
	}
}

// TestRandomRoundtrip_SingleSeed runs the roundtrip invariant test with a
// single fixed seed for fast debugging.
func TestRandomRoundtrip_SingleSeed(t *testing.T) {
	roundtripTest(t, 42, 200)
}

// TestRandomRoundtrip_MultiSeed runs the roundtrip invariant test across
// multiple seeds (0..numSeeds-1), reporting the seed on failure.
func TestRandomRoundtrip_MultiSeed(t *testing.T) {
	const numSeeds = 10000
	const numTokens = 100

	for seed := range uint64(numSeeds) {
		roundtripTest(t, seed, numTokens)
	}
}
