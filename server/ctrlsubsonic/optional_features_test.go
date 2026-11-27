package ctrlsubsonic

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"go.senan.xyz/gonic/db"
	"go.senan.xyz/gonic/server/ctrlsubsonic/specidpaths"
)

func TestDisabledFeatureLists(t *testing.T) {
	t.Parallel()
	c := &Controller{}
	r := httptest.NewRequest("GET", "/", nil)

	playlists := c.ServeGetPlaylists(r)
	require.Nil(t, playlists.Error)
	require.NotNil(t, playlists.Playlists)
	require.NotNil(t, playlists.Playlists.List)
	require.Empty(t, playlists.Playlists.List)

	podcasts := c.ServeGetPodcasts(r)
	require.Nil(t, podcasts.Error)
	require.NotNil(t, podcasts.Podcasts)
	require.Empty(t, podcasts.Podcasts.List)

	newest := c.ServeGetNewestPodcasts(r)
	require.Nil(t, newest.Error)
	require.NotNil(t, newest.NewestPodcasts)
	require.Empty(t, newest.NewestPodcasts.List)
}

func TestDisabledFeatureActions(t *testing.T) {
	t.Parallel()
	c := &Controller{}
	for name, handler := range map[string]handlerSubsonic{
		"getPlaylist":            c.ServeGetPlaylist,
		"createPlaylist":         c.ServeCreateOrUpdatePlaylist,
		"updatePlaylist":         c.ServeUpdatePlaylist,
		"deletePlaylist":         c.ServeDeletePlaylist,
		"downloadPodcastEpisode": c.ServeDownloadPodcastEpisode,
		"createPodcastChannel":   c.ServeCreatePodcastChannel,
		"refreshPodcasts":        c.ServeRefreshPodcasts,
		"deletePodcastChannel":   c.ServeDeletePodcastChannel,
		"deletePodcastEpisode":   c.ServeDeletePodcastEpisode,
	} {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/"+name, nil)
			response := handler(r)
			require.NotNil(t, response.Error)
			require.Contains(t, response.Error.Message, "disabled")
		})
	}

	w, r := makeHTTPMock(url.Values{"id": {playlistIDEncode("1/test.m3u").String()}}, &db.User{})
	response := c.ServeGetCoverArt(w, r)
	require.NotNil(t, response.Error)
	require.Contains(t, response.Error.Message, "playlists are disabled")
}

func TestPlaylistWithoutPodcasts(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.contr.podcastsPath = ""
	f.contr.podcasts = nil

	var track db.Track
	require.NoError(t, f.dbc.Preload("Album").First(&track, f.trackAB1.ID).Error)
	id, err := specidpaths.Lookup(f.dbc, MusicPaths(f.contr.musicPaths), "", track.AbsPath())
	require.NoError(t, err)
	require.Equal(t, track.SID(), id)

	_, r := makeHTTPMock(url.Values{
		"name": {"music only"}, "songId": {track.SID().String()},
	}, f.admin)
	response := f.contr.ServeCreateOrUpdatePlaylist(r)
	require.Nil(t, response.Error)
	require.NotNil(t, response.Playlist)
	require.Equal(t, 1, response.Playlist.SongCount)
	require.Equal(t, track.SID(), response.Playlist.List[0].ID)
}
