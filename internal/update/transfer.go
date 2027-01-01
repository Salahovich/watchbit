package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (u *Updater) fetchFeed(ctx context.Context) (Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.cfg.FeedURL, nil)
	if err != nil {
		return Release{}, errReachServer
	}
	req.Header.Set("User-Agent", "Watchbit/"+u.cfg.Current)
	resp, err := u.cfg.Client.Do(req)
	if err != nil {
		return Release{}, errReachServer
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, errReachServer
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Release{}, errReachServer
	}
	return VerifyFeed(body, u.cfg.PublicKey)
}

func (u *Updater) download(ctx context.Context, rel Release, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return errDownload
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rel.URL, nil)
	if err != nil {
		return errDownload
	}
	req.Header.Set("User-Agent", "Watchbit/"+u.cfg.Current)
	client := &http.Client{Transport: u.cfg.Client.Transport, Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return errDownload
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errDownload
	}
	part := target + ".part"
	file, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return errDownload
	}
	sum := sha256.New()
	buf := make([]byte, 32*1024)
	var got int64
	lastEmit := time.Now()
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			got += int64(n)
			if got > maxInstallerBytes || (rel.Size > 0 && got > rel.Size+1024) {
				file.Close()
				os.Remove(part)
				return errDownload
			}
			if _, err := file.Write(buf[:n]); err != nil {
				file.Close()
				os.Remove(part)
				return errDownload
			}
			sum.Write(buf[:n])
			if time.Since(lastEmit) >= progressInterval {
				lastEmit = time.Now()
				u.setReceived(got)
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			file.Close()
			os.Remove(part)
			return errDownload
		}
	}
	if err := file.Close(); err != nil {
		os.Remove(part)
		return errDownload
	}
	if !strings.EqualFold(hex.EncodeToString(sum.Sum(nil)), rel.SHA256) {
		os.Remove(part)
		return errBadChecksum
	}
	if err := os.Rename(part, target); err != nil {
		os.Remove(part)
		return errDownload
	}
	return nil
}

func (u *Updater) installerPath(version string) string {
	return filepath.Join(u.cfg.Dir, fmt.Sprintf("Watchbit-%s-windows-amd64-setup.exe", version))
}

func (u *Updater) cleanupOld() {
	if u.cfg.Dir == "" {
		return
	}
	entries, err := os.ReadDir(u.cfg.Dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".part") {
			os.Remove(filepath.Join(u.cfg.Dir, name))
			continue
		}
		if strings.HasPrefix(name, "Watchbit-") && strings.HasSuffix(name, "-windows-amd64-setup.exe") {
			ver := strings.TrimSuffix(strings.TrimPrefix(name, "Watchbit-"), "-windows-amd64-setup.exe")
			if !Newer(ver, u.cfg.Current) {
				os.Remove(filepath.Join(u.cfg.Dir, name))
			}
		}
	}
}
