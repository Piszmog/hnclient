package hnclient_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Piszmog/hnclient"
)

func TestClient_GetItem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		itemID         int64
		mockResponse   string
		mockStatusCode int
		mockDelay      time.Duration
		expectedItem   hnclient.Item
		expectedError  string
		setupContext   func() context.Context
	}{
		{
			name:           "successful story retrieval",
			itemID:         8863,
			mockResponse:   `{"by":"dhouston","descendants":71,"id":8863,"kids":[8952,9224,8917,8884,8887,8943,8869,8958,9005,9671,8940,9067,8908,9055,8865,8881,8872,8873,8955,10403,8903,8928,9125,8998,8901,8902,8907,8894,8878,8870,8980,8934,8876],"score":111,"time":1175714200,"title":"My YC app: Dropbox - Throw away your USB drive","type":"story","url":"http://www.getdropbox.com/u/2/screencast.html"}`,
			mockStatusCode: 200,
			expectedItem: hnclient.Story{
				BaseItem: hnclient.BaseItem{
					By:   "dhouston",
					ID:   8863,
					Time: hnclient.UnixTime(time.Unix(1175714200, 0)),
					Type: hnclient.ItemTypeStory,
				},
				Descendants: 71,
				Kids:        []int64{8952, 9224, 8917, 8884, 8887, 8943, 8869, 8958, 9005, 9671, 8940, 9067, 8908, 9055, 8865, 8881, 8872, 8873, 8955, 10403, 8903, 8928, 9125, 8998, 8901, 8902, 8907, 8894, 8878, 8870, 8980, 8934, 8876},
				Score:       111,
				Title:       "My YC app: Dropbox - Throw away your USB drive",
				URL:         "http://www.getdropbox.com/u/2/screencast.html",
			},
		},
		{
			name:           "successful comment retrieval",
			itemID:         2921983,
			mockResponse:   `{"by":"norvig","id":2921983,"kids":[2922097,2922429,2924562,2922709,2922573,2922140,2922141],"parent":2921506,"text":"Aw shucks, guys ... you make me blush with your compliments.<p>Tell you what, Ill make a deal: I'll keep writing if you keep reading. K?","time":1314211127,"type":"comment"}`,
			mockStatusCode: 200,
			expectedItem: hnclient.Comment{
				BaseItem: hnclient.BaseItem{
					By:   "norvig",
					ID:   2921983,
					Time: hnclient.UnixTime(time.Unix(1314211127, 0)),
					Type: hnclient.ItemTypeComment,
				},
				Kids:   []int64{2922097, 2922429, 2924562, 2922709, 2922573, 2922140, 2922141},
				Parent: 2921506,
				Text:   "Aw shucks, guys ... you make me blush with your compliments.<p>Tell you what, Ill make a deal: I'll keep writing if you keep reading. K?",
			},
		},
		{
			name:           "successful job retrieval",
			itemID:         192327,
			mockResponse:   `{"by":"justin","id":192327,"score":6,"text":"Justin.tv is the biggest live video site online. We serve hundreds of thousands of video streams a day, and have supported up to 50k live concurrent viewers on a single channel.<p>There are a lot of pieces that fit together to make this work: capturing, encoding, transcoding, broadcasting, scaling, retrieving, displaying, etc. You could be working on any piece of this.<p>Apply at <a href=\"http://justin.tv/jobs\" rel=\"nofollow\">http://justin.tv/jobs</a>","time":1210981217,"title":"Justin.tv is looking for a Lead Flash Video Developer","type":"job"}`,
			mockStatusCode: 200,
			expectedItem: hnclient.Job{
				BaseItem: hnclient.BaseItem{
					By:   "justin",
					ID:   192327,
					Time: hnclient.UnixTime(time.Unix(1210981217, 0)),
					Type: hnclient.ItemTypeJob,
				},
				Score: 6,
				Text:  "Justin.tv is the biggest live video site online. We serve hundreds of thousands of video streams a day, and have supported up to 50k live concurrent viewers on a single channel.<p>There are a lot of pieces that fit together to make this work: capturing, encoding, transcoding, broadcasting, scaling, retrieving, displaying, etc. You could be working on any piece of this.<p>Apply at <a href=\"http://justin.tv/jobs\" rel=\"nofollow\">http://justin.tv/jobs</a>",
				Title: "Justin.tv is looking for a Lead Flash Video Developer",
			},
		},
		{
			name:           "successful poll retrieval",
			itemID:         126809,
			mockResponse:   `{"by":"pg","descendants":54,"id":126809,"kids":[126822,126823,126993,126824,126934,127411,126888,127681,126818,126816,126814,126812,126918,126820,126817,126977],"parts":[126810,126811,126812],"score":46,"text":"","time":1204403652,"title":"Poll: What would happen if News.YC had explicit support for polls?","type":"poll"}`,
			mockStatusCode: 200,
			expectedItem: hnclient.Poll{
				BaseItem: hnclient.BaseItem{
					By:   "pg",
					ID:   126809,
					Time: hnclient.UnixTime(time.Unix(1204403652, 0)),
					Type: hnclient.ItemTypePoll,
				},
				Descendants: 54,
				Kids:        []int64{126822, 126823, 126993, 126824, 126934, 127411, 126888, 127681, 126818, 126816, 126814, 126812, 126918, 126820, 126817, 126977},
				Parts:       []int64{126810, 126811, 126812},
				Score:       46,
				Text:        "",
				Title:       "Poll: What would happen if News.YC had explicit support for polls?",
			},
		},
		{
			name:           "successful pollopt retrieval",
			itemID:         160705,
			mockResponse:   `{"by":"pg","id":160705,"poll":160704,"score":335,"text":"Yes, ban them; I'm tired of seeing Valleywag stories on News.YC.","time":1207886576,"type":"pollopt"}`,
			mockStatusCode: 200,
			expectedItem: hnclient.PollOption{
				BaseItem: hnclient.BaseItem{
					By:   "pg",
					ID:   160705,
					Time: hnclient.UnixTime(time.Unix(1207886576, 0)),
					Type: hnclient.ItemTypePollOption,
				},
				Poll:  160704,
				Score: 335,
				Text:  "Yes, ban them; I'm tired of seeing Valleywag stories on News.YC.",
			},
		},
		{
			name:          "null response (item not found)",
			itemID:        999999999,
			mockResponse:  `null`,
			expectedError: "invalid item type: ",
		},
		{
			name:          "empty response",
			itemID:        123,
			mockResponse:  ``,
			expectedError: "unexpected end of JSON input",
		},
		{
			name:           "invalid JSON response",
			itemID:         123,
			mockResponse:   `{invalid json}`,
			mockStatusCode: 200,
			expectedError:  "invalid character",
		},
		{
			name:           "unknown item type",
			itemID:         123,
			mockResponse:   `{"id":123,"type":"unknown","title":"Test"}`,
			mockStatusCode: 200,
			expectedError:  "invalid item type: unknown",
		},
		{
			name:         "context timeout",
			itemID:       123,
			mockResponse: `{"id":123,"type":"story","title":"Test"}`,
			mockDelay:    time.Second,
			setupContext: func() context.Context {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
				t.Cleanup(cancel)
				return ctx
			},
			expectedError: "context deadline exceeded",
		},
		{
			name:         "context canceled",
			itemID:       123,
			mockResponse: `{"id":123,"type":"story","title":"Test"}`,
			setupContext: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			},
			expectedError: "context canceled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.mockDelay > 0 {
					time.Sleep(tt.mockDelay)
				}

				expectedPath := "/item/" + strconv.FormatInt(tt.itemID, 10) + ".json"
				if !strings.HasSuffix(r.URL.Path, expectedPath) {
					t.Errorf("Expected path to end with %s, got %s", expectedPath, r.URL.Path)
				}

				if tt.mockStatusCode != 0 {
					w.WriteHeader(tt.mockStatusCode)
				}
				_, _ = w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := hnclient.New(server.Client(), server.URL)

			ctx := context.Background()
			if tt.setupContext != nil {
				ctx = tt.setupContext()
			}

			item, err := client.GetItem(ctx, tt.itemID)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, item)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedItem, item)
			}
		})
	}
}

