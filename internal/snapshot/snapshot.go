// Package snapshot contains observations, not conclusions. Missing keys are unknown.
package snapshot

import "time"

type Properties map[string]string

func (p Properties) Is(key, value string) bool { v, ok := p[key]; return ok && v == value }

type Snapshot struct {
	CollectedAt      time.Time  `json:"collected_at"`
	Scope            string     `json:"scope"`
	Timer            string     `json:"timer"`
	Target           string     `json:"target,omitempty"`
	TimerProperties  Properties `json:"timer_properties"`
	TargetProperties Properties `json:"target_properties,omitempty"`
	Warnings         []string   `json:"warnings,omitempty"`
	Journal          *Journal   `json:"journal,omitempty"`
	ManagerJournal   *Journal   `json:"manager_journal,omitempty"`
}

// Journal is a bounded sample, never a complete execution history.
type Journal struct {
	Status           string         `json:"status"`
	InvocationID     string         `json:"invocation_id,omitempty"`
	Limit            int            `json:"limit"`
	Entries          []JournalEntry `json:"entries,omitempty"`
	Detail           string         `json:"detail,omitempty"`
	MessagesIncluded bool           `json:"messages_included"`
}
type JournalEntry struct {
	TimestampUSec string `json:"timestamp_usec"`
	BootID        string `json:"boot_id"`
	Priority      *int   `json:"priority,omitempty"`
	Message       string `json:"message,omitempty"`
}
