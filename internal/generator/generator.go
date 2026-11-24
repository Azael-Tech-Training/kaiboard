package generator

import (
	"math/rand"
	"strings"
	"time"
)

// KeyUnlockOrder is the canonical Keybr sequence of touch typing letter progression.
var KeyUnlockOrder = []string{
	"E", "N", "I", "A", "R", "L", "T", "O", "S", "U",
	"D", "Y", "C", "G", "H", "P", "M", "K", "B", "W",
	"F", "Z", "V", "X", "Q", "J",
}

// EnglishSeedWords provides authentic real-world training words categorized by letter availability.
var EnglishSeedWords = []string{
	// E N I A R L
	"learn", "lie", "real", "near", "earn", "ear", "rare", "lean", "area", "inner",
	"nine", "line", "linen", "earlier", "eerie", "arena", "airline", "alien", "linear",
	"rail", "nail", "rain", "rein", "air", "era", "ire", "err", "lane", "lain",
	// + T O S
	"to", "so", "not", "one", "set", "seat", "rate", "rose", "taste", "state",
	"stone", "note", "season", "station", "start", "reason", "rest", "test", "toast",
	"least", "star", "store", "listen", "site", "tail", "tone", "saint", "noise",
	// + U D Y
	"day", "you", "due", "duty", "ready", "study", "under", "round", "sound", "turn",
	"year", "easy", "yard", "dust", "rust", "daily", "entry", "duty", "dry", "tide",
	// + C G H
	"can", "get", "has", "high", "each", "reach", "teach", "church", "sight", "light",
	"right", "night", "green", "great", "change", "charge", "catch", "match", "chat",
	// + P M K
	"make", "keep", "point", "part", "place", "paper", "power", "music", "mark",
	"time", "team", "pick", "pack", "park", "speak", "market", "person", "simple",
	// + B W F
	"be", "we", "for", "with", "work", "world", "book", "best", "back", "before",
	"between", "water", "write", "from", "first", "free", "follow", "few", "flow",
	// + Z V X Q J
	"zero", "zone", "view", "value", "very", "voice", "six", "next", "box", "exact",
	"quite", "quick", "question", "queen", "just", "join", "judge", "joy", "major",
}

// Generator generates practice text tailored to unlocked and target keys.
type Generator struct {
	rng *rand.Rand
}

// New creates a new lesson Generator.
func New() *Generator {
	return &Generator{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// GenerateLesson generates a string of practice words using only unlocked keys,
// biased toward the current target key.
func (g *Generator) GenerateLesson(unlocked []string, targetKey string, wordCount int) string {
	if wordCount <= 0 {
		wordCount = 28
	}

	allowedMap := make(map[rune]bool)
	for _, k := range unlocked {
		r := rune(strings.ToLower(k)[0])
		allowedMap[r] = true
	}

	// Filter valid seed words that contain only allowed letters
	var validSeeds []string
	var targetSeeds []string
	targetLower := strings.ToLower(targetKey)

	for _, w := range EnglishSeedWords {
		valid := true
		for _, ch := range w {
			if !allowedMap[ch] {
				valid = false
				break
			}
		}
		if valid {
			validSeeds = append(validSeeds, w)
			if strings.Contains(w, targetLower) {
				targetSeeds = append(targetSeeds, w)
			}
		}
	}

	// Phonotactic syllable components for generating pseudo-words if seed list is small
	vowels := []string{}
	consonants := []string{}
	for _, k := range unlocked {
		lower := strings.ToLower(k)
		if strings.ContainsAny(lower, "aeiouy") {
			vowels = append(vowels, lower)
		} else {
			consonants = append(consonants, lower)
		}
	}
	if len(vowels) == 0 {
		vowels = append(vowels, "e")
	}

	words := make([]string, 0, wordCount)
	for len(words) < wordCount {
		// 65% chance to pick from real seeds with target bias, 35% chance pseudo-word
		useTarget := len(targetSeeds) > 0 && g.rng.Float64() < 0.60
		if useTarget {
			w := targetSeeds[g.rng.Intn(len(targetSeeds))]
			words = append(words, w)
			continue
		}

		if len(validSeeds) > 0 && g.rng.Float64() < 0.70 {
			w := validSeeds[g.rng.Intn(len(validSeeds))]
			words = append(words, w)
			continue
		}

		// Synthesize pseudo-word (2 to 3 syllables)
		pseudo := g.synthesizeWord(consonants, vowels, targetLower)
		words = append(words, pseudo)
	}

	return strings.Join(words, " ")
}

func (g *Generator) synthesizeWord(consonants, vowels []string, target string) string {
	syllableCount := 1 + g.rng.Intn(2)
	var sb strings.Builder

	for i := 0; i < syllableCount; i++ {
		// Onset (optional)
		if len(consonants) > 0 && g.rng.Float64() < 0.75 {
			c := consonants[g.rng.Intn(len(consonants))]
			sb.WriteString(c)
		}
		// Nucleus (vowel)
		if len(vowels) > 0 {
			v := vowels[g.rng.Intn(len(vowels))]
			sb.WriteString(v)
		}
		// Coda (optional)
		if len(consonants) > 0 && g.rng.Float64() < 0.65 {
			c := consonants[g.rng.Intn(len(consonants))]
			sb.WriteString(c)
		}
	}

	word := sb.String()
	if len(word) < 2 {
		if len(consonants) > 0 && len(vowels) > 0 {
			word = consonants[0] + vowels[0] + consonants[0]
		} else {
			word = target + "e" + target
		}
	}
	return word
}
