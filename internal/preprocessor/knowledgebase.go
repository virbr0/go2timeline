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

type UserAccount struct {
	UID      string
	GID      string
	Username string
	FullName string
	HomeDir  string
	Shell    string
}

func NewKnowledgeBase() *KnowledgeBase {
	return &KnowledgeBase{
		TimeZone: time.UTC,
	}
}

// LookupUsername resolves a numeric UID to a username via the parsed /etc/passwd.
func (kb *KnowledgeBase) LookupUsername(uid string) string {
	for _, u := range kb.Users {
		if u.UID == uid {
			return u.Username
		}
	}

	return uid
}
