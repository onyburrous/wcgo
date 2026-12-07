package count

import (
	"reflect"
	"testing"
)

func TestTokenizeSplitsOnPunctuation(t *testing.T) {
	got := Tokenize("Go, go! GO? gopher.")
	want := []string{"go", "go", "go", "gopher"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Tokenize() = %v, want %v", got, want)
	}
}

func TestTokenizeKeepsInnerHyphensAndApostrophes(t *testing.T) {
	got := Tokenize("state-of-the-art don't")
	want := []string{"state-of-the-art", "don't"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Tokenize() = %v, want %v", got, want)
	}
}

func TestTokenizeTrimsEdgeQuotes(t *testing.T) {
	got := Tokenize("'quoted' --dash--")
	want := []string{"quoted", "dash"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Tokenize() = %v, want %v", got, want)
	}
}

func TestFrequenciesCountsRepeats(t *testing.T) {
	got := Frequencies("one two two three three three")
	if got["three"] != 3 || got["two"] != 2 || got["one"] != 1 {
		t.Fatalf("unexpected frequencies: %v", got)
	}
}

func TestTopOrdersByCountThenWord(t *testing.T) {
	counts := map[string]int{"b": 2, "a": 2, "c": 5}
	got := Top(counts, 2)
	want := []Entry{{Word: "c", Count: 5}, {Word: "a", Count: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Top() = %v, want %v", got, want)
	}
}

func TestTopWithNegativeLimitReturnsEverything(t *testing.T) {
	counts := map[string]int{"a": 1, "b": 1}
	if got := Top(counts, -1); len(got) != 2 {
		t.Fatalf("Top(-1) returned %d entries, want 2", len(got))
	}
}

func TestTopLimitBeyondVocabulary(t *testing.T) {
	counts := map[string]int{"a": 2, "b": 1}
	got := Top(counts, 25)
	if len(got) != 2 {
		t.Fatalf("Top(25) returned %d entries, want 2", len(got))
	}
}
