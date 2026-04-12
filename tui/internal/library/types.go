package library

import (
	"github.com/ugurkocde/IntuneQL/internal/query"
)

// QuerySource identifies where a saved query originated.
type QuerySource string

const (
	SourceBuiltIn   QuerySource = "built-in"  // shipped with binary, embedded
	SourceCommunity QuerySource = "community" // contributed via GitHub Issues, embedded
	SourcePersonal  QuerySource = "personal"  // user's local queries at ~/.intuneql/personal-queries/
)

// SavedQuery represents a reusable query definition that can come from
// built-in, community, or personal sources.
type SavedQuery struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	Category      string      `json:"category"`
	Tags          []string    `json:"tags"`
	State         query.State `json:"state"`
	Source        QuerySource `json:"-"`                     // set at load time, not serialized
	Contributor   string      `json:"contributor,omitempty"` // GitHub username, community queries only
	ContributedAt string      `json:"contributedAt,omitempty"`
	IssueNumber   int         `json:"issueNumber,omitempty"`
	CreatedAt     string      `json:"createdAt,omitempty"` // personal queries only
}

// Library holds all loaded queries and a category index for navigation.
type Library struct {
	Queries    []SavedQuery
	Categories map[string][]SavedQuery
}
