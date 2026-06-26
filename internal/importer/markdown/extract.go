package markdown

import (
	"regexp"
	"strings"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
)

var isoDatePattern = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)

func DraftFromMarkdown(path string, content []byte, now time.Time) (core.ImportDraft, error) {
	parsed, err := Parse(content)
	if err != nil {
		return core.ImportDraft{}, err
	}
	lines := splitLines(string(content))
	private := boolValue(findValue(lines, "private"))
	primaryName, primaryKind := primaryContact(parsed.Title, lines)
	if primaryName == "" {
		primaryName = parsed.Title
	}
	if primaryKind == "" {
		primaryKind = core.ContactPerson
	}

	draft := core.ImportDraft{
		ID:          core.NewID("draft"),
		SourcePath:  path,
		SourceTitle: parsed.Title,
		RawMarkdown: string(content),
		Private:     private,
		Status:      core.DraftPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	draft.Candidates = append(draft.Candidates, core.DraftCandidate{
		ID:            core.NewID("cand"),
		Kind:          core.CandidateContact,
		ContactKind:   primaryKind,
		ContactName:   primaryName,
		Private:       private,
		Access:        accessForPrivate(private),
		SourceExcerpt: excerpt(parsed.Text),
	})

	addRelationshipCandidates(&draft, lines, primaryName, primaryKind, private)
	addDateCandidates(&draft, lines, primaryName, primaryKind, private)
	addServiceCandidates(&draft, lines, primaryName, primaryKind, private)

	draft.Candidates = append(draft.Candidates, core.DraftCandidate{
		ID:            core.NewID("cand"),
		Kind:          core.CandidateNote,
		ContactKind:   primaryKind,
		ContactName:   primaryName,
		Title:         "Imported note: " + parsed.Title,
		Body:          string(content),
		Private:       private,
		Access:        accessForPrivate(private),
		SourceExcerpt: excerpt(parsed.Text),
	})

	return draft, nil
}

func primaryContact(title string, lines []string) (string, core.ContactKind) {
	if service := findValue(lines, "service"); service != "" {
		return service, core.ContactService
	}
	if name := findValue(lines, "name"); name != "" {
		return name, core.ContactPerson
	}
	trimmed := strings.TrimSpace(strings.TrimPrefix(title, "Service:"))
	if strings.HasPrefix(strings.ToLower(title), "service:") {
		return trimmed, core.ContactService
	}
	return trimmed, core.ContactPerson
}

func addRelationshipCandidates(draft *core.ImportDraft, lines []string, primaryName string, primaryKind core.ContactKind, private bool) {
	if teammate := findValue(lines, "teammate at"); teammate != "" {
		draft.Candidates = append(draft.Candidates,
			contactCandidate(teammate, core.ContactOrganization, "teammate organization", private),
			core.DraftCandidate{
				ID:               core.NewID("cand"),
				Kind:             core.CandidateRelationship,
				ContactKind:      primaryKind,
				ContactName:      primaryName,
				RelatedKind:      core.ContactOrganization,
				RelatedName:      teammate,
				RelationshipKind: core.RelationshipTeammateHistory,
				Private:          private,
				Access:           accessForPrivate(private),
				SourceExcerpt:    "teammate at " + teammate,
			})
		return
	}
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "teammate") && strings.Contains(lower, " at ") {
			org := strings.TrimSpace(line[strings.LastIndex(lower, " at ")+4:])
			org = strings.Trim(org, ". ")
			if org != "" {
				draft.Candidates = append(draft.Candidates,
					contactCandidate(org, core.ContactOrganization, line, private),
					core.DraftCandidate{
						ID:               core.NewID("cand"),
						Kind:             core.CandidateRelationship,
						ContactKind:      primaryKind,
						ContactName:      primaryName,
						RelatedKind:      core.ContactOrganization,
						RelatedName:      org,
						RelationshipKind: core.RelationshipTeammateHistory,
						Private:          private,
						Access:           accessForPrivate(private),
						SourceExcerpt:    line,
					})
			}
		}
	}
}

