package hnclient

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

type Story struct {
	BaseItem
	Descendants int64   `json:"descendants"`
	Kids        []int64 `json:"kids"`
	Score       int32   `json:"string"`
	Title       string  `json:"Title"`
	URL         string  `json:"url"`
}

type Comment struct {
	BaseItem
	Kids   []int64 `json:"kids"`
	Parent int64   `json:"parent"`
	Text   string  `json:"text"`
}

type Job struct {
	BaseItem
	Score int32  `json:"string"`
	Text  string `json:"text"`
	Title string `json:"Title"`
	URL   string `json:"url"`
}

type Poll struct {
	BaseItem
	Descendants int64   `json:"descendants"`
	Kids        []int64 `json:"kids"`
	Parts       []int64 `json:"parts"`
	Score       int32   `json:"string"`
	Text        string  `json:"text"`
	Title       string  `json:"Title"`
}

type PollOption struct {
	BaseItem
	Poll  int64  `json:"poll"`
	Score int32  `json:"score"`
	Text  string `json:"text"`
}

type BaseItem struct {
	By   string   `json:"by"`
	ID   int64    `json:"id"`
	Time UnixTime `json:"time"`
	Type ItemType `json:"type"`
}

type ItemType string

func (t ItemType) String() string {
	return string(t)
}

const (
	ItemTypeStory      ItemType = "story"
	ItemTypeComment    ItemType = "comment"
	ItemTypeJob        ItemType = "job"
	ItemTypePoll       ItemType = "poll"
	ItemTypePollOption ItemType = "pollopt"
)

var _ Item = BaseItem{}

func (i BaseItem) GetID() int64 {
	return i.ID
}

func (i BaseItem) GetType() ItemType {
	return i.Type
}

type Item interface {
	GetID() int64
	GetType() ItemType
}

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
		return nil, fmt.Errorf("invalid item type '%s'", typeCheck.Type)
	}
}

type User struct {
	About     string   `json:"about"`
	Created   UnixTime `json:"created"`
	ID        string   `json:"id"`
	Karma     int32    `json:"karma"`
	Submitted []int64  `json:"submitted"`
}

type UnixTime time.Time

func (ut *UnixTime) UnmarshalJSON(data []byte) error {
	var timestamp int64
	if err := json.Unmarshal(data, &timestamp); err != nil {
		return err
	}
	*ut = UnixTime(time.Unix(timestamp, 0))
	return nil
}

func (ut UnixTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(ut).Unix())
}

func (ut UnixTime) Time() time.Time {
	return time.Time(ut)
}

type Updates struct {
	Items    []int64  `json:"items"`
	Profiles []string `json:"profiles"`
}
