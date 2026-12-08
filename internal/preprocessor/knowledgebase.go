// Package preprocessor extracts host metadata from evidence before parsing.
package preprocessor

import (
	"time"
)

// KnowledgeBase holds host metadata extracted from evidence before parsing.
type KnowledgeBase struct {
	Hostname       string
	FQDN           string
	OS             string
	OSVersion      string
	Distribution   string
	TimeZone       *time.Location
	TimeZoneName   string
	Users          []UserAccount
	SourcePath     string
	CollectionTime time.Time
}

// UserAccount holds parsed user account details from evidence.
type UserAccount struct {
	UID      string
	GID      string
	Username string
	FullName string
	HomeDir  string
	Shell    string
}

// NewKnowledgeBase returns a KnowledgeBase with UTC as the default timezone.
func NewKnowledgeBase() *KnowledgeBase {
	return &KnowledgeBase{
		TimeZone: time.UTC,
	}
}
