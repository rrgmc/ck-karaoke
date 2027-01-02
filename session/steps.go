package session

import (
	"context"
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/queue/remote"
	"github.com/rrgmc/ck-karaoke/version"
)

// AppState is which app this is, and which screens it has now.
type AppState struct {
	Name    string `json:"name"`
	Backend string `json:"backend"`
	Version string `json:"version"`
	// Demo is set while the demo is open, and OffersDemo when there is one.
	Demo       bool `json:"demo"`
	OffersDemo bool `json:"offers_demo"`
	// HasMySongs and HasAccess are for an app that asks a queue manager, and
	// HasHost for one that holds the host's level there.
	HasMySongs bool `json:"has_my_songs"`
	HasAccess  bool `json:"has_access"`
	HasHost    bool `json:"has_host"`
	// Caps says which buttons the machine has.
	Caps flows.Capabilities `json:"caps"`
}

func (c *call) appState() AppState {
	backend := c.s.opts.Backend
	if backend == "" {
		backend = BackendUnit
	}
	return AppState{
		Name: c.AppName, Backend: backend, Version: version.Version,
		Demo: c.Caps().Demo, OffersDemo: backend == BackendUnit,
		HasMySongs: c.HasSinger(), HasAccess: c.HasSetup(), HasHost: c.HasHost(), Caps: c.Caps(),
	}
}

// App says which screens the app has now.
func (s *Session) App(ctx context.Context) (AppState, error) {
	return step(ctx, s, func(c *call) (AppState, error) { return c.appState(), nil })
}

// Connection is whether the machine is there. Wait a moment before showing a
// problem: an app that comes back to the front is offline for about a second.
func (s *Session) Connection(ctx context.Context) (flows.Connection, error) {
	return step(ctx, s, func(c *call) (flows.Connection, error) { return c.Flows.Connection(), nil })
}

// Connect uses the machine at an address that somebody typed, and stays with
// it, also while it does not answer. An empty address goes back to searching.
// Either way it starts at once, and Next tells how it went.
func (s *Session) Connect(ctx context.Context, address string) error {
	return act(ctx, s, func(c *call) error {
		address = strings.TrimSpace(address)
		if address != "" && !validAddress(s.opts.Backend, address) {
			return flows.ErrBadAddress
		}
		err := s.prefs.change(func(p *stored) { p.Address = address })
		if address == "" {
			address = s.opts.Address
		}
		s.real.app.Pin(address)
		s.out.put(KindPreferences, KindConnection)
		return err
	})
}

