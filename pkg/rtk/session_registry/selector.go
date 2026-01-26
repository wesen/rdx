package session_registry

import (
	"regexp"
	"strings"
)

type Selector struct {
	Raw   string
	Regex *regexp.Regexp
}

func ParseSelector(raw string) (Selector, error) {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "/") && strings.HasSuffix(trimmed, "/") && len(trimmed) > 2 {
		pattern := strings.TrimSuffix(strings.TrimPrefix(trimmed, "/"), "/")
		re, err := regexp.Compile(pattern)
		if err != nil {
			return Selector{}, err
		}
		return Selector{Raw: trimmed, Regex: re}, nil
	}
	return Selector{Raw: trimmed}, nil
}

func SelectSessions(sel Selector, sessions []Session) []Session {
	if sel.Raw == "" && sel.Regex == nil {
		return nil
	}
	if sel.Regex != nil {
		return matchRegex(sel.Regex, sessions)
	}

	// exact match on instance id
	for _, session := range sessions {
		if session.InstanceID == sel.Raw {
			return []Session{session}
		}
	}
	// exact match on label
	labelMatches := []Session{}
	for _, session := range sessions {
		if session.Label != "" && session.Label == sel.Raw {
			labelMatches = append(labelMatches, session)
		}
	}
	if len(labelMatches) > 0 {
		return labelMatches
	}

	// prefix match on instance id or label
	matches := []Session{}
	for _, session := range sessions {
		if strings.HasPrefix(session.InstanceID, sel.Raw) {
			matches = append(matches, session)
			continue
		}
		if session.Label != "" && strings.HasPrefix(session.Label, sel.Raw) {
			matches = append(matches, session)
		}
	}
	return matches
}

func matchRegex(re *regexp.Regexp, sessions []Session) []Session {
	matches := []Session{}
	for _, session := range sessions {
		if re.MatchString(session.InstanceID) || (session.Label != "" && re.MatchString(session.Label)) || (session.AppName != "" && re.MatchString(session.AppName)) {
			matches = append(matches, session)
		}
	}
	return matches
}
