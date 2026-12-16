package youtube

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type stubRunner string

func (s stubRunner) Run(*Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(string(s))),
	}, nil
}

func TestListVideos_Statistics(t *testing.T) {
	runner := stubRunner(`{"items":[
		{"id":"a","statistics":{"viewCount":"1234567","likeCount":"9"}},
		{"id":"b","statistics":{}},
		{"id":"c"}]}`)

	res, err := ListVideos(runner, &ListVideoParams{
		Parts: []ListVideoParamsPart{ListVideoParamsPartStatistics},
	})
	require.NoError(t, err)
	require.Len(t, res.Items, 3)
	require.NotNil(t, res.Items[0].Statistics)
	require.Equal(t, "1234567", res.Items[0].Statistics.ViewCount)
	require.NotNil(t, res.Items[1].Statistics)
	require.Empty(t, res.Items[1].Statistics.ViewCount)
	require.Nil(t, res.Items[2].Statistics)
}
