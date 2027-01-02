package flows

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/i18n"
	"github.com/rrgmc/ck-karaoke/protocol"
	"github.com/rrgmc/ck-karaoke/updates"
)

// Errors about what was typed.
var (
	// ErrNameEmpty refuses an empty name.
	ErrNameEmpty = errors.New("the name is empty")
	// ErrCodeEmpty refuses an empty access code.
	ErrCodeEmpty = errors.New("the code is empty")
	// ErrBadAddress refuses an address typed by hand.
	ErrBadAddress = errors.New("not an address")
	// ErrClosed is the answer to every step once the app has closed.
	ErrClosed = errors.New("the app is closed")
)

// Settings is what the Settings screen shows, apart from the queue manager's
// part, which is Access.
type Settings struct {
	// HasName offers the name the unit shows beside songs queued from here.
	// Only the unit has one.
	HasName bool   `json:"has_name"`
	Name    string `json:"name"`
	// HasMachine shows Machine, which says where the karaoke machine is and
	// whether the session is up. Only the unit has one; Access shows the queue
	// manager's.
	HasMachine bool   `json:"has_machine"`
	Machine    string `json:"machine"`
	// Songs describes the song list, and HasSongs says whether there is one.
	HasSongs  bool         `json:"has_songs"`
	Songs     catalog.Info `json:"songs"`
	SongsText string       `json:"songs_text"`
	// SavesSongs offers to save a copy of the song list.
	SavesSongs bool `json:"saves_songs"`
	// HasAccess offers Access.
	HasAccess bool `json:"has_access"`
	// Updates is the check for newer versions, or nil in a copy without one.
	Updates *UpdateSettings `json:"updates"`
	// Privacy is the address of the privacy policy.
	Privacy string `json:"privacy"`
}

// Settings reads what the Settings screen shows.
func (f Flows) Settings() Settings {
	l := f.Lang
	out := Settings{Privacy: PrivacyURL(l)}
	if unit := DeviceOf(f.Backend); unit != nil {
		out.HasMachine = true
		switch addr := unit.Addr(); {
		case unit.Online():
			out.Machine = l.T("Connected at %s", addr)
		case addr != "":
			out.Machine = l.T("Not connected. Trying %s.", addr)
		default:
			out.Machine = l.T("Not found yet. The app keeps looking on this network.")
		}
		if f.NameFile != "" {
			out.HasName, out.Name = true, unit.Identity().Name
		}
	}
	if f.Songs != nil {
		out.Songs, out.HasSongs = f.Songs.Info(), true
		out.SongsText = songCount(l, out.Songs.Songs)
		out.SavesSongs = !f.Caps().Demo
	}
	_, out.HasAccess = f.Backend.(Setup)
	if f.Updates != nil {
		u := f.updateSettings()
		out.Updates = &u
	}
	return out
}

// SaveName changes the name the unit shows beside songs queued from here, and
// keeps it for the next start. It returns the name as the unit shows it.
func (f Flows) SaveName(raw string) (string, Said, error) {
	unit := DeviceOf(f.Backend)
	if unit == nil || f.NameFile == "" {
		return "", Said{}, f.fail(ErrUnsupported)
	}
	// Checked before cleaning: CleanName turns an empty name into a default.
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", Said{}, f.fail(ErrNameEmpty)
	}
	name := protocol.CleanName(raw)
	if err := writeName(f.NameFile, name); err != nil {
		f.log().Error("saving the session name", "error", err)
		return "", Said{}, f.fail(err)
	}
	unit.SetName(name)
	return name, Said{ToneGood, f.Lang.T("Name saved. The karaoke machine shows it from the next song you add.")}, nil
}

