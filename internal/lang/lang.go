// Package lang translates what Watchbit says outside of its window, such as in a
// notification. The lists in the folder ar are also those of the interface, and the
// English text is the key. The engine and the log always speak English.
package lang

import (
	"embed"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

//go:embed ar/engine.json
var files embed.FS

// forms are the texts for different numbers. A text without a number only has "other".
type forms map[string]string

func (f *forms) UnmarshalJSON(text []byte) error {
	if text[0] == '"' {
		var one string
		*f = forms{"other": ""}
		if err := json.Unmarshal(text, &one); err != nil {
			return err
		}
		(*f)["other"] = one
		return nil
	}
	return json.Unmarshal(text, (*map[string]string)(f))
}

// pattern is a text with values in it, such as "Could not find {0}."
type pattern struct {
	match  *regexp.Regexp
	order  []int
	forms  forms
	length int
}

var hole = regexp.MustCompile(`\{\d\}`)

type list struct {
	words    map[string]forms
	patterns []pattern
}

var arabic = sync.OnceValue(func() list {
	content, err := files.ReadFile("ar/engine.json")
	if err != nil {
		panic(err)
	}
	l := list{words: map[string]forms{}}
	if err := json.Unmarshal(content, &l.words); err != nil {
		panic(err)
	}
	for key, f := range l.words {
		if !hole.MatchString(key) {
			continue
		}
		parts := hole.Split(key, -1)
		for i := range parts {
			parts[i] = regexp.QuoteMeta(parts[i])
		}
		p := pattern{match: regexp.MustCompile("(?s)^" + strings.Join(parts, "(.+?)") + "$"), forms: f, length: len(key)}
		for _, found := range hole.FindAllString(key, -1) {
			p.order = append(p.order, int(found[1]-'0'))
		}
		l.patterns = append(l.patterns, p)
	}
	slices.SortFunc(l.patterns, func(a, b pattern) int { return b.length - a.length })
	return l
})

// Say translates a text into the language of the settings: "system", "en" or "ar".
// A text without a translation stays English.
func Say(language, text string) string {
	if language != "ar" && (language != "system" || !systemIsArabic()) {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i], _ = arabic().say(line)
	}
	return strings.Join(lines, "\n")
}

// say is false when it has no translation for the whole text.
func (l list) say(text string) (string, bool) {
	if text == "" {
		return text, true
	}
	sentences := split(text)
	// A value rarely has the end of a sentence in it. The name of a file can.
	for _, strict := range []bool{true, false} {
		for end := len(sentences); end > 0; end-- {
			first, ok := l.find(strings.Join(sentences[:end], " "), strict)
			if !ok {
				continue
			}
			if end == len(sentences) {
				return first, true
			}
			rest, known := l.say(strings.Join(sentences[end:], " "))
			if known || !strict {
				return first + " " + rest, known
			}
		}
	}
	return text, false
}

func (l list) find(text string, strict bool) (string, bool) {
	if f, ok := l.words[text]; ok {
		return f["other"], true
	}
	for _, p := range l.patterns {
		hit := p.match.FindStringSubmatch(text)
		if hit == nil || strict && slices.ContainsFunc(hit[1:], func(value string) bool { return len(split(value)) > 1 }) {
			continue
		}
		values := make([]string, len(p.order))
		for at, index := range p.order {
			values[index], _ = l.say(hit[at+1])
		}
		return fill(p.forms.of(values[0]), values), true
	}
	return "", false
}

// of chooses the form for a number, as the Arabic language does.
func (f forms) of(number string) string {
	form := "other"
	if n, err := strconv.Atoi(number); err == nil {
		switch {
		case n == 1:
			form = "one"
		case n == 2:
			form = "two"
		case n%100 >= 3 && n%100 <= 10:
			form = "few"
		case n%100 >= 11:
			form = "many"
		}
	}
	if text, ok := f[form]; ok {
		return text
	}
	return f["other"]
}

// fill puts in the values. The marks around each of them keep its own direction.
func fill(text string, values []string) string {
	return hole.ReplaceAllStringFunc(text, func(found string) string {
		return "\u2068" + values[found[1]-'0'] + "\u2069"
	})
}

var end = regexp.MustCompile(`[.!?…] `)

func split(text string) []string {
	sentences, from := []string{}, 0
	for _, at := range end.FindAllStringIndex(text, -1) {
		sentences = append(sentences, text[from:at[1]-1])
		from = at[1]
	}
	return append(sentences, text[from:])
}
