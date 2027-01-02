package flows

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/i18n"
)

func TestAKnownErrorHasACodeAndASentence(t *testing.T) {
	assert.Nil(t, Fail(i18n.English, nil))

	err := Fail(i18n.Portuguese, fmt.Errorf("creating a folder: %w", favorites.ErrNoName))
	assert.Equal(t, CodeFolderNoName, err.Code)
	assert.Equal(t, i18n.Portuguese.T("A folder needs a name."), err.Said)
	assert.ErrorIs(t, err, favorites.ErrNoName)
	assert.Equal(t, "creating a folder: a folder needs a name", err.Error())

	other := Fail(i18n.Portuguese, errors.New("disk full"))
	assert.Equal(t, CodeFailed, other.Code)
	assert.Equal(t, "disk full", other.Said)

	out, jerr := json.Marshal(other)
	require.NoError(t, jerr)
	assert.JSONEq(t, `{"code":"failed","said":"disk full"}`, string(out))
}

func TestEveryErrorCodeIsUsedOnce(t *testing.T) {
	seen := map[Code]bool{}
	for _, k := range knownErrors {
		assert.False(t, seen[k.code], "code %q names two errors", k.code)
		seen[k.code] = true
	}
}

func TestConnectionSaysWhyTheMachineIsAway(t *testing.T) {
	on := ConnectionOf(i18n.English, true, "192.0.2.1:19132", nil)
	assert.Equal(t, Connection{Online: true, Address: "192.0.2.1:19132",
		Title: "Connected", Hint: "Connected to the karaoke device"}, on)

	for _, tc := range []struct {
		err    error
		reason Reason
		said   string
		notice bool
	}{
		{client.ErrBusy, ReasonBusy, "Device busy", true},
		{ErrNoDevice, ReasonSearching, "Looking for a karaoke device", false},
		{ErrNoQueueManager, ReasonSearchingQueue, "Looking for the queue manager", false},
		{ErrQueueManager, ReasonQueueManager, "Queue manager unreachable — retrying 192.0.2.1", true},
		{ErrAway, ReasonAway, "not connected to the queue manager at 192.0.2.1", true},
		{ErrOffline, ReasonUnreachable, "Device unreachable — retrying 192.0.2.1", true},
		{nil, "", "Device offline — retrying 192.0.2.1", true},
	} {
		c := ConnectionOf(i18n.English, false, "192.0.2.1", tc.err)
		assert.False(t, c.Online)
		assert.Equal(t, tc.reason, c.Reason)
		assert.Contains(t, c.Said, tc.said)
		_, tell := ConnectionNotice(i18n.English, false, tc.err)
		assert.Equal(t, tc.notice, tell, "%v", tc.err)
	}
}
