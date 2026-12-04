package asset

type Status string

const (
	StatusDraft      Status = "draft"
	StatusRegistered Status = "registered"
	StatusArchived   Status = "archived"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusDraft, StatusRegistered, StatusArchived:
		return true
	default:
		return false
	}
}
