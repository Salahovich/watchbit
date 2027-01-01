package update

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

const (
	initialDelay     = 30 * time.Second
	checkEvery       = 12 * time.Hour
	progressInterval = 250 * time.Millisecond
	uninstallerName  = "Uninstall Watchbit.exe"
)

var (
	errReachServer = errors.New("Could not reach the update server.")
	errDownload    = errors.New("The update could not be downloaded.")
	errNotReady    = errors.New("No update is ready to install.")
	errStartFailed = errors.New("The update could not be started.")
)

// Status describes the state of the updater for the interface.
type Status struct {
	Current  string   `json:"current"`
	Possible bool     `json:"possible"`
	Looking  bool     `json:"looking"`
	Checked  int64    `json:"checked,omitempty"`
	Version  string   `json:"version,omitempty"`
	Notes    []string `json:"notes"`
	Size     int64    `json:"size"`
	Received int64    `json:"received"`
	Ready    bool     `json:"ready"`
	Problem  string   `json:"problem,omitempty"`
}

// Config configures an Updater.
type Config struct {
	Current    string
	Program    string
	Dir        string
	FeedURL    string
	PublicKey  ed25519.PublicKey
	Client     *http.Client
	AutoUpdate func() bool
	OnChange   func(Status)
	OnReady    func(version string)
}

// Updater checks the signed feed, downloads updates, and launches the silent installer.
type Updater struct {
	cfg      Config
	wake     chan struct{}
	mu       sync.Mutex
	status   Status
	filePath string
	fileHash string
	notified string
}

// New creates an Updater. Possible is true only when Uninstall Watchbit.exe sits beside Program.
func New(cfg Config) *Updater {
	if cfg.FeedURL == "" {
		cfg.FeedURL = FeedURL
	}
	if len(cfg.PublicKey) == 0 {
		cfg.PublicKey = PublicKey()
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: 30 * time.Second}
	}
	if cfg.AutoUpdate == nil {
		cfg.AutoUpdate = func() bool { return false }
	}
	possible := false
	if cfg.Program != "" {
		_, err := os.Stat(filepath.Join(filepath.Dir(cfg.Program), uninstallerName))
		possible = err == nil
	}
	u := &Updater{
		cfg:  cfg,
		wake: make(chan struct{}, 1),
		status: Status{
			Current:  cfg.Current,
			Possible: possible,
			Notes:    []string{},
		},
	}
	u.cleanupOld()
	return u
}

// Status returns a copy of the current update status.
func (u *Updater) Status() Status {
	u.mu.Lock()
	defer u.mu.Unlock()
	return copyStatus(u.status)
}

// Ready reports whether a verified installer is waiting on disk.
func (u *Updater) Ready() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.status.Ready && u.filePath != "" && u.fileHash != ""
}

// Wake nudges the background loop when auto-update settings change.
func (u *Updater) Wake() {
	select {
	case u.wake <- struct{}{}:
	default:
	}
}

// Run performs automatic update checks 30 s after startup and every 12 h while AutoUpdate is on.
func (u *Updater) Run(ctx context.Context) {
	if !u.Status().Possible {
		return
	}
	timer := time.NewTimer(initialDelay)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if u.cfg.AutoUpdate() {
				u.Check(ctx, false)
			}
			timer.Reset(checkEvery)
		case <-u.wake:
			if u.cfg.AutoUpdate() && u.Status().Checked == 0 {
				u.Check(ctx, false)
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(checkEvery)
			}
		}
	}
}

// Check fetches the signed feed and downloads a newer installer if available.
// When manual is false, errors are kept silent so background checks never nag.
func (u *Updater) Check(ctx context.Context, manual bool) {
	u.mu.Lock()
	if !u.status.Possible || u.status.Looking {
		u.mu.Unlock()
		return
	}
	u.status.Looking = true
	if manual {
		u.status.Problem = ""
	}
	snap := copyStatus(u.status)
	u.mu.Unlock()
	u.emit(snap)

	rel, err := u.fetchFeed(ctx)
	if err != nil {
		u.finishError(manual, err)
		return
	}
	now := time.Now().UnixMilli()
	if !Newer(rel.Version, u.cfg.Current) {
		u.mu.Lock()
		u.status.Looking = false
		u.status.Checked = now
		u.status.Version = ""
		u.status.Notes = []string{}
		u.status.Size = 0
		u.status.Received = 0
		u.status.Ready = false
		u.status.Problem = ""
		u.filePath = ""
		u.fileHash = ""
		snap = copyStatus(u.status)
		u.mu.Unlock()
		u.emit(snap)
		return
	}

	target := u.installerPath(rel.Version)
	if VerifyFileSHA256(target, rel.SHA256) == nil {
		u.markReady(now, rel, target)
		return
	}

	u.mu.Lock()
	u.status.Checked = now
	u.status.Version = rel.Version
	u.status.Notes = append([]string{}, rel.Notes...)
	u.status.Size = rel.Size
	u.status.Received = 0
	u.status.Ready = false
	snap = copyStatus(u.status)
	u.mu.Unlock()
	u.emit(snap)

	if err := u.download(ctx, rel, target); err != nil {
		u.finishError(manual, err)
		return
	}
	u.markReady(now, rel, target)
}

// Install re-verifies SHA-256 on disk and spawns the silent installer (/S or /S /OPEN).
func (u *Updater) Install(open bool) error {
	u.mu.Lock()
	ready := u.status.Ready
	path := u.filePath
	hash := u.fileHash
	u.mu.Unlock()
	if !ready || path == "" || hash == "" {
		return errNotReady
	}
	if err := VerifyFileSHA256(path, hash); err != nil {
		return errBadChecksum
	}
	args := []string{"/S"}
	if open {
		args = append(args, "/OPEN")
	}
	cmd := exec.Command(path, args...)
	if err := cmd.Start(); err != nil {
		return errStartFailed
	}
	return nil
}

func (u *Updater) setReceived(n int64) {
	u.mu.Lock()
	u.status.Received = n
	snap := copyStatus(u.status)
	u.mu.Unlock()
	u.emit(snap)
}

func (u *Updater) markReady(checked int64, rel Release, path string) {
	u.mu.Lock()
	notify := u.notified != rel.Version
	u.notified = rel.Version
	u.filePath = path
	u.fileHash = rel.SHA256
	u.status.Looking = false
	u.status.Checked = checked
	u.status.Version = rel.Version
	u.status.Notes = append([]string{}, rel.Notes...)
	u.status.Size = rel.Size
	u.status.Received = rel.Size
	u.status.Ready = true
	u.status.Problem = ""
	snap := copyStatus(u.status)
	u.mu.Unlock()
	u.emit(snap)
	if notify && u.cfg.OnReady != nil {
		u.cfg.OnReady(rel.Version)
	}
}

func (u *Updater) finishError(manual bool, err error) {
	u.mu.Lock()
	u.status.Looking = false
	if manual {
		u.status.Problem = err.Error()
	}
	snap := copyStatus(u.status)
	u.mu.Unlock()
	u.emit(snap)
}

func (u *Updater) emit(s Status) {
	if u.cfg.OnChange != nil {
		u.cfg.OnChange(s)
	}
}

func copyStatus(s Status) Status {
	s.Notes = append([]string{}, s.Notes...)
	return s
}