func TestClient_GetUser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		userID         string
		mockResponse   string
		mockStatusCode int
		expectedUser   hnclient.User
		expectedError  string
		setupContext   func() context.Context
	}{
		{
			name:           "successful user retrieval",
			userID:         "jl",
			mockResponse:   `{"about":"This is a test about.","created":1173923446,"id":"jl","karma":2937,"submitted":[8265435,8168423,8090946,8090326,7699907,7637962,7596179,7596163,7594569,7562135,7562111,7494708,7494171,7488093,7444860,7327817,7280290,7278694,7097557,7097546,7097254,7052857,7039484,6987273,6649999,6649706,6629560,6609127,6327951,6225810,6111999,5580079,5112008,4907948,4901821,4700469,4678919,3779193,3711380,3701405,3627981,3473004,3473000,3457006,3422158,3136701,2943046,2794646,2482737,2425640,2411925,2408077,2407992,2407940,2278689,2220295,2144918,2144852,1875323,1875295,1857397,1839737,1809010,1788048,1780681,1721745,1676227,1654023,1651449,1641019,1631985,1618759,1522978,1499641,1441290,1440993,1436440,1430510,1430208,1385525,1384917,1370453,1346118,1309968,1305415,1305037,1276771,1270981,1233287,1211456,1210688,1210682,1194189,1193914,1191653,1190766,1190319,1189925,1188455,1188177,1185884,1165649,1164314,1160048,1159156,1158865,1150900,1115326,933897,924932,915620,911493,860618,825031,823918,821745,804479,802721,800902,796618,786286,764412,764325,642566,642564,587821,575744,547504,532055,521067,492164,491979,383935,383933,383930,383927,375462,263479,258389,250751,245140,243472,237445,229393,226797,225536,225483,225426,221084,213940,213342,211238,210099,210007,209913,209908,209904,209903,170904,165850,161566,158388,158305,158294,156235,151097,148566,146948,136968,134656,133455,129765,126740,122101,122100,120867,120492,115999]}`,
			mockStatusCode: 200,
			expectedUser: hnclient.User{
				About:     "This is a test about.",
				Created:   hnclient.UnixTime(time.Unix(1173923446, 0)),
				ID:        "jl",
				Karma:     2937,
				Submitted: []int64{8265435, 8168423, 8090946, 8090326, 7699907, 7637962, 7596179, 7596163, 7594569, 7562135, 7562111, 7494708, 7494171, 7488093, 7444860, 7327817, 7280290, 7278694, 7097557, 7097546, 7097254, 7052857, 7039484, 6987273, 6649999, 6649706, 6629560, 6609127, 6327951, 6225810, 6111999, 5580079, 5112008, 4907948, 4901821, 4700469, 4678919, 3779193, 3711380, 3701405, 3627981, 3473004, 3473000, 3457006, 3422158, 3136701, 2943046, 2794646, 2482737, 2425640, 2411925, 2408077, 2407992, 2407940, 2278689, 2220295, 2144918, 2144852, 1875323, 1875295, 1857397, 1839737, 1809010, 1788048, 1780681, 1721745, 1676227, 1654023, 1651449, 1641019, 1631985, 1618759, 1522978, 1499641, 1441290, 1440993, 1436440, 1430510, 1430208, 1385525, 1384917, 1370453, 1346118, 1309968, 1305415, 1305037, 1276771, 1270981, 1233287, 1211456, 1210688, 1210682, 1194189, 1193914, 1191653, 1190766, 1190319, 1189925, 1188455, 1188177, 1185884, 1165649, 1164314, 1160048, 1159156, 1158865, 1150900, 1115326, 933897, 924932, 915620, 911493, 860618, 825031, 823918, 821745, 804479, 802721, 800902, 796618, 786286, 764412, 764325, 642566, 642564, 587821, 575744, 547504, 532055, 521067, 492164, 491979, 383935, 383933, 383930, 383927, 375462, 263479, 258389, 250751, 245140, 243472, 237445, 229393, 226797, 225536, 225483, 225426, 221084, 213940, 213342, 211238, 210099, 210007, 209913, 209908, 209904, 209903, 170904, 165850, 161566, 158388, 158305, 158294, 156235, 151097, 148566, 146948, 136968, 134656, 133455, 129765, 126740, 122101, 122100, 120867, 120492, 115999},
			},
		},
		{
			name:         "user not found (null response)",
			userID:       "nonexistentuser",
			mockResponse: `null`,
			expectedUser: hnclient.User{},
		},
		{
			name:           "invalid JSON response",
			userID:         "testuser",
			mockResponse:   `{invalid json}`,
			mockStatusCode: 200,
			expectedError:  "invalid character",
		},
		{
			name:         "context canceled",
			userID:       "testuser",
			mockResponse: `{"id":"testuser","karma":100}`,
			setupContext: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			},
			expectedError: "context canceled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				expectedPath := "/user/" + tt.userID + ".json"
				assert.Equal(t, expectedPath, r.URL.Path)

				if tt.mockStatusCode != 0 {
					w.WriteHeader(tt.mockStatusCode)
				}
				_, _ = w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := hnclient.New(server.Client(), server.URL)

			ctx := context.Background()
			if tt.setupContext != nil {
				ctx = tt.setupContext()
			}

			user, err := client.GetUser(ctx, tt.userID)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Equal(t, hnclient.User{}, user)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedUser, user)
			}
		})
	}
}