var hostName = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*\.?$`)

// validAddress reports whether an address can be a machine's: a host name or an
// IP address, with a port or without. A queue manager's may be a URL.
func validAddress(backend, address string) bool {
	if backend == BackendQueue {
		_, rest, ok := strings.Cut(remote.BaseURL(address), "://")
		if scheme, _, has := strings.Cut(address, "://"); !ok || has && scheme != "http" && scheme != "https" {
			return false
		}
		address = rest
	} else {
		address = client.WithDefaultPort(address)
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return false
	}
	return net.ParseIP(host) != nil || hostName.MatchString(host)
}

// Search looks for the machine now, and not after the next wait.
func (s *Session) Search(ctx context.Context) error {
	return act(ctx, s, func(*call) error { s.real.app.Search(); return nil })
}

// StartDemo opens the demo: a simulated machine with a song list and favorites
// of its own, which start anew once in each run of the app. Everything is told
// again. The real machine is still looked for.
func (s *Session) StartDemo(ctx context.Context) error {
	return act(ctx, s, func(c *call) error {
		if s.opts.Backend == BackendQueue {
			return flows.ErrUnsupported
		}
		s.opening.Lock()
		defer s.opening.Unlock()
		s.mu.Lock()
		made := s.demo != nil
		s.mu.Unlock()
		if !made {
			app, err := OpenDemo(filepath.Join(s.opts.Dir, "demo"), s.real.app.Name)
			if err != nil {
				return fmt.Errorf("opening the demo: %w", err)
			}
			d := s.newSide(app)
			d.start()
			s.mu.Lock()
			s.demo = d
			s.mu.Unlock()
		}
		s.useDemo(true)
		return nil
	})
}

// StopDemo goes back to the real machine and its data.
func (s *Session) StopDemo(ctx context.Context) error {
	return act(ctx, s, func(*call) error { s.useDemo(false); return nil })
}

func (s *Session) useDemo(on bool) {
	s.mu.Lock()
	changed := s.inDemo != on
	s.inDemo = on
	s.mu.Unlock()
	if changed {
		s.TellAll()
		s.active().ask()
	}
}

// SongList is how far the song list is.
type SongList struct {
	// Ready is set while there is one, with Songs songs. A screen reads its
	// rows again when it becomes set.
	Ready     bool   `json:"ready"`
	Songs     int    `json:"songs"`
	SongsText string `json:"songs_text"`
	// Demo is set for the demo's own song list. A screen that holds rows of the
	// other one drops them.
	Demo bool `json:"demo"`
	// Text says, while there is none, that it arrives or where it comes from.
	Text string `json:"text"`
	// Downloading is set while it arrives. Have and Total are the bytes so far
	// and in all. Total and Percent are zero while nobody knows how many.
	Downloading bool `json:"downloading"`
	Have        int  `json:"have"`
	Total       int  `json:"total"`
	Percent     int  `json:"percent"`
	// CanImport offers to take one from a file.
	CanImport bool `json:"can_import"`
	// Problem is why the last download failed, or nil.
	Problem *flows.Error `json:"problem"`
}

func (c *call) songList() SongList {
	st, settings := c.side.songs.State(), c.Settings()
	text := ""
	if !settings.HasSongs {
		text = flows.SongListText(c.Lang, c.s.opts.Backend == BackendQueue, st.Downloading)
	}
	return SongList{
		Ready: settings.HasSongs, Songs: settings.Songs.Songs, SongsText: settings.SongsText,
		Demo: c.Caps().Demo, Text: text,
		Downloading: st.Downloading, Have: st.Have, Total: st.Total, Percent: st.Percent,
		CanImport: !settings.HasSongs && c.side.songs.Path != "", Problem: flows.Fail(c.Lang, st.Err),
	}
}

// SongList says how far the song list is.
func (s *Session) SongList(ctx context.Context) (SongList, error) {
	return step(ctx, s, func(c *call) (SongList, error) { return c.songList(), nil })
}

// DownloadSongs downloads the song list when there is none, and returns at
// once. The session does that by itself when the machine answers, so this is
// for another attempt.
func (s *Session) DownloadSongs(ctx context.Context) error {
	return act(ctx, s, func(c *call) error { c.side.songs.Fetch(); return nil })
}

// ImportSongs takes the song list from a file, when there is none.
func (s *Session) ImportSongs(ctx context.Context, path string) (SongList, error) {
	return step(ctx, s, func(c *call) (SongList, error) {
		if err := c.side.songs.ImportFile(path); err != nil {
			return SongList{}, err
		}
		c.Songs = c.side.songs.Load()
		return c.songList(), nil
	})
}

// SongListFile is the path of the song list, to save a copy of it under the
// name flows.SongListName.
func (s *Session) SongListFile(ctx context.Context) (string, error) {
	return step(ctx, s, func(c *call) (string, error) { return c.Flows.SongListFile() })
}

// Browse reads one part of a list.
func (s *Session) Browse(ctx context.Context, request flows.BrowseRequest) (flows.Browse, error) {
	return step(ctx, s, func(c *call) (flows.Browse, error) { return c.Flows.Browse(c.ctx, request) })
}

// Place is where the song list was left, or its start.
func (s *Session) Place(ctx context.Context) (Place, error) {
	return step(ctx, s, func(c *call) (Place, error) {
		language := c.DefaultLanguageID(c.ctx)
		c.side.mu.Lock()
		defer c.side.mu.Unlock()
		return c.side.place.place(language, time.Now()), nil
	})
}

// KeepPlace keeps where the song list is, for Place. Call it when the list goes
// out of sight, or its filters change. row is the first row on the screen. The
// demo's place ends with the app.
func (s *Session) KeepPlace(ctx context.Context, request flows.BrowseRequest, row int) error {
	return act(ctx, s, func(c *call) error {
		c.side.mu.Lock()
		place := c.side.place.kept(request, row, time.Now())
		c.side.place = place
		c.side.mu.Unlock()
		if c.side != s.real {
			return nil
		}
		return s.prefs.change(func(p *stored) { p.Place = place })
	})
}

// YouTubeLink is the address of a YouTube search for a song, for the system to
// open. The machine has no part in it.
func (s *Session) YouTubeLink(artist, title string) string { return flows.YouTubeURL(artist, title) }

// SongAction is one of a song's buttons.
type SongAction string

const (
	// SongReserve puts the song at the end of the queue, and SongReserveTop at
	// its start. SongPlay plays it at once, and SongRemove takes it out of the
	// queue.
	SongReserve    SongAction = "reserve"
	SongReserveTop SongAction = "reserve-top"
	SongPlay       SongAction = "play"
	SongRemove     SongAction = "remove"
	// SongRequest asks the queue manager for the song, for this phone's singer.
	SongRequest SongAction = "request"
)

// SongAction runs one of a song's buttons. A machine that did not confirm the
// command is no error: the answer says so.
func (s *Session) SongAction(ctx context.Context, action SongAction, songID string) (flows.SongDone, error) {
	return step(ctx, s, func(c *call) (flows.SongDone, error) {
		out, err := c.Flows.SongAction(c.ctx, string(action), songID)
		c.side.refreshQueue()
		c.side.ask()
		return out, err
	})
}

// Queue is the songs that wait. It asks the machine for them as well, and Next
// tells the answer.
func (s *Session) Queue(ctx context.Context) (flows.QueueList, error) {
	return step(ctx, s, func(c *call) (flows.QueueList, error) {
		c.side.refreshQueue()
		return c.Flows.Queue(c.ctx), nil
	})
}

// EntryAction is one of a queue entry's buttons.
type EntryAction string

const (
	EntryUp     EntryAction = "up"
	EntryDown   EntryAction = "down"
	EntryRemove EntryAction = "remove"
)

// EntryAction moves a queue entry by one place, or removes it, and answers with
// the queue. A move on a unit takes seconds, and works only while a song plays.
func (s *Session) EntryAction(ctx context.Context, action EntryAction, entryID string) (flows.QueueList, error) {
	return step(ctx, s, func(c *call) (flows.QueueList, error) {
		err := c.Flows.EntryAction(c.ctx, string(action), entryID)
		// A unit adds a moved song back at the end of the action, and the queue
		// that it sent last may be from before that.
		c.side.refreshQueue()
		c.side.mark(KindQueue)
		c.side.ask()
		if err != nil {
			return flows.QueueList{}, err
		}
		return c.Flows.Queue(c.ctx), nil
	})
}

// Now is what plays now.
func (s *Session) Now(ctx context.Context) (flows.Now, error) {
	return step(ctx, s, func(c *call) (flows.Now, error) { return c.Flows.Now(c.ctx), nil })
}

// Control is a transport or mixer action.
type Control string

const (
	ControlPause  Control = "pause"
	ControlStop   Control = "stop"
	ControlNext   Control = "next"
	ControlSkip   Control = "skip"
	ControlRepeat Control = "repeat"
	ControlMelody Control = "melody"
	// The key and the tempo move by the amount.
	ControlKey        Control = "key"
	ControlTempo      Control = "tempo"
	ControlResetKey   Control = "reset-key"
	ControlResetTempo Control = "reset-tempo"
	// The volumes are set to the amount. ControlReverb is the echo.
	ControlVolume Control = "volume"
	ControlMic    Control = "mic"
	ControlReverb Control = "reverb"
)

// Control runs a transport or mixer action, and answers with the new state. Only
// the key, the tempo and the volumes use amount, and only the microphone's volume
// uses mic, which is 1 or 2. Presses run one after the other.
func (s *Session) Control(ctx context.Context, action Control, amount, mic int) (flows.Now, error) {
	return step(ctx, s, func(c *call) (flows.Now, error) {
		c.side.pressing.Lock()
		defer c.side.pressing.Unlock()
		defer c.side.mark(KindNow)
		return c.Flows.Control(c.ctx, string(action), amount, mic)
	})
}

// Mixer is a mixer control with steps.
type Mixer string

const (
	MixerKey    Mixer = "key"
	MixerTempo  Mixer = "tempo"
	MixerVolume Mixer = "volume"
	MixerMic    Mixer = "mic"
	// MixerReverb is the echo.
	MixerReverb Mixer = "reverb"
)

// Nudge moves one mixer control by one step, up for a direction above zero and
// down otherwise. At the end of its range it stays there.
func (s *Session) Nudge(ctx context.Context, control Mixer, direction, mic int) (flows.Now, error) {
	return step(ctx, s, func(c *call) (flows.Now, error) {
		c.side.pressing.Lock()
		defer c.side.pressing.Unlock()
		defer c.side.mark(KindNow)
		return c.Flows.Nudge(c.ctx, string(control), direction, mic)
	})
}

// Filed is the answer to a change of the favorites.
type Filed struct {
	Said flows.Said `json:"said"`
	// Folder is the one that was made or renamed, and zero otherwise.
	Folder favorites.Folder `json:"folder"`
	// Picker is the folder picker as it is now, for a change that named a song.
	Picker *flows.Picker `json:"picker"`
}

// filed finishes a change of the favorites: the stars on the other screens may
// differ now.
func (c *call) filed(out Filed, songID int, err error) (Filed, error) {
	if err != nil {
		return Filed{}, err
	}
	c.favoritesChanged()
	if songID != 0 {
		picker, err := c.Flows.FolderPicker(c.ctx, songID)
		if err != nil {
			return Filed{}, err
		}
		out.Picker = &picker
	}
	return out, nil
}

func (c *call) favoritesChanged() {
	c.side.mark(KindNow, KindQueue)
	c.side.ask()
}

// FolderPicker reads the folders that a song can be filed in.
func (s *Session) FolderPicker(ctx context.Context, songID int) (flows.Picker, error) {
	return step(ctx, s, func(c *call) (flows.Picker, error) { return c.Flows.FolderPicker(c.ctx, songID) })
}

// ToggleFavorite files a song into a folder, or takes it out.
func (s *Session) ToggleFavorite(ctx context.Context, folderID, songID int) (Filed, error) {
	return step(ctx, s, func(c *call) (Filed, error) {
		said, err := c.Flows.ToggleFavorite(c.ctx, folderID, songID)
		return c.filed(Filed{Said: said}, songID, err)
	})
}

// RemoveFavorite takes a song out of a folder.
func (s *Session) RemoveFavorite(ctx context.Context, folderID, songID int) (Filed, error) {
	return step(ctx, s, func(c *call) (Filed, error) {
		said, err := c.Flows.RemoveFavorite(c.ctx, folderID, songID)
		return c.filed(Filed{Said: said}, songID, err)
	})
}

// CreateFolder makes a folder. A songID other than zero answers with that
// song's folder picker; the song is not filed.
func (s *Session) CreateFolder(ctx context.Context, name string, songID int) (Filed, error) {
	return step(ctx, s, func(c *call) (Filed, error) {
		folder, said, err := c.Flows.CreateFolder(c.ctx, name)
		return c.filed(Filed{Said: said, Folder: folder}, songID, err)
	})
}

// RenameFolder renames a folder.
func (s *Session) RenameFolder(ctx context.Context, folderID int, name string) (Filed, error) {
	return step(ctx, s, func(c *call) (Filed, error) {
		said, err := c.Flows.RenameFolder(c.ctx, folderID, name)
		if err != nil {
			return Filed{}, err
		}
		folder, err := c.Favorites.Folder(c.ctx, folderID)
		return c.filed(Filed{Said: said, Folder: folder}, 0, err)
	})
}

// DeleteFolder deletes a folder with what is filed in it, in an app that allows
// it.
func (s *Session) DeleteFolder(ctx context.Context, folderID int) (Filed, error) {
	return step(ctx, s, func(c *call) (Filed, error) {
		said, err := c.Flows.DeleteFolder(c.ctx, folderID)
		return c.filed(Filed{Said: said}, 0, err)
	})
}

// FolderCode makes the code and the QR code of a folder.
func (s *Session) FolderCode(ctx context.Context, folderID int) (flows.FolderCode, error) {
	return step(ctx, s, func(c *call) (flows.FolderCode, error) {
		folder, err := c.Favorites.Folder(c.ctx, folderID)
		if err != nil {
			return flows.FolderCode{}, err
		}
		return c.Flows.FolderCode(c.ctx, folder)
	})
}

// ReadCode says what a scanned or typed code holds, and where its songs could
// go. Nothing is written.
func (s *Session) ReadCode(ctx context.Context, code string) (flows.ReadCode, error) {
	return step(ctx, s, func(c *call) (flows.ReadCode, error) { return c.Flows.ReadCode(c.ctx, code) })
}

// MergeCode adds the songs of a code to a folder, or with a folderID of zero to
// the folder that the code names, which is made when there is none.
func (s *Session) MergeCode(ctx context.Context, code string, folderID int) (flows.Merged, error) {
	return step(ctx, s, func(c *call) (flows.Merged, error) {
		defer c.favoritesChanged()
		if folderID == 0 {
			return c.Flows.MergeCodeAsNew(c.ctx, code)
		}
		return c.Flows.MergeCode(c.ctx, code, folderID)
	})
}

// BackupContents is what a backup would hold now.
func (s *Session) BackupContents(ctx context.Context) (flows.BackupContents, error) {
	return step(ctx, s, func(c *call) (flows.BackupContents, error) { return c.Flows.BackupContents(c.ctx) })
}

// WriteBackup makes the backup file of every folder.
func (s *Session) WriteBackup(ctx context.Context) (flows.BackupFile, error) {
	return step(ctx, s, func(c *call) (flows.BackupFile, error) { return c.Flows.WriteBackup(c.ctx) })
}

// ReadBackup says what a backup file holds. Nothing is written.
func (s *Session) ReadBackup(ctx context.Context, content string) (flows.BackupRead, error) {
	return step(ctx, s, func(c *call) (flows.BackupRead, error) { return c.Flows.ReadBackup(content) })
}

// RestoreBackup adds what a backup file holds. Nothing is removed.
func (s *Session) RestoreBackup(ctx context.Context, content string) (flows.Restored, error) {
	return step(ctx, s, func(c *call) (flows.Restored, error) {
		defer c.favoritesChanged()
		return c.Flows.RestoreBackup(c.ctx, content)
	})
}

// SendFolder makes what the other app on this phone receives to add a folder.
func (s *Session) SendFolder(ctx context.Context, folderID int) (flows.Transfer, error) {
	return step(ctx, s, func(c *call) (flows.Transfer, error) {
		folder, err := c.Favorites.Folder(c.ctx, folderID)
		if err != nil {
			return flows.Transfer{}, err
		}
		return c.Flows.SendFolder(c.ctx, folder)
	})
}

// SendBackup makes what the other app on this phone receives to add every
// folder.
func (s *Session) SendBackup(ctx context.Context) (flows.Transfer, error) {
	return step(ctx, s, func(c *call) (flows.Transfer, error) { return c.Flows.SendBackup(c.ctx) })
}

// Received is what the other app sent, to ask before adding it. One field is
// set.
type Received struct {
	// Folder is for MergeCode, with its Code.
	Folder *flows.ReadCode `json:"folder"`
	// Backup is for RestoreBackup, with the Data of the transfer.
	Backup *flows.BackupRead `json:"backup"`
}

// Receive reads what the other app on this phone sent. Nothing is added yet.
// It leaves the demo first, because the songs are for the real favorites.
func (s *Session) Receive(ctx context.Context, transfer flows.Transfer) (Received, error) {
	if err := s.StopDemo(ctx); err != nil {
		return Received{}, err
	}
	return step(ctx, s, func(c *call) (Received, error) {
		switch transfer.Kind {
		case flows.TransferFolder:
			read, err := c.Flows.ReadCode(c.ctx, transfer.Data)
			return Received{Folder: &read}, err
		case flows.TransferBackup:
			read, err := c.Flows.ReadBackup(transfer.Data)
			return Received{Backup: &read}, err
		}
		return Received{}, flows.ErrNothingIncoming
	})
}

// Access asks the queue manager what this app may do there.
func (s *Session) Access(ctx context.Context) (flows.Access, error) {
	return step(ctx, s, func(c *call) (flows.Access, error) { return c.Flows.Access(c.ctx) })
}

// EnterCode exchanges an access code for a level.
func (s *Session) EnterCode(ctx context.Context, code string) (flows.Said, error) {
	return step(ctx, s, func(c *call) (flows.Said, error) {
		defer c.side.ask()
		return c.Flows.EnterCode(c.ctx, code)
	})
}

// ForgetCode goes back to the level of a phone without a code.
func (s *Session) ForgetCode(ctx context.Context) error {
	return act(ctx, s, func(c *call) error {
		defer c.side.ask()
		return c.Flows.ForgetCode()
	})
}

// MySongs reads this phone's singer and their requests.
func (s *Session) MySongs(ctx context.Context) (flows.MySongs, error) {
	return step(ctx, s, func(c *call) (flows.MySongs, error) { return c.Flows.MySongs(c.ctx) })
}

// NameSinger names this phone's singer.
func (s *Session) NameSinger(ctx context.Context, name string) (flows.Said, error) {
	return step(ctx, s, func(c *call) (flows.Said, error) {
		defer c.side.ask()
		return c.Flows.NameSinger(c.ctx, name)
	})
}

// Withdraw takes back one of this phone's requests.
func (s *Session) Withdraw(ctx context.Context, requestID string) error {
	return act(ctx, s, func(c *call) error {
		defer c.side.ask()
		return c.Flows.Withdraw(c.ctx, requestID)
	})
}

// Evening reads the requests that wait for the host, and the singers.
func (s *Session) Evening(ctx context.Context) (flows.Evening, error) {
	return step(ctx, s, func(c *call) (flows.Evening, error) { return c.Flows.Evening(c.ctx) })
}

// HostAction is one of the host's actions.
type HostAction string

const (
	// These answer a waiting request, by its id.
	HostAccept     HostAction = "accept"
	HostAcceptNext HostAction = "accept-next"
	HostDecline    HostAction = "decline"
	// HostOpen and HostClose are for requests from phones.
	HostOpen  HostAction = "open"
	HostClose HostAction = "close"
	// HostAddSinger adds a singer without a phone, whose name is the value.
	// HostRemoveSinger takes one out, by the id.
	HostAddSinger    HostAction = "add-singer"
	HostRemoveSinger HostAction = "remove-singer"
	// HostReset starts a new evening.
	HostReset HostAction = "reset"
)

// HostAction runs one of the host's actions. An action that needs no id or no
// value ignores it.
func (s *Session) HostAction(ctx context.Context, action HostAction, id, value string) error {
	return act(ctx, s, func(c *call) error {
		defer c.side.ask()
		return c.Flows.HostAction(c.ctx, string(action), id, value)
	})
}

// Settings is what the Settings screen shows, without Preferences.
func (s *Session) Settings(ctx context.Context) (flows.Settings, error) {
	return step(ctx, s, func(c *call) (flows.Settings, error) { return c.Flows.Settings(), nil })
}

// SaveName keeps the name that the unit shows beside songs queued here, and
// answers with it as it is shown.
func (s *Session) SaveName(ctx context.Context, name string) (flows.Said, error) {
	return step(ctx, s, func(c *call) (flows.Said, error) {
		_, said, err := c.Flows.SaveName(name)
		return said, err
	})
}

// CheckForUpdate looks for a newer version now.
func (s *Session) CheckForUpdate(ctx context.Context) (flows.UpdateSettings, error) {
	return step(ctx, s, func(c *call) (flows.UpdateSettings, error) { return c.Flows.CheckForUpdate(c.ctx) })
}

// EnableUpdates turns the daily check on or off.
func (s *Session) EnableUpdates(ctx context.Context, on bool) (flows.UpdateSettings, error) {
	return step(ctx, s, func(c *call) (flows.UpdateSettings, error) { return c.Flows.EnableUpdates(on) })
}

// HideUpdate hides the notice about a newer version: until the next daily
// check, or with skip until a later version is out.
func (s *Session) HideUpdate(ctx context.Context, skip bool) error {
	return act(ctx, s, func(c *call) error { return c.Flows.HideUpdate(skip) })
}