// writeName saves the session name for the next start. Written through a
// temporary file, so a start never reads half a name.
func writeName(path, name string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".name-*")
	if err != nil {
		return err
	}
	_, werr := tmp.WriteString(name + "\n")
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// ReadName returns the session name that SaveName kept, or "" when none was.
func ReadName(path string) string {
	if path == "" {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return protocol.CleanName(strings.TrimSpace(string(b)))
}

// Access is the queue manager this app uses, and what it may do there.
type Access struct {
	// Name and Address identify the queue manager.
	Name    string `json:"name"`
	Address string `json:"address"`
	// Level is what this app may do there: "view", "request", "queue",
	// "control" or "host". Room is what everybody may do without a code. The
	// texts say them in words.
	Level     string `json:"level"`
	LevelText string `json:"level_text"`
	Room      string `json:"room"`
	RoomText  string `json:"room_text"`
	// HasCode reports a code in use.
	HasCode bool `json:"has_code"`
	// Problem is why the rest could not be read, or nil.
	Problem *Error `json:"problem"`
}

// HasSetup reports whether the backend has an Access to show.
func (f Flows) HasSetup() bool {
	_, ok := f.Backend.(Setup)
	return ok
}

// SetupInfo reads what the backend is connected to. It is the zero value when
// the backend has no Setup.
func (f Flows) SetupInfo(ctx context.Context) SetupInfo {
	st, ok := f.Backend.(Setup)
	if !ok {
		return SetupInfo{}
	}
	ctx, cancel := context.WithTimeout(ctx, PressTimeout)
	defer cancel()
	return st.SetupInfo(ctx)
}

// Access is SetupInfo in words.
func (f Flows) Access(ctx context.Context) (Access, error) {
	if !f.HasSetup() {
		return Access{}, f.fail(ErrUnsupported)
	}
	info := f.SetupInfo(ctx)
	out := Access{Name: info.Name, Address: info.Addr, Level: info.Level, Room: info.Room,
		HasCode: info.HasCode, Problem: Fail(f.Lang, info.Err)}
	if info.Level != "" {
		out.LevelText = LevelText(f.Lang, info.Level)
	}
	if info.Room != "" {
		out.RoomText = LevelText(f.Lang, info.Room)
	}
	return out, nil
}

// LevelText is an access level in words.
func LevelText(l i18n.Lang, level string) string {
	switch level {
	case "host":
		return l.T("run the evening")
	case "control":
		return l.T("control playback and the queue")
	case "queue":
		return l.T("add songs to the queue")
	case "request":
		return l.T("request songs")
	}
	return l.T("see the queue")
}

// EnterCode exchanges an access code for what it allows, and keeps it.
func (f Flows) EnterCode(ctx context.Context, code string) (Said, error) {
	st, ok := f.Backend.(Setup)
	if !ok {
		return Said{}, f.fail(ErrUnsupported)
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return Said{}, f.fail(ErrCodeEmpty)
	}
	ctx, cancel := press(ctx)
	defer cancel()
	if err := st.EnterCode(ctx, code); err != nil {
		return Said{}, f.fail(err)
	}
	return Said{ToneGood, f.Lang.T("Code accepted")}, nil
}

// ForgetCode drops the access code, back to what everybody may do.
func (f Flows) ForgetCode() error {
	st, ok := f.Backend.(Setup)
	if !ok {
		return f.fail(ErrUnsupported)
	}
	return f.fail(st.ForgetCode())
}

// PrivacyURL is the privacy policy in a language.
func PrivacyURL(l i18n.Lang) string {
	const docs = "https://github.com/rrgmc/ck-karaoke/blob/master/docs/"
	if l == i18n.Portuguese {
		return docs + "PRIVACY.pt-BR.md"
	}
	return docs + "PRIVACY.md"
}

// UpdateNotice tells about a newer version of the app.
type UpdateNotice struct {
	App string `json:"app"`
	// Version is the newer one, or empty when there is nothing to tell.
	Version string `json:"version"`
	// Said is the sentence.
	Said string `json:"said"`
	// Link is the download for this system when Download is true, or else the
	// release page. Notes is the release page.
	Link     string `json:"link"`
	Download bool   `json:"download"`
	Notes    string `json:"notes"`
}

// UpdateSettings is the switch of the check for newer versions.
type UpdateSettings struct {
	// Version is the running one.
	Version string `json:"version"`
	Enabled bool   `json:"enabled"`
	// Newer is the version that is out, or empty.
	Newer string `json:"newer"`
	// Checked and Failed report a check the user just asked for.
	Checked bool `json:"checked"`
	Failed  bool `json:"failed"`
	// Said is the outcome of that check, or that a newer version is out.
	Said string `json:"said"`
}

// UpdateNotice is the notice to show, which has no Version when there is
// nothing to tell.
func (f Flows) UpdateNotice() UpdateNotice {
	n := UpdateNotice{App: f.AppName}
	if f.Updates == nil {
		return n
	}
	if u := f.Updates.Available(); u != nil {
		n.Version, n.Link, n.Download, n.Notes = u.Version, updates.Link(u), u.Asset != nil, u.URL
		n.Said = f.Lang.T("%s %s is out.", n.App, n.Version)
	}
	return n
}

func (f Flows) updateSettings() UpdateSettings {
	d := UpdateSettings{Version: f.Updates.Version(), Enabled: f.Updates.Enabled()}
	if u := f.Updates.Available(); u != nil {
		d.Newer = u.Version
		d.Said = f.Lang.T("Version %s is out.", u.Version)
	}
	return d
}

// CheckForUpdate looks for a newer version at once.
func (f Flows) CheckForUpdate(ctx context.Context) (UpdateSettings, error) {
	if f.Updates == nil {
		return UpdateSettings{}, f.fail(ErrUnsupported)
	}
	_, err := f.Updates.CheckNow(ctx)
	d := f.updateSettings()
	d.Checked, d.Failed = true, err != nil
	switch {
	case d.Failed:
		d.Said = f.Lang.T("The check did not work. It needs an internet connection.")
	case d.Newer == "":
		d.Said = f.Lang.T("This is the latest version.")
	}
	return d, nil
}

// EnableUpdates turns the daily check on or off.
func (f Flows) EnableUpdates(on bool) (UpdateSettings, error) {
	if f.Updates == nil {
		return UpdateSettings{}, f.fail(ErrUnsupported)
	}
	f.Updates.SetEnabled(on)
	return f.updateSettings(), nil
}

// HideUpdate hides the notice: until the next daily check, or with skip until a
// later version is out.
func (f Flows) HideUpdate(skip bool) error {
	switch {
	case f.Updates == nil:
		return f.fail(ErrUnsupported)
	case skip:
		f.Updates.Skip()
	default:
		f.Updates.Later()
	}
	return nil
}
