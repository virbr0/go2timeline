// Package preprocessor provides its declared functionality.
package preprocessor

import (
	"time"
)

// KnowledgeBase is a KnowledgeBase struct.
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

// UserAccount is a UserAccount struct.
type UserAccount struct {
	UID      string
	GID      string
	Username string
	FullName string
	HomeDir  string
	Shell    string
}

// NewKnowledgeBase creates a new KnowledgeBase.
func NewKnowledgeBase() *KnowledgeBase {
	return &KnowledgeBase{
		TimeZone: time.UTC,
	}
}

// LookupUsername performs the LookupUsername operation.
func (kb *KnowledgeBase) LookupUsername(uid string) string {
	for _, u := range kb.Users {
		if u.UID == uid {
			return u.Username
		}
	}

	return uid
}