func TestClient_GetMaxItem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		mockResponse   string
		mockStatusCode int
		expectedMaxID  int64
		expectedError  string
		setupContext   func() context.Context
	}{
		{
			name:          "successful max item retrieval",
			mockResponse:  `37001200`,
			expectedMaxID: 37001200,
		},
		{
			name:          "invalid JSON for number parsing",
			mockResponse:  `{"error":"server error"}`,
			expectedError: "invalid syntax",
		},
		{
			name:          "invalid number format",
			mockResponse:  `not_a_number`,
			expectedError: "invalid syntax",
		},
		{
			name:          "empty response",
			mockResponse:  ``,
			expectedError: "invalid syntax",
		},
		{
			name:         "context canceled",
			mockResponse: `37001200`,
			setupContext: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			},
			expectedError: "context canceled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/maxitem.json", r.URL.Path)

				if tt.mockStatusCode != 0 {
					w.WriteHeader(tt.mockStatusCode)
				}
				_, _ = w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := hnclient.New(server.Client(), server.URL)

			ctx := context.Background()
			if tt.setupContext != nil {
				ctx = tt.setupContext()
			}

			maxID, err := client.GetMaxItem(ctx)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Equal(t, int64(0), maxID)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedMaxID, maxID)
			}
		})
	}
}

