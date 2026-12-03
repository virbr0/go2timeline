// Package preprocessor provides its declared functionality.
package preprocessor

import (
	"bufio"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Preprocessor is a Preprocessor struct.
type Preprocessor struct {
	kb     *KnowledgeBase
	logger *slog.Logger
}

// New creates a new preprocessor instance.
func New(logger *slog.Logger) *Preprocessor {
	return &Preprocessor{
		kb:     NewKnowledgeBase(),
		logger: logger,
	}
}

// Process performs the Process operation.
func (p *Preprocessor) Process(sourcePath string) *KnowledgeBase {
	p.kb.SourcePath = sourcePath

	info, err := os.Stat(sourcePath)
	if err == nil {
		p.kb.CollectionTime = info.ModTime()
	}

	p.findHostname(sourcePath)
	p.findOSRelease(sourcePath)
	p.findTimezone(sourcePath)
	p.findUsers(sourcePath)

	p.logger.Info("preprocessing complete",
		"hostname", p.kb.Hostname,
		"os", p.kb.Distribution,
		"timezone", p.kb.TimeZoneName,
		"users", len(p.kb.Users),
	)

	return p.kb
}

func (p *Preprocessor) findHostname(root string) {
	candidates := []string{
		"etc/hostname",
		"hostname",
	}

	for _, rel := range candidates {
		path := filepath.Join(root, rel)

		content, err := readFirstLine(path)
		if err == nil && content != "" {
			p.kb.Hostname = strings.TrimSpace(content)
			p.logger.Debug("found hostname", "source", rel, "hostname", p.kb.Hostname)

			return
		}
	}

	p.findHostnameFromNetworkConfig(root)
}

func (p *Preprocessor) findHostnameFromNetworkConfig(root string) {
	candidates := []string{
		"etc/HOSTNAME",
		"etc/sysconfig/network",
		"etc/conf.d/hostname",
	}

	for _, rel := range candidates {
		path := filepath.Join(root, rel)

		content, err := os.ReadFile(path) //nolint:gosec // G304: reads from forensic evidence paths
		if err != nil {
			continue
		}

		for line := range strings.SplitSeq(string(content), "\n") {
			line = strings.TrimSpace(line)
			if after, ok := strings.CutPrefix(line, "HOSTNAME="); ok {
				p.kb.Hostname = strings.Trim(after, "\"'")
				return
			}

			if after, ok := strings.CutPrefix(line, "hostname="); ok {
				p.kb.Hostname = strings.Trim(after, "\"'")
				return
			}

			if !strings.Contains(line, "=") && line != "" && !strings.HasPrefix(line, "#") {
				p.kb.Hostname = line
				return
			}
		}
	}
}

func (p *Preprocessor) findOSRelease(root string) {
	candidates := []string{
		"etc/os-release",
		"usr/lib/os-release",
		"etc/lsb-release",
	}

	for _, rel := range candidates {
		path := filepath.Join(root, rel)

		content, err := os.ReadFile(path) //nolint:gosec // G304: reads from forensic evidence paths
		if err != nil {
			continue
		}

		values := parseKeyValue(string(content))

		if pretty, ok := values["PRETTY_NAME"]; ok {
			p.kb.Distribution = pretty
		} else if desc, ok := values["DISTRIB_DESCRIPTION"]; ok {
			p.kb.Distribution = desc
		}

		if name, ok := values["NAME"]; ok {
			p.kb.OS = name
		} else if id, ok := values["DISTRIB_ID"]; ok {
			p.kb.OS = id
		}

		if ver, ok := values["VERSION_ID"]; ok {
			p.kb.OSVersion = ver
		} else if ver, ok := values["DISTRIB_RELEASE"]; ok {
			p.kb.OSVersion = ver
		}

		if p.kb.Distribution != "" {
			return
		}
	}

	releaseCandidates := []string{
		"etc/redhat-release",
		"etc/centos-release",
		"etc/fedora-release",
		"etc/debian_version",
		"etc/arch-release",
		"etc/gentoo-release",
		"etc/SuSE-release",
		"etc/alpine-release",
	}

	for _, rel := range releaseCandidates {
		path := filepath.Join(root, rel)

		content, err := readFirstLine(path)
		if err == nil && content != "" {
			p.kb.Distribution = strings.TrimSpace(content)
			return
		}
	}
}

func (p *Preprocessor) findTimezone(root string) {
	tzFile := filepath.Join(root, "etc/timezone")
	if content, err := readFirstLine(tzFile); err == nil && content != "" {
		tz := strings.TrimSpace(content)
		if loc, err := time.LoadLocation(tz); err == nil {
			p.kb.TimeZone = loc
			p.kb.TimeZoneName = tz

			return
		}
	}

	localtime := filepath.Join(root, "etc/localtime")

	target, err := os.Readlink(localtime)
	if err == nil {
		if _, after, ok := strings.Cut(target, "zoneinfo/"); ok {
			tz := after
			if loc, err := time.LoadLocation(tz); err == nil {
				p.kb.TimeZone = loc
				p.kb.TimeZoneName = tz

				return
			}
		}
	}

	p.kb.TimeZoneName = "UTC"
}

func (p *Preprocessor) findUsers(root string) {
	passwd := filepath.Join(root, "etc/passwd")

	f, err := os.Open(passwd) //nolint:gosec // G304: reads from forensic evidence paths
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, ":", 7)
		if len(parts) < 7 {
			continue
		}

		user := UserAccount{
			Username: parts[0],
			UID:      parts[2],
			GID:      parts[3],
			FullName: strings.Split(parts[4], ",")[0],
			HomeDir:  parts[5],
			Shell:    parts[6],
		}
		p.kb.Users = append(p.kb.Users, user)
	}
}

func readFirstLine(path string) (string, error) {
	f, err := os.Open(path) //nolint:gosec // G304: reads from forensic evidence paths
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	if scanner.Scan() {
		return scanner.Text(), nil
	}

	return "", errors.New("empty file")
}

func parseKeyValue(content string) map[string]string {
	values := make(map[string]string)

	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		value = strings.Trim(value, "\"'")
		values[key] = value
	}

	return values
}
