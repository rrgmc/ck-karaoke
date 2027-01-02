package flows_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

func (m *managed) Capabilities() flows.Capabilities { return flows.Capabilities{Requests: true} }
func (m *managed) Me(context.Context) flows.Me      { return m.me }
func (m *managed) SetName(_ context.Context, name string) error {
	m.did = append(m.did, "name "+name)
	return m.err
}
func (m *managed) Withdraw(_ context.Context, id string) error {
	m.did = append(m.did, "withdraw "+id)
	return m.err
}
func (m *managed) HostAllowed() bool                       { return m.info.Level == "host" }
func (m *managed) HostView(context.Context) flows.HostView { return m.host }
func (m *managed) HostAction(_ context.Context, action, id, value string) error {
	m.did = append(m.did, action+" "+id+value)
	return m.err
}

func TestMySongsSayWhereEachStands(t *testing.T) {
	f, m := steps(t)
	_, err := f.MySongs(t.Context())
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, err))
	assert.False(t, f.HasSinger())

	q := &managed{Machine: m, me: flows.Me{Name: "Ana", Accepting: true, Requests: []flows.MyRequest{
		{ID: "1", SongID: first, State: "queued", Position: 3},
		{ID: "2", SongID: unknownIDs, State: "waiting"},
		{ID: "3", SongID: tenth, State: "played"},
	}}}
	f.Backend = q
	mine, err := f.MySongs(t.Context())
	require.NoError(t, err)
	require.Len(t, mine.Requests, 3)
	assert.Equal(t, "in the queue, number 3", mine.Requests[0].StateText)
	assert.True(t, mine.Requests[0].CanWithdraw)
	assert.Equal(t, "Song 77", mine.Requests[1].Name)
	assert.Equal(t, "sung", mine.Requests[2].StateText)
	assert.False(t, mine.Requests[2].CanWithdraw)
	assert.Equal(t, "later", flows.RequestStateText(i18n.English, "later", 0))

	_, err = f.NameSinger(t.Context(), "")
	assert.Equal(t, flows.CodeNameEmpty, codeOf(t, err))
	said, err := f.NameSinger(t.Context(), " Bia ")
	require.NoError(t, err)
	assert.Equal(t, "Hello, Bia", said.Text)
	require.NoError(t, f.Withdraw(t.Context(), "1"))
	assert.Equal(t, []string{"name Bia", "withdraw 1"}, q.did)
}

func TestTheHostRunsTheEvening(t *testing.T) {
	f, m := steps(t)
	q := &managed{Machine: m, host: flows.HostView{Accepting: true,
		Waiting: []flows.HostRequest{{ID: "1", SongID: first, Singer: "Ana"}},
		Singers: []flows.HostSinger{{ID: "a", Name: "Ana"}, {ID: "b", Phone: true}}}}
	f.Backend = q
	assert.False(t, f.HasHost())
	_, err := f.Evening(t.Context())
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, err))
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, f.HostAction(t.Context(), "reset", "", "")))

	q.info.Level = "host"
	e, err := f.Evening(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "ANCHORS IN MY COFFEE", e.Waiting[0].Name)
	assert.Equal(t, "No name yet", e.Singers[1].Shown)

	assert.Equal(t, flows.CodeNameEmpty, codeOf(t, f.HostAction(t.Context(), "add-singer", "", " ")))
	require.NoError(t, f.HostAction(t.Context(), "add-singer", "", " Leo "))
	assert.Equal(t, []string{"add-singer Leo"}, q.did)

	q.host = flows.HostView{Err: flows.ErrQueueManager}
	e, err = f.Evening(t.Context())
	require.NoError(t, err)
	assert.Equal(t, flows.CodeQueueManager, e.Problem.Code)
	assert.NotNil(t, e.Waiting)
}