func TestClient_GetTopStories(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		mockResponse    string
		mockStatusCode  int
		expectedStories []int64
		expectedError   string
		setupContext    func() context.Context
	}{
		{
			name:            "successful top stories retrieval",
			mockResponse:    `[37000123,37000122,37000121,37000120,37000119]`,
			expectedStories: []int64{37000123, 37000122, 37000121, 37000120, 37000119},
		},
		{
			name:            "empty stories array",
			mockResponse:    `[]`,
			expectedStories: []int64{},
		},
		{
			name:          "invalid JSON for array parsing",
			mockResponse:  `{"error":"server error"}`,
			expectedError: "cannot unmarshal object into Go value of type []int64",
		},
		{
			name:          "invalid JSON response",
			mockResponse:  `[invalid json}`,
			expectedError: "invalid character",
		},
		{
			name:         "context canceled",
			mockResponse: `[37000123,37000122]`,
			setupContext: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			},
			expectedError: "context canceled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/topstories.json", r.URL.Path)

				if tt.mockStatusCode != 0 {
					w.WriteHeader(tt.mockStatusCode)
				}
				_, _ = w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := hnclient.New(server.Client(), server.URL)

			ctx := context.Background()
			if tt.setupContext != nil {
				ctx = tt.setupContext()
			}

			stories, err := client.GetTopStories(ctx)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, stories)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedStories, stories)
			}
		})
	}
}

func TestClient_GetAskStories(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		mockResponse    string
		mockStatusCode  int
		expectedStories []int64
		expectedError   string
	}{
		{
			name:            "successful ask stories retrieval",
			mockResponse:    `[37000100,37000099,37000098]`,
			expectedStories: []int64{37000100, 37000099, 37000098},
		},
		{
			name:            "empty stories array",
			mockResponse:    `[]`,
			expectedStories: []int64{},
		},
		{
			name:          "invalid JSON for array parsing",
			mockResponse:  `{"error":"server error"}`,
			expectedError: "cannot unmarshal object into Go value of type []int64",
		},
		{
			name:          "invalid JSON response",
			mockResponse:  `[invalid json}`,
			expectedError: "invalid character",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/askstories.json", r.URL.Path)

				if tt.mockStatusCode != 0 {
					w.WriteHeader(tt.mockStatusCode)
				}
				_, _ = w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := hnclient.New(server.Client(), server.URL)
			stories, err := client.GetAskStories(context.Background())

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, stories)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedStories, stories)
			}
		})
	}
}

