package hnclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

// ErrInvalidItemType is returned when an unknown item type is encountered.
var ErrInvalidItemType = errors.New("invalid item type")

// Story represents a news story or link submission on Hacker News.
// Stories are the main content type that appears on the front page.
// Example API response: https://hacker-news.firebaseio.com/v0/item/8863.json
type Story struct {
	BaseItem

	Descendants int64   `json:"descendants"`
	Kids        []int64 `json:"kids"`
	Score       int32   `json:"score"`
	Title       string  `json:"title"`
	URL         string  `json:"url"`
}

// Comment represents a user comment on a story or another comment.
// Comments form a tree structure where each comment can have child comments.
// The Text field contains HTML content.
// Example API response: https://hacker-news.firebaseio.com/v0/item/2921983.json
type Comment struct {
	BaseItem

	Kids   []int64 `json:"kids"`
	Parent int64   `json:"parent"`
	Text   string  `json:"text"`
}

// Job represents a job posting on Hacker News.
// Jobs appear in the "Jobs" section and may contain either a URL or text content.
// Example API response: https://hacker-news.firebaseio.com/v0/item/192327.json
type Job struct {
	BaseItem

	Score int32  `json:"score"`
	Text  string `json:"text"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Poll represents a poll question on Hacker News.
// Polls contain multiple choice options referenced by the Parts field.
// Each part ID corresponds to a PollOption item.
// Example API response: https://hacker-news.firebaseio.com/v0/item/126809.json
type Poll struct {
	BaseItem

	Descendants int64   `json:"descendants"`
	Kids        []int64 `json:"kids"`
	Parts       []int64 `json:"parts"`
	Score       int32   `json:"score"`
	Text        string  `json:"text"`
	Title       string  `json:"title"`
}

// PollOption represents an individual choice option within a poll.
// The Poll field references the parent poll's ID, and Score represents
// the number of votes this option has received.
// Example API response: https://hacker-news.firebaseio.com/v0/item/160705.json
type PollOption struct {
	BaseItem

	Poll  int64  `json:"poll"`
	Score int32  `json:"score"`
	Text  string `json:"text"`
}

// BaseItem contains the common fields shared by all Hacker News item types.
// All items (stories, comments, jobs, polls, and poll options) embed this struct
// to inherit the basic identification and metadata fields required by the API.
type BaseItem struct {
	By   string   `json:"by"`
	ID   int64    `json:"id"`
	Time UnixTime `json:"time"`
	Type ItemType `json:"type"`
}

// ItemType represents the type of a Hacker News item.
// Valid values are defined as constants and correspond to the API's item types.
type ItemType string

// String returns the string representation of the ItemType.
func (t ItemType) String() string {
	return string(t)
}

// Item type constants as defined by the Hacker News API.
const (
	ItemTypeStory      ItemType = "story"   // News stories and links
	ItemTypeComment    ItemType = "comment" // User comments
	ItemTypeJob        ItemType = "job"     // Job postings
	ItemTypePoll       ItemType = "poll"    // Poll questions
	ItemTypePollOption ItemType = "pollopt" // Individual poll options
)

var _ Item = BaseItem{}

// GetID returns the unique identifier of the item.
func (i BaseItem) GetID() int64 {
	return i.ID
}

// GetType returns the type of the item (story, comment, job, poll, or pollopt).
func (i BaseItem) GetType() ItemType {
	return i.Type
}

// Item represents any Hacker News item (story, comment, job, poll, or poll option).
// All item types implement this interface to provide common access to ID and type.
type Item interface {
	// GetID returns the unique item ID.
	GetID() int64
	// GetType returns the item type.
	GetType() ItemType
}

// UnmarshalItem reads JSON data from the provided reader and returns the appropriate
// concrete Item type (Story, Comment, Job, Poll, or PollOption) based on the "type" field.
// It first reads the entire body to determine the item type, then unmarshals into the
// corresponding struct. Returns an error if the JSON is invalid or contains an unknown type.
func UnmarshalItem(body io.Reader) (Item, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}

	var typeCheck struct {
		Type string `json:"type"`
	}

	if err := json.Unmarshal(data, &typeCheck); err != nil {
		return nil, err
	}

	switch typeCheck.Type {
	case ItemTypeStory.String():
		var obj Story
		if err := json.Unmarshal(data, &obj); err != nil {
			return nil, err
		}
		return obj, nil
	case ItemTypeComment.String():
		var obj Comment
		if err := json.Unmarshal(data, &obj); err != nil {
			return nil, err
		}
		return obj, nil
	case ItemTypeJob.String():
		var obj Job
		if err := json.Unmarshal(data, &obj); err != nil {
			return nil, err
		}
		return obj, nil
	case ItemTypePoll.String():
		var obj Poll
		if err := json.Unmarshal(data, &obj); err != nil {
			return nil, err
		}
		return obj, nil
	case ItemTypePollOption.String():
		var obj PollOption
		if err := json.Unmarshal(data, &obj); err != nil {
			return nil, err
		}
		return obj, nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrInvalidItemType, typeCheck.Type)
	}
}

// User represents a Hacker News user profile.
// The Submitted field contains IDs of all items (stories, comments, etc.)
// submitted by this user. The About field may contain HTML content.
// Example API response: https://hacker-news.firebaseio.com/v0/user/jl.json
type User struct {
	About     string   `json:"about"`
	Created   UnixTime `json:"created"`
	ID        string   `json:"id"`
	Karma     int32    `json:"karma"`
	Submitted []int64  `json:"submitted"`
}

// UnixTime is a custom time type that handles JSON marshaling/unmarshaling
// of Unix timestamps. The Hacker News API represents timestamps as Unix time
// (seconds since January 1, 1970 UTC).
type UnixTime time.Time

// UnmarshalJSON converts a Unix timestamp from JSON into a UnixTime value.
func (t *UnixTime) UnmarshalJSON(data []byte) error {
	var timestamp int64
	if err := json.Unmarshal(data, &timestamp); err != nil {
		return err
	}
	*t = UnixTime(time.Unix(timestamp, 0))
	return nil
}

// MarshalJSON converts a UnixTime value to a Unix timestamp in JSON.
func (t *UnixTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(*t).Unix())
}

// Time converts the UnixTime to a standard Go time.Time value.
func (t *UnixTime) Time() time.Time {
	return time.Time(*t)
}

// Updates represents the live data structure returned by the /v0/updates endpoint.
// It contains IDs of recently changed items and user profiles.
// Example API response: https://hacker-news.firebaseio.com/v0/updates.json
type Updates struct {
	Items    []int64  `json:"items"`
	Profiles []string `json:"profiles"`
}
