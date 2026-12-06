// Package inflection wraps singular and plural English word inflection with
// PostgreSQL identifier exceptions.
package inflection

import (
	"regexp"

	"github.com/jinzhu/inflection"
)

// nonManMenPattern matches words ending in "men" that are already singular
// (e.g. specimen, regimen) and must not be singularized to "-man".
var nonManMenPattern = regexp.MustCompile(`(?i)(^|_)(speci|regi|abdo|o|lu)men$`)

// init registers PostgreSQL identifier inflection exceptions on the global
// github.com/jinzhu/inflection rule tables at package initialization time.
func init() {
	inflection.AddSingular(
		`(nexus|campus|bonus|focus|virus|census|corpus|sinus|circus|plexus|canvas|lens|atlas)(es)?$`,
		`$1`,
	)
	inflection.AddPlural(
		`(nexus|campus|bonus|focus|virus|census|corpus|sinus|circus|plexus|canvas|lens|atlas)$`,
		`${1}es`,
	)
	inflection.AddSingular(`(cache|niche)s$`, `$1`)
	inflection.AddSingular(
		`(hero|potato|tomato|echo|veto|torpedo|embargo)(es)?$`, `$1`,
	)
	inflection.AddPlural(
		`(hero|potato|tomato|echo|veto|torpedo|embargo)(es)?$`, `${1}es`,
	)
	inflection.AddIrregular("goose", "geese")
	inflection.AddPlural(
		`(^|_)(children|people|men|women|mice|geese)$`, `${1}${2}`,
	)
}

// Singular converts a word to its singular form.
func Singular(word string) string {
	if nonManMenPattern.MatchString(word) {
		return word
	}
	return inflection.Singular(word)
}

// Plural converts a word to its plural form.
func Plural(word string) string {
	return inflection.Plural(word)
}