func addServiceCandidates(draft *core.ImportDraft, lines []string, primaryName string, primaryKind core.ContactKind, private bool) {
	if author := findValue(lines, "github author"); author != "" {
		author = strings.TrimPrefix(author, "@")
		draft.Candidates = append(draft.Candidates,
			contactCandidate(author, core.ContactPerson, "GitHub author: "+author, private),
			core.DraftCandidate{
				ID:               core.NewID("cand"),
				Kind:             core.CandidateRelationship,
				ContactKind:      primaryKind,
				ContactName:      primaryName,
				RelatedKind:      core.ContactPerson,
				RelatedName:      author,
				RelationshipKind: core.RelationshipAuthorship,
				Private:          private,
				Access:           accessForPrivate(private),
				SourceExcerpt:    "GitHub author: " + author,
			})
	}
	if owner := findValue(lines, "owner"); owner != "" {
		draft.Candidates = append(draft.Candidates,
			contactCandidate(owner, core.ContactPerson, "Owner: "+owner, private),
			core.DraftCandidate{
				ID:               core.NewID("cand"),
				Kind:             core.CandidateRelationship,
				ContactKind:      primaryKind,
				ContactName:      primaryName,
				RelatedKind:      core.ContactPerson,
				RelatedName:      owner,
				RelationshipKind: core.RelationshipOwnership,
				Private:          private,
				Access:           accessForPrivate(private),
				SourceExcerpt:    "Owner: " + owner,
			})
	}
}

func addDateCandidates(draft *core.ImportDraft, lines []string, primaryName string, primaryKind core.ContactKind, private bool) {
	for _, line := range lines {
		lower := strings.ToLower(line)
		matches := isoDatePattern.FindAllString(line, -1)
		if len(matches) == 0 {
			if strings.Contains(lower, "next spring") || strings.Contains(lower, "sometime") {
				draft.Candidates = append(draft.Candidates, core.DraftCandidate{
					ID:                core.NewID("cand"),
					Kind:              core.CandidateDate,
					ContactKind:       primaryKind,
					ContactName:       primaryName,
					DateKind:          core.DateFollowUp,
					DateLabel:         "Ambiguous follow-up",
					Private:           private,
					Access:            accessForPrivate(private),
					SourceExcerpt:     line,
					Uncertain:         true,
					UncertaintyReason: "date is not an explicit YYYY-MM-DD value",
				})
			}
			continue
		}
		kind := core.DateFollowUp
		label := "Follow-up"
		recurs := false
		switch {
		case strings.Contains(lower, "birthday"):
			kind = core.DateBirthday
			label = "Birthday"
			recurs = true
		case strings.Contains(lower, "renewal"):
			kind = core.DateRenewal
			label = "Renewal"
		case strings.Contains(lower, "anniversary"):
			kind = core.DateAnniversary
			label = "Anniversary"
			recurs = true
		}
		for _, value := range matches {
			_, err := core.ParseDateOnly(value)
			uncertain := err != nil
			reason := ""
			if uncertain {
				reason = "date is not a valid YYYY-MM-DD calendar date"
			}
			draft.Candidates = append(draft.Candidates, core.DraftCandidate{
				ID:                core.NewID("cand"),
				Kind:              core.CandidateDate,
				ContactKind:       primaryKind,
				ContactName:       primaryName,
				DateKind:          kind,
				DateValue:         value,
				DateLabel:         label,
				RecursAnnually:    recurs,
				Private:           private,
				Access:            accessForPrivate(private),
				SourceExcerpt:     line,
				Uncertain:         uncertain,
				UncertaintyReason: reason,
			})
		}
	}
}

func contactCandidate(name string, kind core.ContactKind, excerpt string, private bool) core.DraftCandidate {
	return core.DraftCandidate{
		ID:            core.NewID("cand"),
		Kind:          core.CandidateContact,
		ContactKind:   kind,
		ContactName:   name,
		Private:       private,
		Access:        accessForPrivate(private),
		SourceExcerpt: excerpt,
	}
}

func splitLines(content string) []string {
	raw := strings.Split(content, "\n")
	lines := make([]string, 0, len(raw))
	for _, line := range raw {
		line = strings.TrimSpace(strings.TrimLeft(line, "#-* "))
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func findValue(lines []string, key string) string {
	key = strings.ToLower(strings.TrimSpace(key))
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, key+":") {
			return strings.TrimSpace(line[len(key)+1:])
		}
	}
	return ""
}

func boolValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "yes", "private":
		return true
	default:
		return false
	}
}

func accessForPrivate(private bool) core.AccessScope {
	if private {
		return core.AccessPrivate
	}
	return core.AccessProfessional
}

func excerpt(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) <= 160 {
		return text
	}
	return text[:157] + "..."
}
