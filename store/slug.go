package store

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
)

const (
	minSlugLength = 3
	maxSlugLength = 50
)

var slugCharacters = regexp.MustCompile(`^[a-z0-9-]+$`)

// ValidateSlug enforces: lowercase alphanumeric + hyphens only, 3–50 chars,
// no leading/trailing hyphen, no leading underscore.
func ValidateSlug(slug string) error {
	if len(slug) < minSlugLength {
		return fmt.Errorf("slug must be at least %d characters long", minSlugLength)
	}
	if len(slug) > maxSlugLength {
		return fmt.Errorf("slug must be at most %d characters long", maxSlugLength)
	}
	if strings.HasPrefix(slug, "_") {
		return errors.New("slug cannot start with an underscore")
	}
	if strings.HasPrefix(slug, "-") {
		return errors.New("slug cannot start with a hyphen")
	}
	if strings.HasSuffix(slug, "-") {
		return errors.New("slug cannot end with a hyphen")
	}
	if !slugCharacters.MatchString(slug) {
		return errors.New("slug may only contain lowercase letters, digits, and hyphens")
	}
	return nil
}

var adjectives = []string{
	"silent", "fuzzy", "bright", "calm", "swift", "golden", "dark", "warm",
	"cool", "bold", "wise", "kind", "flat", "deep", "sharp", "clean",
	"wild", "soft", "fast", "loud", "rare", "tall", "wide", "thin",
}

var nouns = []string{
	"river", "wolf", "stone", "cloud", "flame", "tree", "leaf", "rain",
	"bird", "peak", "tide", "frost", "moon", "star", "lake", "wind",
	"dust", "wave", "reed", "hawk", "bear", "pine", "vale", "mist",
}

// GenerateSlug returns a random slug, such as calm-river-1234, for which exists
// reports false.
func GenerateSlug(exists func(slug string) bool) string {
	for {
		slug := fmt.Sprintf("%s-%s-%d", randomItem(adjectives), randomItem(nouns), randomFourDigitNumber())
		if !exists(slug) {
			return slug
		}
	}
}

func randomItem(items []string) string {
	return items[rand.IntN(len(items))]
}

func randomFourDigitNumber() int {
	const smallest, largest = 1000, 9999
	return smallest + rand.IntN(largest-smallest+1)
}
