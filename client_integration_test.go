//go:build integration

package hnclient_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Piszmog/hnclient"
)

func TestIntegration_GetMaxItem(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	maxID, err := client.GetMaxItem(context.Background())

	require.NoError(t, err)
	assert.Greater(t, maxID, int64(0))
}

func TestIntegration_GetTopStories(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	stories, err := client.GetTopStories(context.Background())

	require.NoError(t, err)
	assert.NotEmpty(t, stories)
	assert.Greater(t, len(stories), 0)
}

func TestIntegration_GetAskStories(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	stories, err := client.GetAskStories(context.Background())

	require.NoError(t, err)
	assert.NotEmpty(t, stories)
	assert.Greater(t, len(stories), 0)
}

func TestIntegration_GetShowStories(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	stories, err := client.GetShowStories(context.Background())

	require.NoError(t, err)
	assert.NotEmpty(t, stories)
	assert.Greater(t, len(stories), 0)
}

func TestIntegration_GetJobStories(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	stories, err := client.GetJobStories(context.Background())

	require.NoError(t, err)
	assert.NotEmpty(t, stories)
	assert.Greater(t, len(stories), 0)
}

func TestIntegration_GetUpdates(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	updates, err := client.GetUpdates(context.Background())

	require.NoError(t, err)
	assert.NotEmpty(t, updates.Items)
	assert.NotEmpty(t, updates.Profiles)
}

func TestIntegration_GetUser(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	user, err := client.GetUser(context.Background(), "jl")

	require.NoError(t, err)
	assert.Equal(t, "jl", user.ID)
	assert.Greater(t, user.Karma, int32(0))
	assert.NotEmpty(t, user.Submitted)
}

func TestIntegration_GetItem(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	item, err := client.GetItem(context.Background(), 8863)

	require.NoError(t, err)
	assert.NotNil(t, item)
	assert.Equal(t, int64(8863), item.GetID())
}

func TestIntegration_GetStoryItem(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	item, err := client.GetItem(context.Background(), 8863)

	require.NoError(t, err)
	assert.Equal(t, hnclient.ItemTypeStory, item.GetType())

	story, ok := item.(hnclient.Story)
	require.True(t, ok)
	assert.NotEmpty(t, story.Title)
	assert.Greater(t, story.Score, int32(0))
}

func TestIntegration_GetCommentItem(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	item, err := client.GetItem(context.Background(), 2921983)

	require.NoError(t, err)
	assert.Equal(t, hnclient.ItemTypeComment, item.GetType())

	comment, ok := item.(hnclient.Comment)
	require.True(t, ok)
	assert.NotEmpty(t, comment.Text)
	assert.Greater(t, comment.Parent, int64(0))
}

func TestIntegration_GetJobItem(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	item, err := client.GetItem(context.Background(), 192327)

	require.NoError(t, err)
	assert.Equal(t, hnclient.ItemTypeJob, item.GetType())

	job, ok := item.(hnclient.Job)
	require.True(t, ok)
	assert.NotEmpty(t, job.Title)
	assert.NotEmpty(t, job.Text)
}

func TestIntegration_GetPollItem(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	item, err := client.GetItem(context.Background(), 126809)

	require.NoError(t, err)
	assert.Equal(t, hnclient.ItemTypePoll, item.GetType())

	poll, ok := item.(hnclient.Poll)
	require.True(t, ok)
	assert.NotEmpty(t, poll.Title)
	assert.NotEmpty(t, poll.Parts)
}

func TestIntegration_GetPollOptionItem(t *testing.T) {
	client := hnclient.New(&http.Client{}, hnclient.URLV0)

	item, err := client.GetItem(context.Background(), 160705)

	require.NoError(t, err)
	assert.Equal(t, hnclient.ItemTypePollOption, item.GetType())

	pollOption, ok := item.(hnclient.PollOption)
	require.True(t, ok)
	assert.NotEmpty(t, pollOption.Text)
	assert.Greater(t, pollOption.Poll, int64(0))
}