func TestClient_GetShowStories(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		mockResponse    string
		mockStatusCode  int
		expectedStories []int64
		expectedError   string
	}{
		{
			name:            "successful show stories retrieval",
			mockResponse:    `[37000200,37000199,37000198]`,
			expectedStories: []int64{37000200, 37000199, 37000198},
		},
		{
			name:            "empty stories array",
			mockResponse:    `[]`,
			expectedStories: []int64{},
		},
		{
			name:          "invalid JSON for array parsing",
			mockResponse:  `{"error":"server error"}`,
			expectedError: "cannot unmarshal object into Go value of type []int64",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/showstories.json", r.URL.Path)

				if tt.mockStatusCode != 0 {
					w.WriteHeader(tt.mockStatusCode)
				}
				_, _ = w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := hnclient.New(server.Client(), server.URL)
			stories, err := client.GetShowStories(context.Background())

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, stories)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedStories, stories)
			}
		})
	}
}

func TestClient_GetJobStories(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		mockResponse    string
		mockStatusCode  int
		expectedStories []int64
		expectedError   string
	}{
		{
			name:            "successful job stories retrieval",
			mockResponse:    `[37000300,37000299,37000298]`,
			expectedStories: []int64{37000300, 37000299, 37000298},
		},
		{
			name:            "empty stories array",
			mockResponse:    `[]`,
			expectedStories: []int64{},
		},
		{
			name:          "invalid JSON for array parsing",
			mockResponse:  `{"error":"server error"}`,
			expectedError: "cannot unmarshal object into Go value of type []int64",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/jobstories.json", r.URL.Path)

				if tt.mockStatusCode != 0 {
					w.WriteHeader(tt.mockStatusCode)
				}
				_, _ = w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := hnclient.New(server.Client(), server.URL)
			stories, err := client.GetJobStories(context.Background())

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, stories)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedStories, stories)
			}
		})
	}
}

func TestClient_GetUpdates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		mockResponse    string
		mockStatusCode  int
		expectedUpdates hnclient.Updates
		expectedError   string
		setupContext    func() context.Context
	}{
		{
			name:         "successful updates retrieval",
			mockResponse: `{"items":[8423305,8420805,8423379,8422504,8423178,8423336,8422717,8417484,8423378,8423300,8422572,8422963,8423367,8422471,8423348,8423075,8423374,8423151,8423136,8423277,8422589,8422697,8422971],"profiles":["thefox","mdda","plinkplonk","GBond","rqebmm","neom","arram","mcmancini","metachris","DubiousPusher","donatj","lvh"]}`,
			expectedUpdates: hnclient.Updates{
				Items:    []int64{8423305, 8420805, 8423379, 8422504, 8423178, 8423336, 8422717, 8417484, 8423378, 8423300, 8422572, 8422963, 8423367, 8422471, 8423348, 8423075, 8423374, 8423151, 8423136, 8423277, 8422589, 8422697, 8422971},
				Profiles: []string{"thefox", "mdda", "plinkplonk", "GBond", "rqebmm", "neom", "arram", "mcmancini", "metachris", "DubiousPusher", "donatj", "lvh"},
			},
		},
		{
			name:         "empty updates",
			mockResponse: `{"items":[],"profiles":[]}`,
			expectedUpdates: hnclient.Updates{
				Items:    []int64{},
				Profiles: []string{},
			},
		},
		{
			name:            "server error (invalid JSON for struct)",
			mockResponse:    `{"error":"server error"}`,
			expectedUpdates: hnclient.Updates{},
		},
		{
			name:          "invalid JSON response",
			mockResponse:  `{invalid json}`,
			expectedError: "invalid character",
		},
		{
			name:         "context canceled",
			mockResponse: `{"items":[123],"profiles":["test"]}`,
			setupContext: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			},
			expectedError: "context canceled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/updates.json", r.URL.Path)

				if tt.mockStatusCode != 0 {
					w.WriteHeader(tt.mockStatusCode)
				}
				_, _ = w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := hnclient.New(server.Client(), server.URL)

			ctx := context.Background()
			if tt.setupContext != nil {
				ctx = tt.setupContext()
			}

			updates, err := client.GetUpdates(ctx)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Equal(t, hnclient.Updates{}, updates)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedUpdates, updates)
			}
		})
	}
}
