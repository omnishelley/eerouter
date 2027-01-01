// Package i18n provides lightweight localization for user-facing API messages.
package i18n

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// Locale identifies a supported response language.
type Locale string

const (
	En Locale = "en"
	Zh Locale = "zh"
	Fr Locale = "fr"
	Ru Locale = "ru"
	Es Locale = "es"
	Ar Locale = "ar"
	Ja Locale = "ja"
	Ko Locale = "ko"
)

// Supported lists all supported locales. English is the default and fallback.
var Supported = []Locale{En, Zh, Fr, Ru, Es, Ar, Ja, Ko}

var messages = map[Locale]map[string]string{
	En: messagesEn,
	Zh: messagesZh,
	Fr: messagesFr,
	Ru: messagesRu,
	Es: messagesEs,
	Ar: messagesAr,
	Ja: messagesJa,
	Ko: messagesKo,
}

// IsSupported reports whether l is a known locale.
func IsSupported(l Locale) bool {
	for _, s := range Supported {
		if s == l {
			return true
		}
	}
	return false
}

// Parse selects a supported locale from an Accept-Language header or simple
// locale string. It prefers the highest-quality supported language and falls
// back to English.
func Parse(header string) Locale {
	header = strings.TrimSpace(header)
	if header == "" {
		return En
	}
	type cand struct {
		locale Locale
		q      float64
		order  int
	}
	var cands []cand
	for i, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		segs := strings.Split(part, ";")
		tag := strings.ToLower(strings.TrimSpace(segs[0]))
		q := 1.0
		for _, seg := range segs[1:] {
			seg = strings.TrimSpace(seg)
			if strings.HasPrefix(seg, "q=") {
				if v, err := strconv.ParseFloat(strings.TrimPrefix(seg, "q="), 64); err == nil {
					q = v
				}
			}
		}
		if q <= 0 {
			continue
		}
		base := tag
		if idx := strings.IndexAny(base, "-_"); idx > 0 {
			base = base[:idx]
		}
		l := Locale(base)
		if IsSupported(l) {
			cands = append(cands, cand{locale: l, q: q, order: i})
		}
	}
	if len(cands) == 0 {
		return En
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].q == cands[j].q {
			return cands[i].order < cands[j].order
		}
		return cands[i].q > cands[j].q
	})
	return cands[0].locale
}

// FromRequest determines the response locale from Accept-Language, and also
// accepts an explicit ?lang= query parameter as a fallback for clients that
// cannot set headers.
func FromRequest(r *http.Request) Locale {
	if r == nil {
		return En
	}
	if h := r.Header.Get("Accept-Language"); strings.TrimSpace(h) != "" {
		return Parse(h)
	}
	if r.URL != nil {
		if q := r.URL.Query().Get("lang"); q != "" {
			return Parse(q)
		}
	}
	return En
}

// Key marks a string argument as a translation key to be resolved in the
// requested locale.
type Key string

// KeyedError is an error carrying a translation key and arguments.
type KeyedError interface {
	error
	I18nKey() (string, []any)
}

// Error is a localized error message.
type Error struct {
	Key  string
	Args []any
}

func (e *Error) Error() string { return T(En, e.Key, e.Args...) }

// I18nKey implements KeyedError.
func (e *Error) I18nKey() (string, []any) { return e.Key, e.Args }

// E creates a localized error. Its Error() method returns the English text.
func E(key string, args ...any) error { return &Error{Key: key, Args: args} }

// Translate renders err in the requested locale. Unkeyed errors are returned as
// their original English text.
func Translate(locale Locale, err error) string {
	if err == nil {
		return ""
	}
	var ke KeyedError
	if errors.As(err, &ke) {
		k, args := ke.I18nKey()
		return T(locale, k, args...)
	}
	return err.Error()
}

// T translates key for locale, falling back to English, then to the key itself.
func T(locale Locale, key string, args ...any) string {
	msg := lookup(locale, key)
	if len(args) == 0 {
		return msg
	}
	resolved := make([]any, len(args))
	for i, a := range args {
		resolved[i] = resolveArg(locale, a)
	}
	if strings.Contains(msg, "%") {
		return fmt.Sprintf(msg, resolved...)
	}
	return msg
}

func lookup(locale Locale, key string) string {
	if dict, ok := messages[locale]; ok {
		if s, ok := dict[key]; ok && s != "" {
			return s
		}
	}
	if locale != En {
		if s, ok := messagesEn[key]; ok && s != "" {
			return s
		}
	}
	return key
}

func resolveArg(locale Locale, arg any) any {
	switch v := arg.(type) {
	case Key:
		return T(locale, string(v))
	case *Error:
		if v == nil {
			return ""
		}
		return T(locale, v.Key, v.Args...)
	case KeyedError:
		k, a := v.I18nKey()
		return T(locale, k, a...)
	case error:
		var ke KeyedError
		if errors.As(v, &ke) {
			k, a := ke.I18nKey()
			return T(locale, k, a...)
		}
		return v.Error()
	default:
		return arg
	}
}
