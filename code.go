package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"html"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	winW            int32   = 300
	winH            int32   = 390
	dockSize        int32   = 64
	targetFPS       int32   = 30
	wanderSpeed     float32 = 48.0
	sleepAfterSec   float64 = 300.0
	ambientEverySec float64 = 240.0
	serverPollSec   float64 = 20.0
	slotPollSec     float64 = 5.0
	gitPollSec      float64 = 5.0
	relayPollSec    float64 = 25.0
	rssPollSecDef   float64 = 900.0
	clipWatchSec    float64 = 2.0
	mediaPollSec    float64 = 3.0
	meshPollSec     float64 = 15.0
	weatherPollSec  float64 = 1800.0
	webhookAddr             = "127.0.0.1:8765"
)

type ThemeStyle struct {
	Name        string
	Bg          rl.Color
	TitleBg     rl.Color
	TitleFg     rl.Color
	StageBg     rl.Color
	StageBorder rl.Color
	BubbleBg    rl.Color
	BubbleFg    rl.Color
	InputBg     rl.Color
	InputFg     rl.Color
	Accent      rl.Color
	BevelLight  rl.Color
	BevelDark   rl.Color
	Scanlines   bool
	Beveled     bool
}

var themeOrder = []string{"cyber97", "nextstep", "amber", "vfd"}

func getThemeStyle(name string, witching bool) ThemeStyle {
	var t ThemeStyle
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "nextstep", "next", "wm":
		t = ThemeStyle{
			Name:        "nextstep",
			Bg:          rl.NewColor(174, 170, 174, 255),
			TitleBg:     rl.NewColor(12, 12, 14, 255),
			TitleFg:     rl.NewColor(245, 245, 248, 255),
			StageBg:     rl.NewColor(34, 36, 40, 255),
			StageBorder: rl.NewColor(70, 70, 74, 255),
			BubbleBg:    rl.NewColor(232, 230, 232, 255),
			BubbleFg:    rl.NewColor(16, 16, 20, 255),
			InputBg:     rl.NewColor(220, 218, 220, 255),
			InputFg:     rl.NewColor(14, 14, 18, 255),
			Accent:      rl.NewColor(48, 96, 168, 255),
			BevelLight:  rl.NewColor(235, 233, 235, 255),
			BevelDark:   rl.NewColor(82, 80, 84, 255),
			Scanlines:   false,
			Beveled:     true,
		}
	case "amber", "crt":
		t = ThemeStyle{
			Name:        "amber",
			Bg:          rl.NewColor(20, 14, 8, 255),
			TitleBg:     rl.NewColor(36, 23, 10, 255),
			TitleFg:     rl.NewColor(255, 188, 66, 255),
			StageBg:     rl.NewColor(26, 18, 9, 255),
			StageBorder: rl.NewColor(115, 76, 24, 255),
			BubbleBg:    rl.NewColor(32, 21, 10, 255),
			BubbleFg:    rl.NewColor(255, 198, 88, 255),
			InputBg:     rl.NewColor(28, 19, 9, 255),
			InputFg:     rl.NewColor(255, 198, 88, 255),
			Accent:      rl.NewColor(255, 180, 52, 255),
			BevelLight:  rl.NewColor(160, 108, 34, 255),
			BevelDark:   rl.NewColor(10, 7, 4, 255),
			Scanlines:   true,
			Beveled:     false,
		}
	case "vfd", "green":
		t = ThemeStyle{
			Name:        "vfd",
			Bg:          rl.NewColor(10, 20, 18, 255),
			TitleBg:     rl.NewColor(14, 32, 28, 255),
			TitleFg:     rl.NewColor(72, 245, 186, 255),
			StageBg:     rl.NewColor(12, 26, 23, 255),
			StageBorder: rl.NewColor(34, 110, 88, 255),
			BubbleBg:    rl.NewColor(14, 30, 26, 255),
			BubbleFg:    rl.NewColor(140, 255, 215, 255),
			InputBg:     rl.NewColor(13, 28, 25, 255),
			InputFg:     rl.NewColor(140, 255, 215, 255),
			Accent:      rl.NewColor(72, 245, 186, 255),
			BevelLight:  rl.NewColor(52, 165, 130, 255),
			BevelDark:   rl.NewColor(6, 12, 11, 255),
			Scanlines:   true,
			Beveled:     false,
		}
	default:
		t = ThemeStyle{
			Name:        "cyber97",
			Bg:          rl.NewColor(15, 17, 22, 255),
			TitleBg:     rl.NewColor(22, 25, 33, 255),
			TitleFg:     rl.NewColor(110, 175, 255, 255),
			StageBg:     rl.NewColor(19, 22, 29, 255),
			StageBorder: rl.NewColor(36, 42, 54, 255),
			BubbleBg:    rl.NewColor(24, 27, 34, 255),
			BubbleFg:    rl.NewColor(232, 236, 244, 255),
			InputBg:     rl.NewColor(22, 25, 33, 255),
			InputFg:     rl.NewColor(235, 238, 245, 255),
			Accent:      rl.NewColor(110, 175, 255, 255),
			BevelLight:  rl.NewColor(52, 58, 72, 255),
			BevelDark:   rl.NewColor(8, 9, 12, 255),
			Scanlines:   false,
			Beveled:     false,
		}
	}

	if witching {
		t.Accent = rl.NewColor(225, 65, 95, 255)
		t.TitleFg = t.Accent
		t.Scanlines = true
	}
	return t
}

func drawBevelBox(x, y, w, h int32, light, dark rl.Color) {
	rl.DrawLine(x, y, x+w-1, y, light)
	rl.DrawLine(x, y, x, y+h-1, light)
	rl.DrawLine(x, y+h-1, x+w-1, y+h-1, dark)
	rl.DrawLine(x+w-1, y, x+w-1, y+h-1, dark)
}

func openTerminalInDir(targetDir string) (string, error) {
	clean := filepath.Clean(strings.TrimSpace(targetDir))
	if clean == "" || clean == "." {
		clean, _ = os.Getwd()
	}
	if fi, err := os.Stat(clean); err != nil || !fi.IsDir() {
		return "", fmt.Errorf("directory not found: %s", clean)
	}

	var candidates []string
	if envTerm := strings.TrimSpace(os.Getenv("TERMINAL")); envTerm != "" {
		candidates = append(candidates, envTerm)
	}
	candidates = append(candidates, "alacritty", "kitty", "wezterm", "foot", "urxvt", "st", "xterm", "xfce4-terminal")

	for _, term := range candidates {
		toks := splitShellArgs(term)
		if len(toks) == 0 {
			continue
		}
		bin, err := exec.LookPath(toks[0])
		if err != nil {
			continue
		}
		var args []string
		args = append(args, toks[1:]...)
		base := filepath.Base(bin)
		switch base {
		case "wezterm":
			args = append(args, "start", "--cwd", clean)
		case "xfce4-terminal":
			args = append(args, "--working-directory="+clean)
		}
		cmd := exec.Command(bin, args...)
		cmd.Dir = clean
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := cmd.Start(); err == nil {
			return base, nil
		}
	}
	return "", errors.New("no terminal emulator found (set $TERMINAL or install xterm/urxvt/alacritty)")
}

func pollVektorRelay(rawTarget string) (ticker string, summary string, online bool) {
	target := strings.TrimSpace(rawTarget)
	if target == "" {
		target = "http://vektor.whitenode45.ddns.net"
	}
	if !strings.Contains(target, "://") {
		target = "http://" + target
	}
	u, err := url.Parse(target)
	if err != nil || u.Host == "" {
		return "RELAY:ERR", "Invalid relay URL: " + rawTarget, false
	}

	client := &http.Client{Timeout: 4 * time.Second}
	base := u.Scheme + "://" + u.Host
	endpoints := []string{target}
	if u.Path == "" || u.Path == "/" {
		endpoints = []string{base + "/status", base + "/api/status", base + "/health", base + "/"}
	}

	for _, ep := range endpoints {
		req, rErr := http.NewRequest("GET", ep, nil)
		if rErr != nil {
			continue
		}
		req.Header.Set("User-Agent", "Sidecar7-Relay/1.0")
		req.Header.Set("Accept", "application/json, text/plain")
		t0 := time.Now()
		resp, doErr := client.Do(req)
		if doErr != nil {
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 16384))
		_ = resp.Body.Close()
		ms := int(time.Since(t0).Milliseconds())
		if ms < 1 {
			ms = 1
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			var obj map[string]any
			if json.Unmarshal(raw, &obj) == nil && obj != nil {
				var parts []string
				for _, k := range []string{"players", "users", "online", "clients", "peers", "rooms", "world", "status"} {
					if v, ok := obj[k]; ok && v != nil {
						parts = append(parts, fmt.Sprintf("%s:%v", k, v))
					}
				}
				if len(parts) > 0 {
					joined := strings.Join(parts, " ")
					return fmt.Sprintf("VEKTOR %s (%dms)", joined, ms), fmt.Sprintf("Relay %s ONLINE (%dms) | %s", u.Host, ms, joined), true
				}
			}
			line := strings.TrimSpace(strings.Join(strings.Fields(string(raw)), " "))
			if line != "" && !strings.HasPrefix(strings.ToLower(line), "<") {
				if len(line) > 54 {
					line = line[:54]
				}
				return fmt.Sprintf("VEKTOR: %s", line), fmt.Sprintf("Relay %s (%dms): %s", u.Host, ms, line), true
			}
			return fmt.Sprintf("VEKTOR ONLINE (%dms)", ms), fmt.Sprintf("Relay %s ONLINE (%dms)", u.Host, ms), true
		}
	}

	host, port, ok := parseHostPort(u.Host, 80)
	if ok {
		if up, ms := probeTCP(host, port, 3*time.Second); up {
			return fmt.Sprintf("VEKTOR TCP (%dms)", ms), fmt.Sprintf("Relay %s:%d reachable (%dms)", host, port, ms), true
		}
	}
	return "VEKTOR:OFFLINE", fmt.Sprintf("Relay %s unreachable", u.Host), false
}

func crumbsFilePath() string {
	return filepath.Join(dataDir(), "crumbs.log")
}

func appendCrumb(text, projTag string) error {
	clean := strings.TrimSpace(text)
	if clean == "" {
		return errors.New("empty breadcrumb")
	}
	_ = os.MkdirAll(dataDir(), 0o755)
	stamp := time.Now().Format("15:04:05")
	prefix := ""
	if strings.TrimSpace(projTag) != "" {
		prefix = fmt.Sprintf("[%s] ", strings.TrimSpace(projTag))
	}
	line := fmt.Sprintf("[%s] %s%s\n", stamp, prefix, clean)
	f, err := os.OpenFile(crumbsFilePath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(line)
	return err
}

func readRecentCrumbs(maxEntries int) (string, int, error) {
	if maxEntries <= 0 {
		maxEntries = 3
	}
	raw, err := os.ReadFile(crumbsFilePath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", 0, nil
		}
		return "", 0, err
	}
	var lines []string
	for _, ln := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(ln)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	total := len(lines)
	if total == 0 {
		return "", 0, nil
	}
	start := maxInt(0, total-maxEntries)
	joined := strings.Join(lines[start:], " | ")
	if len(joined) > 165 {
		joined = "..." + joined[len(joined)-162:]
	}
	return joined, total, nil
}

func clearCrumbsFile() error {
	_ = os.MkdirAll(dataDir(), 0o755)
	return os.WriteFile(crumbsFilePath(), []byte(""), 0o600)
}

type CheckpointMeta struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	IsDir     bool   `json:"is_dir"`
	CreatedAt string `json:"created_at"`
}

func checkpointsRootDir() string {
	return filepath.Join(dataDir(), "checkpoints")
}

func copyFileExact(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	_ = os.MkdirAll(filepath.Dir(dst), 0o755)
	mode := info.Mode() & 0o777
	if mode == 0 {
		mode = 0o644
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, cErr := io.Copy(out, in); cErr != nil {
		_ = out.Close()
		return cErr
	}
	return out.Close()
}

func copyDirBounded(srcRoot, dstRoot string, maxFiles int) (int, error) {
	if maxFiles <= 0 {
		maxFiles = 400
	}
	count := 0
	err := filepath.WalkDir(srcRoot, func(p string, de os.DirEntry, wErr error) error {
		if wErr != nil {
			return wErr
		}
		base := de.Name()
		if de.IsDir() && p != srcRoot && (strings.HasPrefix(base, ".") || base == "node_modules" || base == "vendor" || base == "target") {
			return filepath.SkipDir
		}
		if de.IsDir() {
			return nil
		}
		if strings.HasPrefix(base, ".") {
			return nil
		}
		if count >= maxFiles {
			return errors.New("checkpoint file limit reached")
		}
		rel, rErr := filepath.Rel(srcRoot, p)
		if rErr != nil {
			return rErr
		}
		if cErr := copyFileExact(p, filepath.Join(dstRoot, rel)); cErr != nil {
			return cErr
		}
		count++
		return nil
	})
	return count, err
}

func createCheckpoint(targetSpec, baseDir string) (string, error) {
	workDir := filepath.Clean(strings.TrimSpace(baseDir))
	if workDir == "" || workDir == "." {
		workDir, _ = os.Getwd()
	}
	srcPath := workDir
	if strings.TrimSpace(targetSpec) != "" {
		cand := filepath.Clean(strings.TrimSpace(targetSpec))
		if !filepath.IsAbs(cand) {
			cand = filepath.Join(workDir, cand)
		}
		srcPath = cand
	}
	info, err := os.Stat(srcPath)
	if err != nil {
		return "", fmt.Errorf("target not found: %s", filepath.Base(srcPath))
	}

	cpRoot := checkpointsRootDir()
	_ = os.MkdirAll(cpRoot, 0o755)
	stamp := time.Now().Format("20060102_150405")
	stem := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	if stem == "" || stem == "." {
		stem = "snap"
	}
	cpID := fmt.Sprintf("%s_%s", stem, stamp)
	cpDir := filepath.Join(cpRoot, cpID)
	if _, existsErr := os.Stat(cpDir); existsErr == nil {
		cpID = fmt.Sprintf("%s_%d", cpID, rand.Intn(900)+100)
		cpDir = filepath.Join(cpRoot, cpID)
	}
	if err := os.MkdirAll(cpDir, 0o755); err != nil {
		return "", err
	}

	if info.IsDir() {
		if _, err := copyDirBounded(srcPath, filepath.Join(cpDir, "payload"), 400); err != nil {
			return "", err
		}
	} else {
		if err := copyFileExact(srcPath, filepath.Join(cpDir, "payload", filepath.Base(srcPath))); err != nil {
			return "", err
		}
	}

	meta := CheckpointMeta{
		ID:        cpID,
		Source:    srcPath,
		IsDir:     info.IsDir(),
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	rawMeta, _ := json.MarshalIndent(meta, "", "  ")
	_ = os.WriteFile(filepath.Join(cpDir, "meta.json"), rawMeta, 0o600)
	return cpID, nil
}

func listCheckpoints() ([]CheckpointMeta, error) {
	entries, err := os.ReadDir(checkpointsRootDir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []CheckpointMeta
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		metaPath := filepath.Join(checkpointsRootDir(), e.Name(), "meta.json")
		if raw, mErr := os.ReadFile(metaPath); mErr == nil {
			var m CheckpointMeta
			if json.Unmarshal(raw, &m) == nil && m.ID != "" {
				out = append(out, m)
				continue
			}
		}
		out = append(out, CheckpointMeta{ID: e.Name()})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func restoreCheckpoint(selector string) (string, string, error) {
	cps, err := listCheckpoints()
	if err != nil {
		return "", "", err
	}
	if len(cps) == 0 {
		return "", "", errors.New("no checkpoints saved in ~/.sidecar7/checkpoints")
	}

	chosen := cps[len(cps)-1]
	sel := strings.TrimSpace(selector)
	if sel != "" && !strings.EqualFold(sel, "latest") && !strings.EqualFold(sel, "last") {
		if idx, aErr := strconv.Atoi(sel); aErr == nil && idx >= 1 && idx <= len(cps) {
			chosen = cps[idx-1]
		} else {
			low := strings.ToLower(sel)
			matched := false
			for i := len(cps) - 1; i >= 0; i-- {
				if strings.EqualFold(cps[i].ID, sel) || strings.Contains(strings.ToLower(cps[i].ID), low) {
					chosen = cps[i]
					matched = true
					break
				}
			}
			if !matched {
				return "", "", fmt.Errorf("checkpoint not found: %s", sel)
			}
		}
	}

	cpDir := filepath.Join(checkpointsRootDir(), chosen.ID)
	payloadDir := filepath.Join(cpDir, "payload")
	if chosen.Source == "" {
		return "", "", fmt.Errorf("checkpoint %s missing source metadata", chosen.ID)
	}

	if chosen.IsDir {
		if fi, sErr := os.Stat(payloadDir); sErr != nil || !fi.IsDir() {
			return "", "", fmt.Errorf("checkpoint payload missing for %s", chosen.ID)
		}
		if _, cErr := copyDirBounded(payloadDir, chosen.Source, 400); cErr != nil {
			return "", "", cErr
		}
		return chosen.ID, chosen.Source, nil
	}

	srcFile := filepath.Join(payloadDir, filepath.Base(chosen.Source))
	if _, sErr := os.Stat(srcFile); sErr != nil {
		return "", "", fmt.Errorf("checkpoint file missing for %s", chosen.ID)
	}
	if existing, rErr := os.ReadFile(chosen.Source); rErr == nil {
		_ = os.WriteFile(chosen.Source+".pre_restore", existing, 0o600)
	}
	if cErr := copyFileExact(srcFile, chosen.Source); cErr != nil {
		return "", "", cErr
	}
	return chosen.ID, chosen.Source, nil
}

func runVetDiagnostics(targetSpec, baseDir string) (ok bool, summary string, fullDiag string) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		return false, "go binary not found in PATH", "go binary not found in PATH"
	}

	workDir := filepath.Clean(strings.TrimSpace(baseDir))
	if workDir == "" || workDir == "." {
		workDir, _ = os.Getwd()
	}

	arg := strings.TrimSpace(targetSpec)
	if arg != "" && !strings.EqualFold(arg, "fix") && !strings.EqualFold(arg, "check") {
		cand := arg
		if !filepath.IsAbs(cand) {
			cand = filepath.Join(workDir, cand)
		}
		if fi, statErr := os.Stat(cand); statErr == nil {
			if fi.IsDir() {
				workDir = cand
				arg = ""
			} else {
				workDir = filepath.Dir(cand)
				arg = filepath.Base(cand)
			}
		}
	} else {
		arg = ""
	}

	hasGoMod := false
	if _, modErr := os.Stat(filepath.Join(workDir, "go.mod")); modErr == nil {
		hasGoMod = true
	}

	var combined strings.Builder
	runStep := func(args ...string) error {
		cmd := exec.Command(goBin, args...)
		cmd.Dir = workDir
		out, rErr := cmd.CombinedOutput()
		if len(bytes.TrimSpace(out)) > 0 {
			combined.WriteString(strings.TrimSpace(string(out)) + "\n")
		}
		return rErr
	}

	var buildTmp string
	if !hasGoMod {
		tmpFile, tmpErr := os.CreateTemp("", "sidecar7-vet-*.bin")
		if tmpErr == nil {
			buildTmp = tmpFile.Name()
			_ = tmpFile.Close()
			defer os.Remove(buildTmp)
		}
	}

	var stepErr error
	if arg != "" {
		stepErr = runStep("vet", arg)
		if stepErr == nil {
			if hasGoMod {
				stepErr = runStep("build", "-o", os.DevNull, arg)
			} else if buildTmp != "" {
				stepErr = runStep("build", "-o", buildTmp, arg)
			}
		}
	} else if hasGoMod {
		stepErr = runStep("vet", "./...")
		if stepErr == nil {
			stepErr = runStep("build", "-o", os.DevNull, "./...")
		}
	} else {
		goFiles, _ := filepath.Glob(filepath.Join(workDir, "*.go"))
		if len(goFiles) == 0 {
			return false, "No .go files found in " + filepath.Base(workDir), "No .go files found"
		}
		var bases []string
		for _, gf := range goFiles {
			if !strings.HasSuffix(gf, "_test.go") {
				bases = append(bases, filepath.Base(gf))
			}
		}
		if len(bases) == 0 {
			return false, "No non-test .go files in " + filepath.Base(workDir), "No non-test .go files"
		}
		vetArgs := append([]string{"vet"}, bases...)
		stepErr = runStep(vetArgs...)
		if stepErr == nil && buildTmp != "" {
			buildArgs := append([]string{"build", "-o", buildTmp}, bases...)
			stepErr = runStep(buildArgs...)
		}
	}

	fullDiag = strings.TrimSpace(combined.String())
	if stepErr == nil && fullDiag == "" {
		lbl := filepath.Base(workDir)
		if arg != "" {
			lbl = arg
		}
		return true, fmt.Sprintf("Vet & build clean (%s).", lbl), ""
	}

	if fullDiag == "" {
		fullDiag = stepErr.Error()
	}
	if len(fullDiag) > 2000 {
		fullDiag = fullDiag[:2000]
	}

	firstLine := ""
	for _, ln := range strings.Split(fullDiag, "\n") {
		t := strings.TrimSpace(ln)
		if t != "" && !strings.HasPrefix(t, "#") {
			firstLine = t
			break
		}
	}
	if firstLine == "" {
		firstLine = strings.TrimSpace(strings.Split(fullDiag, "\n")[0])
	}
	if len(firstLine) > 105 {
		firstLine = firstLine[:105]
	}
	return false, "VET: " + firstLine + " (run /fix to explain)", fullDiag
}

func findGitRepoRoot(startDir string) (string, bool) {
	clean := filepath.Clean(strings.TrimSpace(startDir))
	if clean == "" || clean == "." {
		if wd, err := os.Getwd(); err == nil {
			clean = wd
		}
	}
	info, err := os.Stat(clean)
	if err != nil {
		return "", false
	}
	cur := clean
	if !info.IsDir() {
		cur = filepath.Dir(clean)
	}
	for {
		if _, err := os.Stat(filepath.Join(cur, ".git")); err == nil {
			return cur, true
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", false
		}
		cur = parent
	}
}

func inspectGitRepo(repoDir string) (branch string, dirtyCount int, sampleFiles []string, diffText string, err error) {
	gitBin, err := exec.LookPath("git")
	if err != nil {
		return "", 0, nil, "", errors.New("git not found in PATH")
	}
	root, ok := findGitRepoRoot(repoDir)
	if !ok {
		return "", 0, nil, "", fmt.Errorf("not a git repo: %s", filepath.Base(repoDir))
	}

	bCmd := exec.Command(gitBin, "-C", root, "rev-parse", "--abbrev-ref", "HEAD")
	bOut, bErr := bCmd.Output()
	branch = strings.TrimSpace(string(bOut))
	if bErr != nil || branch == "" || branch == "HEAD" {
		sCmd := exec.Command(gitBin, "-C", root, "rev-parse", "--short", "HEAD")
		if sOut, sErr := sCmd.Output(); sErr == nil {
			sha := strings.TrimSpace(string(sOut))
			if sha != "" {
				branch = "detached@" + sha
			}
		}
		if branch == "" {
			branch = "unknown"
		}
	}

	stCmd := exec.Command(gitBin, "-C", root, "status", "--porcelain")
	stOut, stErr := stCmd.Output()
	if stErr != nil {
		return branch, 0, nil, "", fmt.Errorf("git status failed: %v", stErr)
	}

	for _, ln := range strings.Split(strings.TrimRight(string(stOut), "\r\n"), "\n") {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		dirtyCount++
		if len(sampleFiles) < 4 {
			filePart := strings.TrimSpace(ln)
			if len(filePart) > 3 {
				filePart = strings.TrimSpace(filePart[3:])
			}
			sampleFiles = append(sampleFiles, filePart)
		}
	}

	var diffParts []string
	if dirtyCount > 0 {
		shortCmd := exec.Command(gitBin, "-C", root, "status", "--short")
		if shortOut, sErr := shortCmd.Output(); sErr == nil {
			shortStr := strings.TrimSpace(string(shortOut))
			if len(shortStr) > 900 {
				shortStr = shortStr[:900]
			}
			if shortStr != "" {
				diffParts = append(diffParts, "Status:\n"+shortStr)
			}
		}

		dCmd := exec.Command(gitBin, "-C", root, "diff", "HEAD")
		dOut, dErr := dCmd.Output()
		if dErr != nil || len(bytes.TrimSpace(dOut)) == 0 {
			dOut, _ = exec.Command(gitBin, "-C", root, "diff").Output()
		}
		dStr := strings.TrimSpace(string(dOut))
		if len(dStr) > 3200 {
			dStr = dStr[:3200] + "\n... [truncated]"
		}
		if dStr != "" {
			diffParts = append(diffParts, "Diff:\n"+dStr)
		}
	}

	return branch, dirtyCount, sampleFiles, strings.Join(diffParts, "\n\n"), nil
}

type WeatherReport struct {
	Location  string
	TempF     string
	TempC     string
	FeelsF    string
	Condition string
	Humidity  string
	Wind      string
	HighF     string
	LowF      string
	Expr      string
	Summary   string
	Badge     string
}

func classifyWeatherExpr(cond string) string {
	low := strings.ToLower(cond)
	switch {
	case strings.Contains(low, "thunder") || strings.Contains(low, "storm") || strings.Contains(low, "squall") || strings.Contains(low, "blizzard") || strings.Contains(low, "hail"):
		return "angry"
	case strings.Contains(low, "rain") || strings.Contains(low, "drizzle") || strings.Contains(low, "shower") || strings.Contains(low, "snow") || strings.Contains(low, "sleet"):
		return "surprised"
	case strings.Contains(low, "sun") || strings.Contains(low, "clear"):
		return "happy"
	default:
		return "neutral"
	}
}

func fetchWeatherWttr(location string) (WeatherReport, error) {
	loc := strings.TrimSpace(location)
	endpoint := "https://wttr.in/?format=j1"
	if loc != "" && !strings.EqualFold(loc, "auto") {
		endpoint = fmt.Sprintf("https://wttr.in/%s?format=j1", url.PathEscape(loc))
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return WeatherReport{}, err
	}
	req.Header.Set("User-Agent", "Sidecar7-Weather/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return WeatherReport{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return WeatherReport{}, fmt.Errorf("weather HTTP %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 524288))
	if err != nil {
		return WeatherReport{}, err
	}

	var payload struct {
		CurrentCondition []struct {
			TempF       string `json:"temp_F"`
			TempC       string `json:"temp_C"`
			FeelsLikeF  string `json:"FeelsLikeF"`
			Humidity    string `json:"humidity"`
			WindMph     string `json:"windspeedMiles"`
			WindDir     string `json:"winddir16Point"`
			WeatherDesc []struct {
				Value string `json:"value"`
			} `json:"weatherDesc"`
		} `json:"current_condition"`
		NearestArea []struct {
			AreaName []struct {
				Value string `json:"value"`
			} `json:"areaName"`
			Region []struct {
				Value string `json:"value"`
			} `json:"region"`
		} `json:"nearest_area"`
		Weather []struct {
			MaxTempF string `json:"maxtempF"`
			MinTempF string `json:"mintempF"`
		} `json:"weather"`
	}

	if err := json.Unmarshal(raw, &payload); err != nil {
		return WeatherReport{}, err
	}
	if len(payload.CurrentCondition) == 0 {
		return WeatherReport{}, errors.New("no current_condition in weather response")
	}

	cur := payload.CurrentCondition[0]
	cond := "Clear"
	if len(cur.WeatherDesc) > 0 && strings.TrimSpace(cur.WeatherDesc[0].Value) != "" {
		cond = strings.TrimSpace(cur.WeatherDesc[0].Value)
	}

	area := loc
	if len(payload.NearestArea) > 0 && len(payload.NearestArea[0].AreaName) > 0 {
		a := strings.TrimSpace(payload.NearestArea[0].AreaName[0].Value)
		if a != "" {
			area = a
		}
	}
	if area == "" || strings.EqualFold(area, "auto") {
		area = "Local"
	}

	hiLo := ""
	hiF, loF := "", ""
	if len(payload.Weather) > 0 {
		hiF = payload.Weather[0].MaxTempF
		loF = payload.Weather[0].MinTempF
		if hiF != "" && loF != "" {
			hiLo = fmt.Sprintf(" | H:%s/L:%sF", hiF, loF)
		}
	}

	wind := ""
	if cur.WindMph != "" {
		wind = fmt.Sprintf(" | Wind %smph %s", cur.WindMph, cur.WindDir)
	}

	summary := fmt.Sprintf("%s: %sF (%sC), %s, Hum %s%%%s%s",
		area, cur.TempF, cur.TempC, cond, cur.Humidity, wind, hiLo)
	if len(summary) > 135 {
		summary = summary[:135]
	}

	shortCond := cond
	if len(shortCond) > 10 {
		shortCond = shortCond[:10]
	}
	badge := fmt.Sprintf("WX %sF %s", cur.TempF, shortCond)

	return WeatherReport{
		Location:  area,
		TempF:     cur.TempF,
		TempC:     cur.TempC,
		FeelsF:    cur.FeelsLikeF,
		Condition: cond,
		Humidity:  cur.Humidity,
		Wind:      wind,
		HighF:     hiF,
		LowF:      loF,
		Expr:      classifyWeatherExpr(cond),
		Summary:   summary,
		Badge:     badge,
	}, nil
}

type MeshMonitor struct {
	mu          sync.Mutex
	enabled     bool
	mode        string
	customCmd   string
	lastSig     string
	lastSummary string
	lastBadge   string
	packetTotal int
}

func NewMeshMonitor() *MeshMonitor {
	return &MeshMonitor{
		enabled: true,
		mode:    "auto",
	}
}

func (m *MeshMonitor) SetEnabled(v bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.enabled = v
	if !v {
		m.lastBadge = ""
	}
}

func (m *MeshMonitor) IsEnabled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.enabled
}

func (m *MeshMonitor) SetMode(mode string) (string, bool) {
	clean := strings.ToLower(strings.TrimSpace(mode))
	switch clean {
	case "auto", "rns", "reticulum", "rnstatus":
		if clean == "rns" || clean == "reticulum" {
			clean = "rnstatus"
		}
	case "mesh", "meshtastic", "lora":
		clean = "meshtastic"
	default:
		return "", false
	}
	m.mu.Lock()
	m.mode = clean
	m.customCmd = ""
	m.lastSig = ""
	m.mu.Unlock()
	return clean, true
}

func (m *MeshMonitor) SetCustomCmd(cmdStr string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.customCmd = strings.TrimSpace(cmdStr)
	m.lastSig = ""
}

func (m *MeshMonitor) Badge() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.enabled {
		return ""
	}
	return m.lastBadge
}

func (m *MeshMonitor) LastSummary() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lastSummary == "" {
		return "Mesh telemetry idle (no rnstatus or meshtastic output yet)."
	}
	return m.lastSummary
}

func (m *MeshMonitor) resolveCmdLocked() (*exec.Cmd, string, error) {
	if m.customCmd != "" {
		toks := splitShellArgs(m.customCmd)
		if len(toks) == 0 {
			return nil, "", errors.New("empty custom mesh command")
		}
		bin, err := exec.LookPath(toks[0])
		if err != nil {
			return nil, "", fmt.Errorf("command not found: %s", toks[0])
		}
		return exec.Command(bin, toks[1:]...), toks[0], nil
	}

	tryRNS := func() (*exec.Cmd, string, bool) {
		if p, err := exec.LookPath("rnstatus"); err == nil {
			return exec.Command(p), "rnstatus", true
		}
		return nil, "", false
	}
	tryMesh := func() (*exec.Cmd, string, bool) {
		if p, err := exec.LookPath("meshtastic"); err == nil {
			return exec.Command(p, "--info"), "meshtastic", true
		}
		return nil, "", false
	}

	switch m.mode {
	case "rnstatus":
		if c, lbl, ok := tryRNS(); ok {
			return c, lbl, nil
		}
		return nil, "", errors.New("rnstatus not found in PATH")
	case "meshtastic":
		if c, lbl, ok := tryMesh(); ok {
			return c, lbl, nil
		}
		return nil, "", errors.New("meshtastic CLI not found in PATH")
	default:
		if c, lbl, ok := tryRNS(); ok {
			return c, lbl, nil
		}
		if c, lbl, ok := tryMesh(); ok {
			return c, lbl, nil
		}
		return nil, "", errors.New("neither rnstatus nor meshtastic found in PATH")
	}
}

func parseMeshTelemetry(backend, rawOut string) (sig string, summary string, badge string, pktCount int) {
	lines := strings.Split(strings.TrimSpace(rawOut), "\n")
	var cleanLines []string
	reNum := regexp.MustCompile(`(\d+)\s*(?:rx|tx|pkts?|packets?|nodes?|hops?)`)
	reSNR := regexp.MustCompile(`(?i)\b(?:snr|rssi|batt(?:ery)?|chutil)\s*[:=]?\s*([+-]?\d+(?:\.\d+)?%?)`)

	var metricParts []string
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" {
			continue
		}
		cleanLines = append(cleanLines, t)
		if len(metricParts) < 3 {
			if mm := reSNR.FindStringSubmatch(t); len(mm) > 1 {
				metricParts = append(metricParts, strings.ToUpper(strings.Split(strings.TrimSpace(mm[0]), " ")[0])+":"+mm[1])
			} else if nm := reNum.FindStringSubmatch(t); len(nm) > 1 {
				if v, err := strconv.Atoi(nm[1]); err == nil {
					pktCount += v
					metricParts = append(metricParts, strings.TrimSpace(nm[0]))
				}
			}
		}
	}

	if len(cleanLines) == 0 {
		return "", "", "", 0
	}

	tailLines := cleanLines
	if len(tailLines) > 3 {
		tailLines = tailLines[len(tailLines)-3:]
	}
	sig = backend + "|" + strings.Join(tailLines, "||")

	summary = strings.Join(metricParts, " ")
	if summary == "" {
		summary = tailLines[len(tailLines)-1]
	}
	if len(summary) > 105 {
		summary = summary[:105]
	}

	badge = summary
	if len(badge) > 22 {
		badge = badge[:22]
	}
	return sig, summary, badge, pktCount
}

func (m *MeshMonitor) Poll() (alertMsg string, statusMsg string, changed bool, err error) {
	m.mu.Lock()
	if !m.enabled {
		m.mu.Unlock()
		return "", "Mesh monitor is OFF (/mesh watch to enable).", false, nil
	}
	cmd, backend, resolveErr := m.resolveCmdLocked()
	prevSig := m.lastSig
	prevPkts := m.packetTotal
	m.mu.Unlock()

	if resolveErr != nil {
		m.mu.Lock()
		m.lastBadge = "MESH:N/A"
		m.mu.Unlock()
		return "", resolveErr.Error(), false, resolveErr
	}

	done := make(chan struct {
		out []byte
		err error
	}, 1)
	go func() {
		b, e := cmd.CombinedOutput()
		done <- struct {
			out []byte
			err error
		}{out: b, err: e}
	}()

	var rawOut []byte
	var runErr error
	select {
	case res := <-done:
		rawOut, runErr = res.out, res.err
	case <-time.After(4 * time.Second):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		runErr = errors.New("mesh telemetry command timed out")
	}

	if runErr != nil && len(bytes.TrimSpace(rawOut)) == 0 {
		m.mu.Lock()
		m.lastBadge = "MESH:ERR"
		m.mu.Unlock()
		return "", fmt.Sprintf("%s error: %v", backend, runErr), false, runErr
	}

	sig, summary, badge, pktCount := parseMeshTelemetry(backend, string(rawOut))
	if summary == "" {
		summary = backend + " active"
		badge = "MESH:OK"
		sig = backend + ":ok"
	}

	m.mu.Lock()
	firstRun := m.lastSig == ""
	isChanged := !firstRun && (sig != prevSig || pktCount > prevPkts)
	m.lastSig = sig
	m.lastSummary = fmt.Sprintf("[%s] %s", backend, summary)
	m.lastBadge = badge
	if pktCount > 0 {
		m.packetTotal = pktCount
	}
	lastSum := m.lastSummary
	m.mu.Unlock()

	if isChanged {
		return fmt.Sprintf("MESH [%s]: %s", backend, summary), lastSum, true, nil
	}
	return "", lastSum, false, nil
}

type DoorGames struct {
	mu          sync.Mutex
	buckLive    int
	buckBlank   int
	buckFlipped bool
	hackCode    string
	hackLeft    int
}

func NewDoorGames() *DoorGames {
	return &DoorGames{}
}

func (g *DoorGames) buckshotSummaryLocked() string {
	tot := g.buckLive + g.buckBlank
	if tot <= 0 {
		return "Chamber empty. Load with /door buckshot <live> <blank>"
	}
	livePct := int(math.Round(float64(g.buckLive) * 100.0 / float64(tot)))
	blankPct := 100 - livePct
	invNote := ""
	if g.buckFlipped {
		invNote = " [INVERTED: next shell flipped]"
	}
	return fmt.Sprintf("SHELLS: %dL / %dB (%d left) -> %d%% LIVE | %d%% BLANK%s",
		g.buckLive, g.buckBlank, tot, livePct, blankPct, invNote)
}

func (g *DoorGames) HandleBuckshot(arg string) (string, string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	toks := strings.Fields(strings.ToLower(strings.TrimSpace(arg)))
	if len(toks) == 0 || toks[0] == "status" || toks[0] == "odds" {
		if g.buckLive+g.buckBlank == 0 {
			return "neutral", "Usage: /door buckshot <live> <blank> | live | blank | invert"
		}
		return "neutral", g.buckshotSummaryLocked()
	}

	if len(toks) >= 2 {
		l, err1 := strconv.Atoi(toks[0])
		b, err2 := strconv.Atoi(toks[1])
		if err1 == nil && err2 == nil && l >= 0 && b >= 0 && (l+b) > 0 && (l+b) <= 16 {
			g.buckLive = l
			g.buckBlank = b
			g.buckFlipped = false
			return "surprised", "Loaded! " + g.buckshotSummaryLocked()
		}
	}

	switch toks[0] {
	case "live", "l", "red":
		if g.buckLive <= 0 {
			return "angry", "No LIVE shells left in count! " + g.buckshotSummaryLocked()
		}
		g.buckLive--
		g.buckFlipped = false
		if g.buckLive+g.buckBlank == 0 {
			return "happy", "Ejected LIVE. Magazine empty!"
		}
		return "angry", "Ejected LIVE. " + g.buckshotSummaryLocked()
	case "blank", "b", "blue":
		if g.buckBlank <= 0 {
			return "angry", "No BLANK shells left in count! " + g.buckshotSummaryLocked()
		}
		g.buckBlank--
		g.buckFlipped = false
		if g.buckLive+g.buckBlank == 0 {
			return "happy", "Ejected BLANK. Magazine empty!"
		}
		return "happy", "Ejected BLANK. " + g.buckshotSummaryLocked()
	case "invert", "flip", "inv":
		if g.buckLive+g.buckBlank <= 0 {
			return "neutral", "Load shells first: /door buckshot <live> <blank>"
		}
		g.buckFlipped = !g.buckFlipped
		return "surprised", g.buckshotSummaryLocked()
	case "clear", "reset", "off":
		g.buckLive = 0
		g.buckBlank = 0
		g.buckFlipped = false
		return "neutral", "Cleared Buckshot shell counter."
	default:
		return "neutral", "Usage: /door buckshot <live> <blank> | live | blank | invert"
	}
}

func generateHexCode() string {
	const hexDigits = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < 4; i++ {
		b.WriteByte(hexDigits[rand.Intn(len(hexDigits))])
	}
	return b.String()
}

func evalHexCrack(secret, guess string) (int, int) {
	exact := 0
	var secUsed [4]bool
	var guessUsed [4]bool
	for i := 0; i < 4; i++ {
		if guess[i] == secret[i] {
			exact++
			secUsed[i] = true
			guessUsed[i] = true
		}
	}
	near := 0
	for i := 0; i < 4; i++ {
		if guessUsed[i] {
			continue
		}
		for j := 0; j < 4; j++ {
			if !secUsed[j] && guess[i] == secret[j] {
				near++
				secUsed[j] = true
				break
			}
		}
	}
	return exact, near
}

func (g *DoorGames) HandleHack(arg string) (string, string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	sub := strings.ToUpper(strings.TrimSpace(arg))
	if sub == "" || sub == "NEW" || sub == "START" || sub == "RESET" {
		g.hackCode = generateHexCode()
		g.hackLeft = 6
		return "surprised", "CYBERDECK ICE: Crack 4-hex key (0-F). 6 tries. Send /door hack <4hex>"
	}

	if g.hackCode == "" || g.hackLeft <= 0 {
		g.hackCode = generateHexCode()
		g.hackLeft = 6
	}

	if len(sub) != 4 {
		return "neutral", fmt.Sprintf("Enter 4 hex chars (0-9, A-F). %d tries left.", g.hackLeft)
	}
	for i := 0; i < 4; i++ {
		c := sub[i]
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
			return "angry", "Invalid hex nibble in '" + sub + "'. Use 0-9 / A-F."
		}
	}

	g.hackLeft--
	exact, near := evalHexCrack(g.hackCode, sub)
	if exact == 4 {
		code := g.hackCode
		used := 6 - g.hackLeft
		g.hackCode = ""
		g.hackLeft = 0
		return "happy", fmt.Sprintf("ROOT GRANTED! Key [%s] cracked in %d/6 tries.", code, used)
	}
	if g.hackLeft <= 0 {
		code := g.hackCode
		g.hackCode = ""
		return "angry", fmt.Sprintf("TRACE COMPLETE — LOCKED OUT! Key was [%s]. Run /door hack", code)
	}
	return "surprised", fmt.Sprintf("[%s] -> EXACT:%d NEAR:%d (%d tries left)", sub, exact, near, g.hackLeft)
}

type RadioStation struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type AudioDeck struct {
	mu         sync.Mutex
	cmd        *exec.Cmd
	mode       string
	stationIdx int
	modIdx     int
	modList    []string
	nowPlaying string
	paused     bool
	sockPath   string
}

func NewAudioDeck() *AudioDeck {
	return &AudioDeck{
		sockPath: filepath.Join(dataDir(), "mpv-deck.sock"),
	}
}

func (d *AudioDeck) stopLocked() {
	if d.cmd != nil && d.cmd.Process != nil {
		_ = syscall.Kill(-d.cmd.Process.Pid, syscall.SIGTERM)
		c := d.cmd
		go func() {
			done := make(chan struct{})
			go func() {
				_ = c.Wait()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(1200 * time.Millisecond):
				_ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
			}
		}()
	}
	d.cmd = nil
	d.mode = ""
	d.nowPlaying = ""
	d.paused = false
	_ = os.Remove(d.sockPath)
}

func (d *AudioDeck) Stop() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cmd == nil && d.mode == "" {
		return "Audio deck already stopped."
	}
	d.stopLocked()
	return "Stopped audio deck."
}

func (d *AudioDeck) IsPlaying() (bool, string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cmd == nil || d.cmd.Process == nil {
		return false, ""
	}
	if d.cmd.ProcessState != nil || d.cmd.Process.Signal(syscall.Signal(0)) != nil {
		d.cmd = nil
		d.mode = ""
		d.nowPlaying = ""
		d.paused = false
		return false, ""
	}
	if d.paused {
		return false, "[PAUSED] " + d.nowPlaying
	}
	return true, d.nowPlaying
}

func (d *AudioDeck) sendMPVIPC(args ...any) (string, bool) {
	d.mu.Lock()
	sp := d.sockPath
	d.mu.Unlock()
	conn, err := net.DialTimeout("unix", sp, 400*time.Millisecond)
	if err != nil {
		return "", false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(600 * time.Millisecond))
	payload, err := json.Marshal(map[string]any{"command": args})
	if err != nil {
		return "", false
	}
	if _, err := conn.Write(append(payload, '\n')); err != nil {
		return "", false
	}
	sc := bufio.NewScanner(conn)
	if sc.Scan() {
		var resp struct {
			Data  any    `json:"data"`
			Error string `json:"error"`
		}
		if json.Unmarshal(sc.Bytes(), &resp) == nil && resp.Error == "success" {
			if s, ok := resp.Data.(string); ok {
				return s, true
			}
			return "", true
		}
	}
	return "", false
}

func (d *AudioDeck) PollMetadata() string {
	playing, label := d.IsPlaying()
	if !playing {
		return label
	}
	if title, ok := d.sendMPVIPC("get_property", "media-title"); ok && strings.TrimSpace(title) != "" {
		t := strings.TrimSpace(title)
		if !strings.HasPrefix(strings.ToLower(t), "http") {
			d.mu.Lock()
			if d.mode == "radio" {
				d.nowPlaying = "RADIO: " + t
			} else if d.mode == "mod" {
				d.nowPlaying = "MOD: " + t
			}
			label = d.nowPlaying
			d.mu.Unlock()
		}
	}
	return label
}

func (d *AudioDeck) TogglePause() (bool, string) {
	d.mu.Lock()
	if d.cmd == nil || d.cmd.Process == nil {
		d.mu.Unlock()
		return false, "Nothing playing on audio deck."
	}
	d.paused = !d.paused
	isPaused := d.paused
	pid := d.cmd.Process.Pid
	d.mu.Unlock()

	if _, ok := d.sendMPVIPC("cycle", "pause"); !ok {
		if isPaused {
			_ = syscall.Kill(-pid, syscall.SIGSTOP)
		} else {
			_ = syscall.Kill(-pid, syscall.SIGCONT)
		}
	}
	if isPaused {
		return true, "Audio paused."
	}
	return true, "Audio resumed."
}

func (d *AudioDeck) PlayRadio(stations []RadioStation, idx int) (bool, string) {
	if len(stations) == 0 {
		return false, "No radio stations saved. Use /radio add <name> <url>"
	}
	if idx < 0 {
		idx = (idx%len(stations) + len(stations)) % len(stations)
	} else if idx >= len(stations) {
		idx = idx % len(stations)
	}
	st := stations[idx]

	d.mu.Lock()
	d.stopLocked()
	_ = os.MkdirAll(dataDir(), 0o755)
	_ = os.Remove(d.sockPath)

	var cmd *exec.Cmd
	if mpvBin, err := exec.LookPath("mpv"); err == nil {
		cmd = exec.Command(mpvBin, "--no-video", "--really-quiet", "--input-ipc-server="+d.sockPath, st.URL)
	} else if ffplayBin, err := exec.LookPath("ffplay"); err == nil {
		cmd = exec.Command(ffplayBin, "-nodisp", "-loglevel", "quiet", st.URL)
	} else if mpgBin, err := exec.LookPath("mpg123"); err == nil {
		cmd = exec.Command(mpgBin, "-q", st.URL)
	} else {
		d.mu.Unlock()
		return false, "Install mpv, ffplay, or mpg123 to stream radio."
	}

	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		d.mu.Unlock()
		return false, fmt.Sprintf("Radio launch failed: %v", err)
	}
	d.cmd = cmd
	d.mode = "radio"
	d.stationIdx = idx
	d.nowPlaying = "RADIO: " + st.Name
	d.paused = false
	d.mu.Unlock()

	return true, fmt.Sprintf("Tuned #%d: %s", idx+1, st.Name)
}

func (d *AudioDeck) StepRadio(stations []RadioStation, delta int) (bool, string) {
	if len(stations) == 0 {
		return false, "No radio stations saved."
	}
	d.mu.Lock()
	nextIdx := d.stationIdx + delta
	d.mu.Unlock()
	return d.PlayRadio(stations, nextIdx)
}

func scanModuleFiles(dir string) []string {
	root := strings.TrimSpace(dir)
	if root == "" {
		for _, cand := range []string{
			filepath.Join(homeDir(), "mods"),
			filepath.Join(homeDir(), "Music"),
			dataDir(),
		} {
			if fi, err := os.Stat(cand); err == nil && fi.IsDir() {
				root = cand
				break
			}
		}
	}
	if root == "" {
		return nil
	}
	exts := map[string]bool{
		".mod": true, ".xm": true, ".it": true, ".s3m": true,
		".mptm": true, ".stm": true, ".669": true, ".mtm": true,
		".med": true, ".okt": true, ".sid": true, ".nsf": true, ".spc": true,
	}
	var files []string
	_ = filepath.WalkDir(root, func(p string, de os.DirEntry, err error) error {
		if err != nil || len(files) >= 300 {
			return filepath.SkipDir
		}
		if de.IsDir() {
			if strings.HasPrefix(de.Name(), ".") && p != root {
				return filepath.SkipDir
			}
			return nil
		}
		if exts[strings.ToLower(filepath.Ext(de.Name()))] {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	return files
}

func (d *AudioDeck) PlayModule(modDir, query string, randomPick bool) (bool, string) {
	files := scanModuleFiles(modDir)
	if len(files) == 0 {
		return false, "No .mod/.xm/.it/.s3m/.sid files found. Set /mod dir <path>"
	}

	d.mu.Lock()
	d.modList = files
	idx := d.modIdx
	if randomPick {
		idx = rand.Intn(len(files))
	} else if strings.TrimSpace(query) != "" {
		q := strings.ToLower(strings.TrimSpace(query))
		found := -1
		for i, f := range files {
			if strings.Contains(strings.ToLower(filepath.Base(f)), q) {
				found = i
				break
			}
		}
		if found < 0 {
			d.mu.Unlock()
			return false, fmt.Sprintf("No module matching '%s' (%d scanned).", query, len(files))
		}
		idx = found
	} else {
		if idx < 0 || idx >= len(files) {
			idx = 0
		}
	}
	target := files[idx]
	d.stopLocked()
	_ = os.MkdirAll(dataDir(), 0o755)
	_ = os.Remove(d.sockPath)

	ext := strings.ToLower(filepath.Ext(target))
	var cmd *exec.Cmd
	if ext != ".sid" && ext != ".nsf" && ext != ".spc" {
		if omptBin, err := exec.LookPath("openmpt123"); err == nil {
			cmd = exec.Command(omptBin, "--quiet", target)
		} else if xmpBin, err := exec.LookPath("xmp"); err == nil {
			cmd = exec.Command(xmpBin, "-q", target)
		}
	}
	if cmd == nil {
		if mpvBin, err := exec.LookPath("mpv"); err == nil {
			cmd = exec.Command(mpvBin, "--no-video", "--really-quiet", "--input-ipc-server="+d.sockPath, target)
		} else if ffplayBin, err := exec.LookPath("ffplay"); err == nil {
			cmd = exec.Command(ffplayBin, "-nodisp", "-loglevel", "quiet", target)
		} else {
			d.mu.Unlock()
			return false, "Install openmpt123, xmp, or mpv to play tracker/chip modules."
		}
	}

	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		d.mu.Unlock()
		return false, fmt.Sprintf("Module playback failed: %v", err)
	}
	base := filepath.Base(target)
	d.cmd = cmd
	d.mode = "mod"
	d.modIdx = idx
	d.nowPlaying = "MOD: " + base
	d.paused = false
	d.mu.Unlock()

	return true, fmt.Sprintf("Playing [%d/%d]: %s", idx+1, len(files), base)
}

func (d *AudioDeck) StepModule(modDir string, delta int) (bool, string) {
	d.mu.Lock()
	if len(d.modList) == 0 {
		d.modList = scanModuleFiles(modDir)
	}
	if len(d.modList) == 0 {
		d.mu.Unlock()
		return false, "No module files found."
	}
	d.modIdx = ((d.modIdx+delta)%len(d.modList) + len(d.modList)) % len(d.modList)
	d.mu.Unlock()
	return d.PlayModule(modDir, "", false)
}

type TriggerRule struct {
	Name    string `json:"name"`
	Pattern string `json:"pattern"`
	Expr    string `json:"expr"`
	Anim    string `json:"anim,omitempty"`
	Speak   bool   `json:"speak,omitempty"`
	re      *regexp.Regexp
}

type TriggerMatch struct {
	RuleName string
	Expr     string
	Anim     string
	Speak    bool
}

type TriggerEngine struct {
	mu    sync.RWMutex
	rules []TriggerRule
}

func triggersFilePath() string {
	return filepath.Join(dataDir(), "triggers.json")
}

func compileTriggerPattern(pat string) (*regexp.Regexp, error) {
	trimmed := strings.TrimSpace(pat)
	if trimmed == "" {
		return nil, errors.New("empty pattern")
	}
	if !strings.HasPrefix(trimmed, "(?") {
		trimmed = "(?m)" + trimmed
	}
	return regexp.Compile(trimmed)
}

func defaultTriggerRules() []TriggerRule {
	return []TriggerRule{
		{
			Name:    "fatal_error",
			Pattern: `(?i)\b(panic|fatal|segfault|traceback|exception|unreachable)\b`,
			Expr:    "angry",
			Anim:    "",
			Speak:   true,
		},
		{
			Name:    "deploy_ok",
			Pattern: `(?i)\b(commit:|deployed|backup ok|online|build succeeded)\b`,
			Expr:    "happy",
			Anim:    "",
			Speak:   false,
		},
		{
			Name:    "release_ping",
			Pattern: `(?i)\b(release|v\d+\.\d+|openbsd|golang|llama\.cpp)\b`,
			Expr:    "surprised",
			Anim:    "",
			Speak:   false,
		},
	}
}

func NewTriggerEngine() *TriggerEngine {
	te := &TriggerEngine{}
	_, _ = te.Load()
	return te
}

func (te *TriggerEngine) saveLocked() error {
	_ = os.MkdirAll(dataDir(), 0o755)
	raw, err := json.MarshalIndent(te.rules, "", "  ")
	if err != nil {
		return err
	}
	tmp := triggersFilePath() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, triggersFilePath())
}

func (te *TriggerEngine) Load() (int, error) {
	_ = os.MkdirAll(dataDir(), 0o755)
	path := triggersFilePath()
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			te.mu.Lock()
			te.rules = defaultTriggerRules()
			for i := range te.rules {
				te.rules[i].re, _ = compileTriggerPattern(te.rules[i].Pattern)
			}
			_ = te.saveLocked()
			cnt := len(te.rules)
			te.mu.Unlock()
			return cnt, nil
		}
		return 0, err
	}

	var loaded []TriggerRule
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return 0, err
	}
	var valid []TriggerRule
	for _, r := range loaded {
		compiled, err := compileTriggerPattern(r.Pattern)
		if err != nil {
			logDiag(fmt.Sprintf("Skipping invalid trigger '%s': %v", r.Name, err))
			continue
		}
		r.re = compiled
		r.Expr = normalizeExpr(r.Expr)
		if r.Name == "" {
			r.Name = fmt.Sprintf("rule_%d", len(valid)+1)
		}
		valid = append(valid, r)
	}

	te.mu.Lock()
	te.rules = valid
	te.mu.Unlock()
	return len(valid), nil
}

func (te *TriggerEngine) Add(name, pattern, expr, anim string, speak bool) error {
	compiled, err := compileTriggerPattern(pattern)
	if err != nil {
		return err
	}
	cleanName := strings.ToLower(strings.TrimSpace(name))
	if cleanName == "" {
		cleanName = fmt.Sprintf("rule_%d", time.Now().Unix()%10000)
	}
	rule := TriggerRule{
		Name:    cleanName,
		Pattern: pattern,
		Expr:    normalizeExpr(expr),
		Anim:    strings.TrimSpace(anim),
		Speak:   speak,
		re:      compiled,
	}

	te.mu.Lock()
	defer te.mu.Unlock()
	replaced := false
	for i := range te.rules {
		if te.rules[i].Name == cleanName {
			te.rules[i] = rule
			replaced = true
			break
		}
	}
	if !replaced {
		te.rules = append(te.rules, rule)
	}
	return te.saveLocked()
}

func (te *TriggerEngine) Remove(name string) bool {
	target := strings.ToLower(strings.TrimSpace(name))
	te.mu.Lock()
	defer te.mu.Unlock()
	var kept []TriggerRule
	removed := false
	for _, r := range te.rules {
		if strings.ToLower(r.Name) == target {
			removed = true
			continue
		}
		kept = append(kept, r)
	}
	if removed {
		te.rules = kept
		_ = te.saveLocked()
	}
	return removed
}

func (te *TriggerEngine) ListSummary() string {
	te.mu.RLock()
	defer te.mu.RUnlock()
	if len(te.rules) == 0 {
		return "No triggers loaded. Use /triggers add <name> <regex> <expr> [anim]"
	}
	var parts []string
	for i, r := range te.rules {
		if i >= 5 {
			parts = append(parts, fmt.Sprintf("+%d more", len(te.rules)-5))
			break
		}
		tag := r.Expr
		if r.Anim != "" {
			tag += "/" + r.Anim
		}
		parts = append(parts, fmt.Sprintf("%s(%s)", r.Name, tag))
	}
	return fmt.Sprintf("Triggers (%d): %s", len(te.rules), strings.Join(parts, ", "))
}

func (te *TriggerEngine) Eval(text string) (TriggerMatch, bool) {
	if strings.TrimSpace(text) == "" {
		return TriggerMatch{}, false
	}
	te.mu.RLock()
	defer te.mu.RUnlock()
	for _, r := range te.rules {
		if r.re != nil && r.re.MatchString(text) {
			return TriggerMatch{
				RuleName: r.Name,
				Expr:     r.Expr,
				Anim:     r.Anim,
				Speak:    r.Speak,
			}, true
		}
	}
	return TriggerMatch{}, false
}

func normalizeExpr(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "happy", "angry", "surprised", "neutral":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "neutral"
	}
}

type PaletteEntry struct {
	Label   string
	Command string
	Prefill bool
}

var paletteEntries = []PaletteEntry{
	{Label: "Pack: Copy Context Prompt (/pack)", Command: "/pack"},
	{Label: "Relay: Check VektorWeb (/relay check)", Command: "/relay check"},
	{Label: "Relay: Toggle Watch (/relay watch)", Command: "/relay watch"},
	{Label: "Relay: Set URL (/relay url ...)", Command: "/relay url ", Prefill: true},
	{Label: "Project: Open Terminal (/proj open)", Command: "/proj open"},
	{Label: "Project: Delete Alias (/proj del ...)", Command: "/proj del ", Prefill: true},
	{Label: "Git: Draft Commit Msg (/git msg)", Command: "/git msg"},
	{Label: "Crumb: Log Breadcrumb (/crumb ...)", Command: "/crumb ", Prefill: true},
	{Label: "Crumb: View Recent (/crumb list)", Command: "/crumb list"},
	{Label: "Crumb: Clear Log (/crumb clear)", Command: "/crumb clear"},
	{Label: "Checkpoint: Save Snapshot (/cp)", Command: "/cp"},
	{Label: "Checkpoint: List Snapshots (/cp list)", Command: "/cp list"},
	{Label: "Checkpoint: Restore Latest (/cp restore)", Command: "/cp restore"},
	{Label: "Vet: Compile & Lint Check (/vet)", Command: "/vet"},
	{Label: "Vet: Check & Auto-Explain Fix (/vet fix)", Command: "/vet fix"},
	{Label: "Snap Corner 1: Top-Right Dock [1]", Command: "/dock on"},
	{Label: "Snap Corner 2: Bottom-Right View [2]", Command: "/dock off"},
	{Label: "Git: Branch & Dirty Status (/git status)", Command: "/git status"},
	{Label: "Git: Summarize Diff With LLM (/git diff)", Command: "/git diff"},
	{Label: "LLM: Status & Active Model (/llm status)", Command: "/llm status"},
	{Label: "LLM: List Server Models (/llm models)", Command: "/llm models"},
	{Label: "LLM: Switch Model (/llm model ...)", Command: "/llm model ", Prefill: true},
	{Label: "LLM: Switch Endpoint URL (/llm url ...)", Command: "/llm url ", Prefill: true},
	{Label: "LLM: Health & Slots Ping (/llm ping)", Command: "/llm ping"},
	{Label: "Snap: Capture Region & Explain (/snap)", Command: "/snap"},
	{Label: "Snap: Capture Full Screen (/snap full)", Command: "/snap full"},
	{Label: "Weather: Check Current (/weather check)", Command: "/weather check"},
	{Label: "Weather: Set City (/weather ...)", Command: "/weather ", Prefill: true},
	{Label: "Weather: Disable (/weather off)", Command: "/weather off"},
	{Label: "Mesh: Poll Telemetry Now (/mesh check)", Command: "/mesh check"},
	{Label: "Mesh: Status (/mesh status)", Command: "/mesh status"},
	{Label: "Mesh: Mode Reticulum (/mesh mode rnstatus)", Command: "/mesh mode rnstatus"},
	{Label: "Mesh: Mode Meshtastic (/mesh mode meshtastic)", Command: "/mesh mode meshtastic"},
	{Label: "Mesh: Toggle Watch (/mesh watch)", Command: "/mesh watch"},
	{Label: "BBS Door: Cyberdeck Hex Crack (/door hack)", Command: "/door hack"},
	{Label: "BBS Door: Guess Hex Key (/door hack ...)", Command: "/door hack ", Prefill: true},
	{Label: "BBS Door: Buckshot Load (/door buckshot ...)", Command: "/door buckshot ", Prefill: true},
	{Label: "BBS Door: Buckshot Eject Live (/door buckshot live)", Command: "/door buckshot live"},
	{Label: "BBS Door: Buckshot Eject Blank (/door buckshot blank)", Command: "/door buckshot blank"},
	{Label: "BBS Door: Buckshot Invert (/door buckshot invert)", Command: "/door buckshot invert"},
	{Label: "Radio: Play Stream (/radio play)", Command: "/radio play"},
	{Label: "Radio: Next Station (/radio next)", Command: "/radio next"},
	{Label: "Radio: Pause / Resume (/radio pause)", Command: "/radio pause"},
	{Label: "Radio: Add Station (/radio add ...)", Command: "/radio add ", Prefill: true},
	{Label: "Radio: List Stations (/radio list)", Command: "/radio list"},
	{Label: "Chip/Mod: Play Module (/mod play)", Command: "/mod play"},
	{Label: "Chip/Mod: Random Module (/mod random)", Command: "/mod random"},
	{Label: "Chip/Mod: Next Module (/mod next)", Command: "/mod next"},
	{Label: "Chip/Mod: Set Folder (/mod dir ...)", Command: "/mod dir ", Prefill: true},
	{Label: "Audio Deck: Stop (/radio stop)", Command: "/radio stop"},
	{Label: "Stand Still (/stand)", Command: "/stand"},
	{Label: "Sit / Stand (/sit)", Command: "/sit"},
	{Label: "Toggle Wander (/wander)", Command: "/wander"},
	{Label: "64x64 Mini-Dock (/dock)", Command: "/dock"},
	{Label: "List Regex Triggers (/triggers)", Command: "/triggers list"},
	{Label: "Reload Triggers JSON (/triggers reload)", Command: "/triggers reload"},
	{Label: "Add Regex Trigger (/triggers add ...)", Command: "/triggers add ", Prefill: true},
	{Label: "Theme: NeXTSTEP (/theme nextstep)", Command: "/theme nextstep"},
	{Label: "Theme: Cyber97 (/theme cyber97)", Command: "/theme cyber97"},
	{Label: "Theme: Amber CRT (/theme amber)", Command: "/theme amber"},
	{Label: "Theme: VFD Green (/theme vfd)", Command: "/theme vfd"},
	{Label: "Toggle Audio Visualizer (/viz)", Command: "/viz"},
	{Label: "Next Avatar (/avatars)", Command: "/avatars"},
	{Label: "Next Animation (/anim next)", Command: "/anim next"},
	{Label: "View Recent Notes (/notes)", Command: "/notes"},
	{Label: "Clear Notes (/notes clear)", Command: "/notes clear"},
	{Label: "Recall Knowledge (/recall ...)", Command: "/recall ", Prefill: true},
	{Label: "List Widgets (/widget list)", Command: "/widget list"},
	{Label: "New Shell Widget (/widget new ...)", Command: "/widget new ", Prefill: true},
	{Label: "New Lua Widget (/widget new ...lua)", Command: "/widget new widget.lua", Prefill: true},
	{Label: "Check Remote Servers (/servers check)", Command: "/servers check"},
	{Label: "LLM Slot Telemetry (/slots)", Command: "/slots"},
	{Label: "Check RSS Feeds (/rss check)", Command: "/rss check"},
	{Label: "Toggle ClipWatch (/clipwatch)", Command: "/clipwatch"},
	{Label: "Fix Clipboard Error (/fix)", Command: "/fix"},
	{Label: "Read URL (/read ...)", Command: "/read ", Prefill: true},
	{Label: "Patch File (/patch ...)", Command: "/patch ", Prefill: true},
	{Label: "Project List (/proj list)", Command: "/proj list"},
	{Label: "Switch Project (/proj switch ...)", Command: "/proj switch ", Prefill: true},
	{Label: "Services Status (/svc status)", Command: "/svc status"},
	{Label: "Start Pomodoro 25/5 (/pomo)", Command: "/pomo"},
	{Label: "Toggle Voice TTS (/voice)", Command: "/voice"},
	{Label: "Toggle Night Mode (/night)", Command: "/night"},
	{Label: "Pet Avatar (/pet)", Command: "/pet"},
	{Label: "Give Coffee (/coffee)", Command: "/coffee"},
	{Label: "System Vitals (/stats)", Command: "/stats"},
	{Label: "Apply Window Maker Hints (/wmaker)", Command: "/wmaker"},
	{Label: "Install Git Hook (/githook)", Command: "/githook"},
	{Label: "Save Config (/save)", Command: "/save"},
}

func fuzzyScore(pattern, candidate string) (int, bool) {
	p := strings.ToLower(strings.TrimSpace(pattern))
	if p == "" {
		return 100, true
	}
	c := strings.ToLower(candidate)
	if strings.Contains(c, p) {
		return 200 - strings.Index(c, p), true
	}
	pi := 0
	score := 0
	lastMatch := -2
	for ci := 0; ci < len(c) && pi < len(p); ci++ {
		if c[ci] == p[pi] {
			if ci == lastMatch+1 {
				score += 12
			} else {
				score += 4
			}
			lastMatch = ci
			pi++
		}
	}
	return score, pi == len(p)
}

func filterPalette(query string) []PaletteEntry {
	type scored struct {
		entry PaletteEntry
		score int
	}
	var list []scored
	for _, e := range paletteEntries {
		if sc, ok := fuzzyScore(query, e.Label+" "+e.Command); ok {
			list = append(list, scored{entry: e, score: sc})
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].score > list[j].score
	})
	out := make([]PaletteEntry, 0, len(list))
	for _, s := range list {
		out = append(out, s.entry)
	}
	return out
}

type ServerTarget struct {
	Target string `json:"target"`
	Label  string `json:"label"`
}

type ServerStatus struct {
	Up bool
	Ms int
}

type PomoState struct {
	WorkMin  float64
	BreakMin float64
	Phase    string
	Cycle    int
}

type Config struct {
	LlamaServerURL string            `json:"llama_server_url"`
	LlamaModel     string            `json:"llama_model"`
	Avatar         string            `json:"avatar"`
	BuddyName      string            `json:"buddy_name"`
	Theme          string            `json:"theme"`
	VizEnabled     bool              `json:"viz_enabled"`
	PersonaPrompt  string            `json:"persona_prompt"`
	AccentColor    [3]int            `json:"accent_color"`
	WinX           *int              `json:"win_x"`
	WinY           *int              `json:"win_y"`
	Wandering      bool              `json:"wandering"`
	Sitting        bool              `json:"sitting"`
	Muted          bool              `json:"muted"`
	VoiceEnabled   bool              `json:"voice_enabled"`
	ClipWatch      bool              `json:"clip_watch"`
	Borderless     bool              `json:"borderless"`
	AlwaysOnTop    bool              `json:"always_on_top"`
	DockMode       bool              `json:"dock_mode"`
	NightMode      bool              `json:"night_mode"`
	Mood           string            `json:"mood"`
	WatchedPort    *int              `json:"watched_port"`
	ActiveProject  string            `json:"active_project"`
	Projects       map[string]string `json:"projects"`
	Services       map[string]string `json:"services"`
	WatchedServers []ServerTarget    `json:"watched_servers"`
	WatchedLogs    map[string]string `json:"watched_logs"`
	Macros         map[string]string `json:"macros"`
	RSSFeeds       []string          `json:"rss_feeds"`
	RSSPollSec     float64           `json:"rss_poll_sec"`
	RadioStations  []RadioStation    `json:"radio_stations"`
	ModDir         string            `json:"mod_dir"`
	WeatherLoc     string            `json:"weather_loc"`
	RelayURL       string            `json:"relay_url"`
	RelayWatch     bool              `json:"relay_watch"`
}

type ChatMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type MemoryData struct {
	Facts []string  `json:"facts"`
	Chats []ChatMsg `json:"chats"`
}

type AvatarAsset struct {
	Label      string
	Kind       string
	Sprites    map[string]rl.Texture2D
	Sequences  map[string][]rl.Texture2D
	Model      rl.Model
	ExtraParts []rl.Model
	ModelOK    bool
	ModelScale float32
	ModelOff   rl.Vector3
	Anims      []rl.ModelAnimation
	AnimNames  []string
	ForcedAnim string
}

func (a *AvatarAsset) AnimOptions() []string {
	if a.Kind == "3d" {
		return append([]string(nil), a.AnimNames...)
	}
	out := make([]string, 0, len(a.Sequences)+len(a.Sprites))
	seen := map[string]bool{}
	for k := range a.Sequences {
		out = append(out, k)
		seen[k] = true
	}
	for k := range a.Sprites {
		if !seen[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func (a *AvatarAsset) SetAnimByName(target string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(target))
	if low == "" {
		return "", false
	}
	if low == "auto" {
		a.ForcedAnim = ""
		return "auto", true
	}
	for _, opt := range a.AnimOptions() {
		if strings.EqualFold(opt, low) {
			a.ForcedAnim = opt
			return opt, true
		}
	}
	return "", false
}

func (a *AvatarAsset) Frame2D(expr string, walking, sleeping, talking bool, elapsed float64) (rl.Texture2D, bool) {
	fps := 8.0
	if a.ForcedAnim != "" {
		if seq, ok := a.Sequences[a.ForcedAnim]; ok && len(seq) > 0 {
			return seq[int(elapsed*fps)%len(seq)], true
		}
		if tex, ok := a.Sprites[a.ForcedAnim]; ok {
			return tex, true
		}
	}
	var order []string
	switch {
	case sleeping:
		order = []string{"sleep", "idle"}
	case talking:
		order = []string{"talk", expr, "idle"}
	case walking:
		order = []string{"walk", "run", expr, "idle"}
	default:
		order = []string{expr, "idle", "neutral"}
	}
	for _, k := range order {
		if seq, ok := a.Sequences[k]; ok && len(seq) > 0 {
			return seq[int(elapsed*fps)%len(seq)], true
		}
		if tex, ok := a.Sprites[k]; ok {
			return tex, true
		}
	}
	for _, seq := range a.Sequences {
		if len(seq) > 0 {
			return seq[0], true
		}
	}
	for _, tex := range a.Sprites {
		return tex, true
	}
	return rl.Texture2D{}, false
}

func (a *AvatarAsset) Render3D(yawDeg, pitchDeg, bobY float32, expr string, accent rl.Color, elapsed float64, walking, sleeping bool, wire bool) {
	if !a.ModelOK {
		return
	}

	cam := rl.Camera3D{
		Position:   rl.NewVector3(0, 0.35, 2.85),
		Target:     rl.NewVector3(0, 0.05, 0),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       42.0,
		Projection: rl.CameraPerspective,
	}

	rl.BeginMode3D(cam)

	if a.Label == "default (3D)" && len(a.ExtraParts) >= 5 {
		torso := a.ExtraParts[0]
		visor := a.ExtraParts[1]
		ant := a.ExtraParts[2]
		armL := a.ExtraParts[3]
		armR := a.ExtraParts[4]

		rootPos := rl.NewVector3(0, bobY*0.015, 0)
		if sleeping {
			rootPos.Y -= 0.22
		}

		swing := float32(math.Sin(elapsed*4.0) * 14.0)
		if walking {
			swing = float32(math.Sin(elapsed*9.0) * 42.0)
		} else if sleeping {
			swing = float32(math.Sin(elapsed*1.5) * 4.0)
		}

		visorCol := accent
		switch expr {
		case "angry":
			visorCol = rl.NewColor(245, 75, 95, 255)
		case "happy":
			visorCol = rl.NewColor(95, 245, 185, 255)
		case "surprised":
			visorCol = rl.NewColor(250, 210, 85, 255)
		}
		if sleeping {
			visorCol = rl.NewColor(80, 95, 125, 255)
		}

		chassisCol := rl.NewColor(195, 202, 214, 255)
		limbCol := rl.NewColor(125, 134, 150, 255)

		rl.DrawModelEx(torso, rl.NewVector3(rootPos.X, rootPos.Y-0.44, rootPos.Z), rl.NewVector3(0, 1, 0), yawDeg, rl.NewVector3(1, 1, 1), chassisCol)

		headYaw := yawDeg + float32(math.Sin(elapsed*2.2)*8.0)
		headPitch := pitchDeg * 0.25
		if sleeping {
			headPitch += 24.0
		}
		radY := float64(headYaw) * math.Pi / 180.0
		sinY := float32(math.Sin(radY))
		cosY := float32(math.Cos(radY))

		headPos := rl.NewVector3(rootPos.X, rootPos.Y+0.34, rootPos.Z)
		rl.DrawModelEx(a.Model, headPos, rl.NewVector3(1, 0, 0), headPitch, rl.NewVector3(1, 1, 1), chassisCol)
		rl.DrawModelEx(a.Model, headPos, rl.NewVector3(0, 1, 0), headYaw, rl.NewVector3(1, 1, 1), chassisCol)

		visorPos := rl.NewVector3(headPos.X+sinY*0.30, headPos.Y+0.02, headPos.Z+cosY*0.30)
		rl.DrawModelEx(visor, visorPos, rl.NewVector3(0, 1, 0), headYaw, rl.NewVector3(1, 1, 1), visorCol)

		antPos := rl.NewVector3(headPos.X, headPos.Y+0.44, headPos.Z)
		rl.DrawModelEx(ant, antPos, rl.NewVector3(0, 1, 0), headYaw+float32(math.Sin(elapsed*6.0)*12.0), rl.NewVector3(1, 1, 1), accent)

		radBody := float64(yawDeg) * math.Pi / 180.0
		bSin := float32(math.Sin(radBody))
		bCos := float32(math.Cos(radBody))
		armOffsetX := float32(0.48)
		armBob := swing * 0.0025
		armY := rootPos.Y - 0.14

		posL := rl.NewVector3(rootPos.X-bCos*armOffsetX, armY+armBob, rootPos.Z+bSin*armOffsetX)
		posR := rl.NewVector3(rootPos.X+bCos*armOffsetX, armY-armBob, rootPos.Z-bSin*armOffsetX)

		rl.DrawModelEx(armL, posL, rl.NewVector3(0, 1, 0), yawDeg, rl.NewVector3(1, 1, 1), limbCol)
		rl.DrawModelEx(armR, posR, rl.NewVector3(0, 1, 0), yawDeg, rl.NewVector3(1, 1, 1), limbCol)

		if wire {
			rl.DrawModelWiresEx(a.Model, headPos, rl.NewVector3(0, 1, 0), headYaw, rl.NewVector3(1, 1, 1), rl.NewColor(20, 24, 32, 140))
			rl.DrawModelWiresEx(torso, rl.NewVector3(rootPos.X, rootPos.Y-0.44, rootPos.Z), rl.NewVector3(0, 1, 0), yawDeg, rl.NewVector3(1, 1, 1), rl.NewColor(20, 24, 32, 140))
		}

		rl.EndMode3D()
		return
	}

	if len(a.Anims) > 0 {
		animIdx := -1
		if a.ForcedAnim != "" {
			for i, nm := range a.AnimNames {
				if strings.EqualFold(nm, a.ForcedAnim) {
					animIdx = i
					break
				}
			}
		}
		if animIdx < 0 {
			var prefs []string
			switch {
			case sleeping:
				prefs = []string{"sleep", "idle", "rest"}
			case walking:
				prefs = []string{"walk", "run", "move"}
			case expr == "happy" || expr == "surprised":
				prefs = []string{"wave", "happy", "dance", "jump", "idle"}
			case expr == "angry":
				prefs = []string{"angry", "attack", "idle"}
			default:
				prefs = []string{"idle", "stand", "rest"}
			}
			for _, p := range prefs {
				for i, nm := range a.AnimNames {
					if strings.Contains(strings.ToLower(nm), p) {
						animIdx = i
						break
					}
				}
				if animIdx >= 0 {
					break
				}
			}
			if animIdx < 0 {
				animIdx = 0
			}
		}
		anim := a.Anims[animIdx]
		rl.UpdateModelAnimation(a.Model, anim, float32(elapsed*24.0))
	}

	tint := rl.White
	switch expr {
	case "angry":
		tint = rl.NewColor(255, 175, 175, 255)
	case "happy":
		tint = rl.NewColor(215, 255, 225, 255)
	case "surprised":
		tint = rl.NewColor(220, 230, 255, 255)
	}

	pos := rl.NewVector3(a.ModelOff.X*a.ModelScale, a.ModelOff.Y*a.ModelScale+bobY*0.015, a.ModelOff.Z*a.ModelScale)
	rotAxis := rl.NewVector3(0.15, 1.0, 0.0)
	rl.DrawModelEx(a.Model, pos, rotAxis, yawDeg+pitchDeg*0.2, rl.NewVector3(a.ModelScale, a.ModelScale, a.ModelScale), tint)
	if wire {
		rl.DrawModelWiresEx(a.Model, pos, rotAxis, yawDeg+pitchDeg*0.2, rl.NewVector3(a.ModelScale, a.ModelScale, a.ModelScale), rl.NewColor(20, 24, 32, 160))
	}
	rl.EndMode3D()
}

func (a *AvatarAsset) Unload() {
	done := map[uint32]bool{}
	unloadTex := func(t rl.Texture2D) {
		if t.ID != 0 && !done[t.ID] {
			done[t.ID] = true
			rl.UnloadTexture(t)
		}
	}
	for _, t := range a.Sprites {
		unloadTex(t)
	}
	for _, seq := range a.Sequences {
		for _, t := range seq {
			unloadTex(t)
		}
	}
	if len(a.Anims) > 0 {
		rl.UnloadModelAnimations(a.Anims)
	}
	for _, pm := range a.ExtraParts {
		rl.UnloadModel(pm)
	}
	if a.ModelOK {
		rl.UnloadModel(a.Model)
	}
}

func makeFallback3DAvatar() *AvatarAsset {
	head := rl.LoadModelFromMesh(rl.GenMeshCube(0.62, 0.56, 0.58))
	torso := rl.LoadModelFromMesh(rl.GenMeshCylinder(0.36, 0.66, 8))
	visor := rl.LoadModelFromMesh(rl.GenMeshCube(0.50, 0.16, 0.08))
	ant := rl.LoadModelFromMesh(rl.GenMeshCylinder(0.03, 0.34, 6))
	armL := rl.LoadModelFromMesh(rl.GenMeshCube(0.18, 0.48, 0.18))
	armR := rl.LoadModelFromMesh(rl.GenMeshCube(0.18, 0.48, 0.18))

	return &AvatarAsset{
		Label:      "default (3D)",
		Kind:       "3d",
		Model:      head,
		ExtraParts: []rl.Model{torso, visor, ant, armL, armR},
		ModelOK:    true,
		ModelScale: 1.0,
		ModelOff:   rl.NewVector3(0, 0, 0),
	}
}

func loadModelNormalized(path string) *AvatarAsset {
	mdl := rl.LoadModel(path)
	if mdl.MeshCount <= 0 {
		return makeFallback3DAvatar()
	}
	bb := rl.GetModelBoundingBox(mdl)
	cx := (bb.Min.X + bb.Max.X) * 0.5
	cy := (bb.Min.Y + bb.Max.Y) * 0.5
	cz := (bb.Min.Z + bb.Max.Z) * 0.5
	dx := bb.Max.X - bb.Min.X
	dy := bb.Max.Y - bb.Min.Y
	dz := bb.Max.Z - bb.Min.Z
	span := dx
	if dy > span {
		span = dy
	}
	if dz > span {
		span = dz
	}
	if span < 1e-4 {
		span = 1.0
	}
	scale := float32(1.45) / span

	var anims []rl.ModelAnimation
	var names []string
	func() {
		defer func() {
			if r := recover(); r != nil {
				anims = nil
				names = nil
			}
		}()
		loaded := rl.LoadModelAnimations(path)
		if len(loaded) > 0 {
			anims = loaded
			for i := range anims {
				names = append(names, fmt.Sprintf("clip_%d", i))
			}
		}
	}()

	return &AvatarAsset{
		Label:      strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
		Kind:       "3d",
		Model:      mdl,
		ModelOK:    true,
		ModelScale: scale,
		ModelOff:   rl.NewVector3(-cx, -cy, -cz),
		Anims:      anims,
		AnimNames:  names,
	}
}

func loadAvatarAsset(spec string) *AvatarAsset {
	if spec == "" || spec == "default" {
		return makeFallback3DAvatar()
	}
	cand := spec
	if !filepath.IsAbs(cand) {
		cand = filepath.Join(avatarsDir(), spec)
	}
	info, err := os.Stat(cand)
	if err != nil {
		return makeFallback3DAvatar()
	}

	imgExts := map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".bmp": true}
	modelExts := map[string]bool{".glb": true, ".gltf": true, ".obj": true}

	if !info.IsDir() {
		ext := strings.ToLower(filepath.Ext(cand))
		if modelExts[ext] {
			return loadModelNormalized(cand)
		}
		if imgExts[ext] {
			tex := rl.LoadTexture(cand)
			if tex.ID != 0 {
				return &AvatarAsset{
					Label:     strings.TrimSuffix(filepath.Base(cand), filepath.Ext(cand)),
					Kind:      "2d",
					Sprites:   map[string]rl.Texture2D{"neutral": tex},
					Sequences: map[string][]rl.Texture2D{"idle": {tex}},
				}
			}
		}
		return makeFallback3DAvatar()
	}

	av := &AvatarAsset{
		Label:     filepath.Base(cand),
		Kind:      "2d",
		Sprites:   map[string]rl.Texture2D{},
		Sequences: map[string][]rl.Texture2D{},
	}
	entries, err := os.ReadDir(cand)
	if err != nil {
		return makeFallback3DAvatar()
	}
	grouped := map[string][]rl.Texture2D{}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if !imgExts[ext] {
			continue
		}
		tex := rl.LoadTexture(filepath.Join(cand, e.Name()))
		if tex.ID == 0 {
			continue
		}
		stem := strings.ToLower(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
		if idx := strings.LastIndexAny(stem, "_-"); idx != -1 {
			prefix := stem[:idx]
			if _, err := strconv.Atoi(stem[idx+1:]); err == nil && prefix != "" {
				grouped[prefix] = append(grouped[prefix], tex)
				continue
			}
		}
		av.Sprites[stem] = tex
	}
	for prefix, frames := range grouped {
		av.Sequences[prefix] = frames
		if _, ok := av.Sprites[prefix]; !ok && len(frames) > 0 {
			av.Sprites[prefix] = frames[0]
		}
	}
	if len(av.Sprites) > 0 || len(av.Sequences) > 0 {
		return av
	}

	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if modelExts[ext] {
			return loadModelNormalized(filepath.Join(cand, e.Name()))
		}
	}
	return makeFallback3DAvatar()
}

func listAvailableAvatars() []string {
	out := []string{"default"}
	entries, err := os.ReadDir(avatarsDir())
	if err != nil {
		return out
	}
	exts := map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".bmp": true, ".glb": true, ".gltf": true, ".obj": true}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if e.IsDir() || exts[strings.ToLower(filepath.Ext(e.Name()))] {
			out = append(out, e.Name())
		}
	}
	return out
}

type Supervisor struct {
	mu    sync.Mutex
	procs map[string]*exec.Cmd
}

func NewSupervisor() *Supervisor {
	return &Supervisor{procs: map[string]*exec.Cmd{}}
}

func (s *Supervisor) Start(name, cmdStr string) (bool, string) {
	parts := splitShellArgs(cmdStr)
	if len(parts) == 0 {
		return false, "Empty command."
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, ok := s.procs[name]; ok && cur.Process != nil {
		if cur.ProcessState == nil && cur.Process.Signal(syscall.Signal(0)) == nil {
			return true, fmt.Sprintf("%s already running (PID %d).", name, cur.Process.Pid)
		}
	}
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return false, fmt.Sprintf("Failed starting %s: %v", name, err)
	}
	s.procs[name] = cmd
	return true, fmt.Sprintf("Started %s (PID %d).", name, cmd.Process.Pid)
}

func (s *Supervisor) Stop(name string) (bool, string) {
	s.mu.Lock()
	cmd, ok := s.procs[name]
	if ok {
		delete(s.procs, name)
	}
	s.mu.Unlock()
	if !ok || cmd == nil || cmd.Process == nil {
		return false, fmt.Sprintf("%s is not running.", name)
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	done := make(chan struct{}, 1)
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	return true, fmt.Sprintf("Stopped %s.", name)
}

func (s *Supervisor) Restart(name, cmdStr string) (bool, string) {
	_, _ = s.Stop(name)
	return s.Start(name, cmdStr)
}

func (s *Supervisor) PollCrashes() [][2]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var exited [][2]string
	for name, cmd := range s.procs {
		if cmd.ProcessState != nil {
			delete(s.procs, name)
			exited = append(exited, [2]string{name, strconv.Itoa(cmd.ProcessState.ExitCode())})
		} else if cmd.Process != nil {
			if err := cmd.Process.Signal(syscall.Signal(0)); err != nil {
				delete(s.procs, name)
				exited = append(exited, [2]string{name, "exited"})
			}
		}
	}
	return exited
}

func (s *Supervisor) RunningCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, cmd := range s.procs {
		if cmd.Process != nil && cmd.ProcessState == nil && cmd.Process.Signal(syscall.Signal(0)) == nil {
			n++
		}
	}
	return n
}

func (s *Supervisor) StatusSummary(configured map[string]string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(configured) == 0 {
		return "No services configured. Use /svc add <name> <cmd>"
	}
	var parts []string
	for name := range configured {
		cmd, ok := s.procs[name]
		up := ok && cmd.Process != nil && cmd.ProcessState == nil && cmd.Process.Signal(syscall.Signal(0)) == nil
		st := "DOWN"
		if up {
			st = "UP"
		}
		parts = append(parts, fmt.Sprintf("%s:%s", name, st))
	}
	return strings.Join(parts, " | ")
}

func (s *Supervisor) StopAll() {
	s.mu.Lock()
	names := make([]string, 0, len(s.procs))
	for k := range s.procs {
		names = append(names, k)
	}
	s.mu.Unlock()
	for _, n := range names {
		_, _ = s.Stop(n)
	}
}

type VoiceSynth struct {
	mu      sync.Mutex
	enabled bool
	engine  string
	curCmd  *exec.Cmd
}

func NewVoiceSynth(enabled bool) *VoiceSynth {
	v := &VoiceSynth{enabled: enabled}
	for _, bin := range []string{"espeak-ng", "espeak", "spd-say", "say"} {
		if p, err := exec.LookPath(bin); err == nil {
			v.engine = p
			break
		}
	}
	return v
}

func (v *VoiceSynth) StatusStr() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.engine == "" {
		return "TTS engine not found (install espeak-ng or spd-say)"
	}
	state := "OFF"
	if v.enabled {
		state = "ON"
	}
	return fmt.Sprintf("TTS %s (%s)", state, filepath.Base(v.engine))
}

func (v *VoiceSynth) Stop() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.curCmd != nil && v.curCmd.Process != nil {
		_ = v.curCmd.Process.Kill()
		v.curCmd = nil
	}
}

func (v *VoiceSynth) Speak(text string) {
	v.mu.Lock()
	if !v.enabled || v.engine == "" {
		v.mu.Unlock()
		return
	}
	engine := v.engine
	if v.curCmd != nil && v.curCmd.Process != nil {
		_ = v.curCmd.Process.Kill()
		v.curCmd = nil
	}
	v.mu.Unlock()

	reExpr := regexp.MustCompile(`(?i)\[EXPR:[^\]]+\]`)
	reURL := regexp.MustCompile(`https?://\S+`)
	clean := strings.TrimSpace(reURL.ReplaceAllString(reExpr.ReplaceAllString(text, ""), "link"))
	if clean == "" || clean == "Thinking..." || clean == "Zzz..." {
		return
	}
	if len(clean) > 220 {
		clean = clean[:220]
	}

	go func() {
		var cmd *exec.Cmd
		switch filepath.Base(engine) {
		case "espeak-ng", "espeak":
			cmd = exec.Command(engine, "-s", "165", "-p", "42", clean)
		case "spd-say":
			cmd = exec.Command(engine, "-e", clean)
		default:
			cmd = exec.Command(engine, clean)
		}
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		if err := cmd.Start(); err != nil {
			return
		}
		v.mu.Lock()
		v.curCmd = cmd
		v.mu.Unlock()
		_ = cmd.Wait()
	}()
}

func probeMediaActivity() (string, bool, float32) {
	if _, err := exec.LookPath("playerctl"); err == nil {
		if stOut, err := exec.Command("playerctl", "status").Output(); err == nil {
			st := strings.ToLower(strings.TrimSpace(string(stOut)))
			metaOut, _ := exec.Command("playerctl", "metadata", "--format", "{{artist}} - {{title}}").Output()
			track := strings.Trim(strings.TrimSpace(string(metaOut)), " -")
			if st == "playing" {
				return track, true, 0.85
			}
			if track != "" {
				return track, false, 0.08
			}
		}
	}
	if _, err := exec.LookPath("mpc"); err == nil {
		if out, err := exec.Command("mpc", "status").Output(); err == nil {
			s := string(out)
			lines := strings.Split(strings.TrimSpace(s), "\n")
			if strings.Contains(s, "[playing]") && len(lines) > 0 {
				return strings.TrimSpace(lines[0]), true, 0.85
			}
		}
	}
	if runtime.GOOS == "linux" {
		if matches, err := filepath.Glob("/proc/asound/card*/pcm*/sub*/status"); err == nil {
			for _, m := range matches {
				if raw, err := os.ReadFile(m); err == nil && strings.Contains(string(raw), "RUNNING") {
					return "", true, 0.72
				}
			}
		}
	}
	return "", false, 0.0
}

func drawVisualizerBars(x, y, w, h int32, bars []float32, accent rl.Color, dim rl.Color) {
	n := int32(len(bars))
	if n <= 0 {
		return
	}
	gap := int32(2)
	barW := (w - gap*(n-1)) / n
	if barW < 2 {
		barW = 2
	}
	for i := int32(0); i < n; i++ {
		val := bars[i]
		if val < 0.05 {
			val = 0.05
		}
		if val > 1.0 {
			val = 1.0
		}
		bh := int32(float32(h) * val)
		if bh < 2 {
			bh = 2
		}
		bx := x + i*(barW+gap)
		by := y + h - bh
		rl.DrawRectangle(bx, y, barW, h, dim)
		rl.DrawRectangle(bx, by, barW, bh, accent)
	}
}

func evalSafeMath(exprStr string) (float64, error) {
	expr, err := parser.ParseExpr(exprStr)
	if err != nil {
		return 0, err
	}
	var evalNode func(n ast.Expr) (float64, error)
	evalNode = func(n ast.Expr) (float64, error) {
		switch x := n.(type) {
		case *ast.ParenExpr:
			return evalNode(x.X)
		case *ast.BasicLit:
			if x.Kind != token.INT && x.Kind != token.FLOAT {
				return 0, errors.New("unsupported literal")
			}
			return strconv.ParseFloat(x.Value, 64)
		case *ast.UnaryExpr:
			v, err := evalNode(x.X)
			if err != nil {
				return 0, err
			}
			if x.Op == token.SUB {
				return -v, nil
			}
			if x.Op == token.ADD {
				return v, nil
			}
			return 0, errors.New("unsupported unary op")
		case *ast.BinaryExpr:
			l, err := evalNode(x.X)
			if err != nil {
				return 0, err
			}
			r, err := evalNode(x.Y)
			if err != nil {
				return 0, err
			}
			switch x.Op {
			case token.ADD:
				return l + r, nil
			case token.SUB:
				return l - r, nil
			case token.MUL:
				return l * r, nil
			case token.QUO:
				if r == 0 {
					return 0, errors.New("division by zero")
				}
				return l / r, nil
			case token.REM:
				if r == 0 {
					return 0, errors.New("modulo by zero")
				}
				return math.Mod(l, r), nil
			default:
				return 0, errors.New("unsupported op")
			}
		default:
			return 0, errors.New("unsupported expression")
		}
	}
	return evalNode(expr)
}

func widgetsDir() string {
	return filepath.Join(dataDir(), "widgets")
}

func listWidgetScripts() []string {
	_ = os.MkdirAll(widgetsDir(), 0o755)
	entries, err := os.ReadDir(widgetsDir())
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out
}

func resolveWidgetPath(name string) (string, bool) {
	clean := filepath.Base(strings.TrimSpace(name))
	if clean == "" || clean == "." {
		return "", false
	}
	direct := filepath.Join(widgetsDir(), clean)
	if fi, err := os.Stat(direct); err == nil && !fi.IsDir() {
		return direct, true
	}
	for _, ext := range []string{".sh", ".lua", ".py"} {
		cand := direct + ext
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			return cand, true
		}
	}
	return "", false
}

func runWidgetScript(name string) (string, string, error) {
	scriptPath, ok := resolveWidgetPath(name)
	if !ok {
		return "", "", fmt.Errorf("widget '%s' not found in %s", name, widgetsDir())
	}
	var cmd *exec.Cmd
	ext := strings.ToLower(filepath.Ext(scriptPath))
	if ext == ".lua" {
		if interp, err := exec.LookPath("luajit"); err == nil {
			cmd = exec.Command(interp, scriptPath)
		} else if interp, err := exec.LookPath("lua"); err == nil {
			cmd = exec.Command(interp, scriptPath)
		} else {
			cmd = exec.Command(scriptPath)
		}
	} else {
		info, err := os.Stat(scriptPath)
		if err == nil && info.Mode()&0o111 != 0 {
			cmd = exec.Command(scriptPath)
		} else if ext == ".py" {
			cmd = exec.Command("python3", scriptPath)
		} else {
			cmd = exec.Command("/bin/sh", scriptPath)
		}
	}

	out, err := cmd.CombinedOutput()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil {
		errLine := strings.TrimSpace(string(out))
		if errLine == "" {
			errLine = err.Error()
		}
		if len(errLine) > 100 {
			errLine = errLine[:100]
		}
		return "angry", errLine, err
	}

	expr := "neutral"
	var textParts []string
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" {
			continue
		}
		low := strings.ToLower(t)
		if strings.HasPrefix(low, "expr:") {
			val := strings.TrimSpace(t[5:])
			if val == "neutral" || val == "happy" || val == "angry" || val == "surprised" {
				expr = val
				continue
			}
		}
		textParts = append(textParts, t)
	}
	summary := strings.Join(textParts, " | ")
	if summary == "" {
		summary = filepath.Base(scriptPath) + ": OK"
	}
	if len(summary) > 130 {
		summary = summary[:130]
	}
	return expr, summary, nil
}

func createSampleWidget(name string) (string, error) {
	_ = os.MkdirAll(widgetsDir(), 0o755)
	clean := filepath.Base(strings.TrimSpace(name))
	if clean == "" {
		clean = "status.sh"
	}
	if filepath.Ext(clean) == "" {
		clean += ".sh"
	}
	dest := filepath.Join(widgetsDir(), clean)
	if _, err := os.Stat(dest); err == nil {
		return dest, fmt.Errorf("%s already exists", clean)
	}
	var body string
	if strings.EqualFold(filepath.Ext(clean), ".lua") {
		body = "-- Sidecar7 Lua micro-widget (stdout lines shown in bubble)\n" +
			"print('EXPR:happy')\n" +
			"print('Lua widget online @ ' .. os.date('%H:%M'))\n"
	} else {
		body = "#!/bin/sh\n" +
			"# Sidecar7 shell micro-widget (optional first line: EXPR:happy|neutral|angry|surprised)\n" +
			"printf 'EXPR:happy\\n'\n" +
			"printf 'Disk /: %s free\\n' \"$(df -h / | awk 'NR==2 {print $4}')\"\n"
	}
	if err := os.WriteFile(dest, []byte(body), 0o755); err != nil {
		return dest, err
	}
	_ = os.Chmod(dest, 0o755)
	return dest, nil
}

func searchLocalKnowledge(keyword string, memFacts []string, activeProjDir string) []string {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" {
		return nil
	}
	var hits []string
	addHit := func(src, snippet string) {
		s := strings.Join(strings.Fields(snippet), " ")
		if len(s) > 180 {
			s = s[:180]
		}
		hits = append(hits, fmt.Sprintf("[%s] %s", src, s))
	}

	for _, f := range memFacts {
		if strings.Contains(strings.ToLower(f), kw) {
			addHit("memory", f)
		}
	}

	if rawNotes, err := os.ReadFile(filepath.Join(dataDir(), "notes.md")); err == nil {
		for _, ln := range strings.Split(string(rawNotes), "\n") {
			t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ln), "- "))
			if t != "" && strings.Contains(strings.ToLower(t), kw) {
				addHit("notes", t)
			}
		}
	}

	if activeProjDir != "" {
		for _, doc := range []string{"README.md", "SPEC.md", "ROADMAP.md"} {
			dp := filepath.Join(activeProjDir, doc)
			if rawDoc, err := os.ReadFile(dp); err == nil {
				for _, ln := range strings.Split(string(rawDoc), "\n") {
					t := strings.TrimSpace(ln)
					if t != "" && strings.Contains(strings.ToLower(t), kw) {
						addHit(doc, t)
					}
				}
			}
		}
	}

	if len(hits) > 8 {
		hits = hits[len(hits)-8:]
	}
	return hits
}

func readRecentNotes(maxEntries int) (string, int, error) {
	if maxEntries <= 0 {
		maxEntries = 3
	}
	notesPath := filepath.Join(dataDir(), "notes.md")
	raw, err := os.ReadFile(notesPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", 0, nil
		}
		return "", 0, err
	}
	var lines []string
	for _, ln := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(ln)
		if trimmed != "" {
			lines = append(lines, strings.TrimPrefix(trimmed, "- "))
		}
	}
	total := len(lines)
	if total == 0 {
		return "", 0, nil
	}
	start := 0
	if total > maxEntries {
		start = total - maxEntries
	}
	joined := strings.Join(lines[start:], " | ")
	if len(joined) > 160 {
		joined = "..." + joined[len(joined)-157:]
	}
	return joined, total, nil
}

func clearNotesFile() error {
	_ = os.MkdirAll(dataDir(), 0o755)
	notesPath := filepath.Join(dataDir(), "notes.md")
	return os.WriteFile(notesPath, []byte(""), 0o600)
}

func logDiag(msg string) {
	stamp := time.Now().Format("15:04:05")
	fmt.Fprintf(os.Stderr, "[SIDECAR7 %s] %s\n", stamp, msg)
}

func homeDir() string {
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return h
	}
	return os.Getenv("HOME")
}

func dataDir() string {
	return filepath.Join(homeDir(), ".sidecar7")
}

func avatarsDir() string {
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Join(filepath.Dir(exe), "avatars")
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	if wd, err := os.Getwd(); err == nil {
		return filepath.Join(wd, "avatars")
	}
	return filepath.Join(dataDir(), "avatars")
}

func defaultConfig() Config {
	llmURL := os.Getenv("LLAMA_SERVER_URL")
	if llmURL == "" {
		llmURL = "http://127.0.0.1:8080/v1/chat/completions"
	}
	llmModel := os.Getenv("LLAMA_MODEL")
	if llmModel == "" {
		llmModel = "qwen3.5"
	}
	return Config{
		LlamaServerURL: llmURL,
		LlamaModel:     llmModel,
		Avatar:         "default",
		BuddyName:      "Sidecar7",
		Theme:          "cyber97",
		VizEnabled:     true,
		PersonaPrompt: "You are Sidecar7, a laid-back, dry-witted desktop sidecar living in a floating terminal window " +
			"powered by a local LLM. Keep replies concise (1-3 sentences), helpful, and punchy. " +
			"Start EVERY response with exactly one expression tag from: " +
			"[EXPR:neutral], [EXPR:happy], [EXPR:angry], [EXPR:surprised].",
		AccentColor:    [3]int{110, 175, 255},
		Wandering:      true,
		AlwaysOnTop:    true,
		NightMode:      true,
		Mood:           "chill",
		Projects:       map[string]string{},
		Services:       map[string]string{},
		WatchedServers: []ServerTarget{},
		WatchedLogs:    map[string]string{},
		Macros:         map[string]string{},
		RSSFeeds:       []string{},
		RSSPollSec:     rssPollSecDef,
		RadioStations: []RadioStation{
			{Name: "SomaFM DEF CON", URL: "https://ice1.somafm.com/defcon-128-mp3"},
			{Name: "SomaFM Drone Zone", URL: "https://ice1.somafm.com/dronezone-128-mp3"},
			{Name: "Nightride FM", URL: "https://stream.nightride.fm/nightride.m4a"},
		},
		WeatherLoc: "auto",
		RelayURL:   "http://vektor.whitenode45.ddns.net",
		RelayWatch: false,
	}
}

func loadConfig(cfgMu *sync.Mutex) Config {
	_ = os.MkdirAll(dataDir(), 0o755)
	_ = os.MkdirAll(avatarsDir(), 0o755)
	cfg := defaultConfig()
	cfgPath := filepath.Join(dataDir(), "config.json")
	if raw, err := os.ReadFile(cfgPath); err == nil {
		cfgMu.Lock()
		_ = json.Unmarshal(raw, &cfg)
		cfgMu.Unlock()
	}
	cfgMu.Lock()
	if cfg.Projects == nil {
		cfg.Projects = map[string]string{}
	}
	if cfg.Services == nil {
		cfg.Services = map[string]string{}
	}
	if cfg.WatchedLogs == nil {
		cfg.WatchedLogs = map[string]string{}
	}
	if cfg.Macros == nil {
		cfg.Macros = map[string]string{}
	}
	if cfg.Theme == "" {
		cfg.Theme = "cyber97"
	}
	if cfg.RSSPollSec < 60 {
		cfg.RSSPollSec = rssPollSecDef
	}
	out := cfg
	cfgMu.Unlock()
	return out
}

func saveConfig(cfgMu *sync.Mutex, cfg *Config) {
	_ = os.MkdirAll(dataDir(), 0o755)
	cfgMu.Lock()
	raw, err := json.MarshalIndent(*cfg, "", "  ")
	cfgMu.Unlock()
	if err != nil {
		return
	}
	cfgPath := filepath.Join(dataDir(), "config.json")
	tmpPath := cfgPath + ".tmp"
	if err := os.WriteFile(tmpPath, raw, 0o600); err == nil {
		_ = os.Rename(tmpPath, cfgPath)
	}
}

func loadMemory() MemoryData {
	mem := MemoryData{Facts: []string{}, Chats: []ChatMsg{}}
	memPath := filepath.Join(dataDir(), "memory.json")
	if raw, err := os.ReadFile(memPath); err == nil {
		_ = json.Unmarshal(raw, &mem)
	}
	return mem
}

func saveMemory(memMu *sync.Mutex, mem *MemoryData) {
	_ = os.MkdirAll(dataDir(), 0o755)
	memMu.Lock()
	if len(mem.Facts) > 30 {
		mem.Facts = mem.Facts[len(mem.Facts)-30:]
	}
	if len(mem.Chats) > 16 {
		mem.Chats = mem.Chats[len(mem.Chats)-16:]
	}
	raw, err := json.MarshalIndent(*mem, "", "  ")
	memMu.Unlock()
	if err == nil {
		_ = os.WriteFile(filepath.Join(dataDir(), "memory.json"), raw, 0o600)
	}
}

func appendNote(text, projTag string) {
	_ = os.MkdirAll(dataDir(), 0o755)
	stamp := time.Now().Format("2006-01-02 15:04")
	prefix := ""
	if projTag != "" {
		prefix = fmt.Sprintf("[%s] ", projTag)
	}
	line := fmt.Sprintf("- [%s] %s%s\n", stamp, prefix, text)
	f, err := os.OpenFile(filepath.Join(dataDir(), "notes.md"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err == nil {
		defer f.Close()
		_, _ = f.WriteString(line)
	}
}

func appendSessionLog(who, text string) {
	_ = os.MkdirAll(dataDir(), 0o755)
	stamp := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("[%s] %s: %s\n", stamp, who, text)
	f, err := os.OpenFile(filepath.Join(dataDir(), "session.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err == nil {
		defer f.Close()
		_, _ = f.WriteString(line)
	}
}

func splitShellArgs(s string) []string {
	var args []string
	var cur strings.Builder
	var quote rune
	escaped := false
	for _, r := range s {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' && quote != '\'' {
			escaped = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			continue
		}
		if unicode.IsSpace(r) {
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}

func getClipboardText() string {
	cmds := [][]string{
		{"xclip", "-o", "-selection", "clipboard"},
		{"xsel", "-ob"},
		{"wl-paste", "-n"},
	}
	for _, c := range cmds {
		if _, err := exec.LookPath(c[0]); err == nil {
			out, err := exec.Command(c[0], c[1:]...).Output()
			if err == nil {
				s := strings.TrimSpace(string(out))
				if s != "" {
					return s
				}
			}
		}
	}
	if clip := rl.GetClipboardText(); strings.TrimSpace(clip) != "" {
		return strings.TrimSpace(clip)
	}
	return ""
}

func setClipboardText(text string) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	cmds := [][]string{
		{"xclip", "-i", "-selection", "clipboard"},
		{"xsel", "-ib"},
		{"wl-copy"},
	}
	for _, c := range cmds {
		if _, err := exec.LookPath(c[0]); err == nil {
			cmd := exec.Command(c[0], c[1:]...)
			cmd.Stdin = strings.NewReader(text)
			if cmd.Run() == nil {
				return true
			}
		}
	}
	rl.SetClipboardText(text)
	return true
}

func parseHostPort(spec string, defPort int) (string, int, bool) {
	s := strings.TrimSpace(spec)
	if s == "" {
		return "", 0, false
	}
	if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		if err != nil || u.Hostname() == "" {
			return "", 0, false
		}
		p := defPort
		if u.Port() != "" {
			if pv, err := strconv.Atoi(u.Port()); err == nil && pv > 0 && pv <= 65535 {
				p = pv
			}
		} else if strings.EqualFold(u.Scheme, "https") {
			p = 443
		} else if strings.EqualFold(u.Scheme, "http") {
			p = 80
		}
		return u.Hostname(), p, true
	}
	if idx := strings.LastIndex(s, ":"); idx != -1 {
		h := strings.TrimSpace(s[:idx])
		pStr := strings.TrimSpace(s[idx+1:])
		if h != "" && pStr != "" {
			if p, err := strconv.Atoi(pStr); err == nil && p > 0 && p <= 65535 {
				return h, p, true
			}
		}
		return "", 0, false
	}
	return s, defPort, true
}

func probeTCP(host string, port int, timeout time.Duration) (bool, int) {
	t0 := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), timeout)
	if err != nil {
		return false, 0
	}
	_ = conn.Close()
	ms := int(time.Since(t0).Milliseconds())
	if ms < 1 {
		ms = 1
	}
	return true, ms
}

func getSystemVitals() string {
	var parts []string
	parts = append(parts, "OS: "+runtime.GOOS)
	if runtime.GOOS == "linux" {
		if raw, err := os.ReadFile("/proc/loadavg"); err == nil {
			fields := strings.Fields(string(raw))
			if len(fields) >= 2 {
				parts = append(parts, fmt.Sprintf("Load: %s/%s", fields[0], fields[1]))
			}
		}
		if raw, err := os.ReadFile("/proc/meminfo"); err == nil {
			mem := map[string]float64{}
			for _, line := range strings.Split(string(raw), "\n") {
				kv := strings.SplitN(line, ":", 2)
				if len(kv) == 2 {
					numFields := strings.Fields(strings.TrimSpace(kv[1]))
					if len(numFields) > 0 {
						if v, err := strconv.ParseFloat(numFields[0], 64); err == nil {
							mem[strings.TrimSpace(kv[0])] = v
						}
					}
				}
			}
			if tot := mem["MemTotal"]; tot > 0 {
				avail := mem["MemAvailable"]
				if avail == 0 {
					avail = mem["MemFree"]
				}
				usedGB := (tot - avail) / (1024 * 1024)
				totGB := tot / (1024 * 1024)
				parts = append(parts, fmt.Sprintf("RAM: %.1f/%.1fGB", usedGB, totGB))
			}
		}
	}
	if _, err := exec.LookPath("nvidia-smi"); err == nil {
		out, err := exec.Command("nvidia-smi", "--query-gpu=memory.used,memory.total,temperature.gpu", "--format=csv,noheader,nounits").Output()
		if err == nil {
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			if len(lines) > 0 && strings.TrimSpace(lines[0]) != "" {
				cols := strings.Split(lines[0], ",")
				if len(cols) >= 3 {
					parts = append(parts, fmt.Sprintf("GPU: %s/%sMB %sC", strings.TrimSpace(cols[0]), strings.TrimSpace(cols[1]), strings.TrimSpace(cols[2])))
				}
			}
		}
	}
	return strings.Join(parts, " | ")
}

func getGPUTemp() (int, bool) {
	if _, err := exec.LookPath("nvidia-smi"); err != nil {
		return 0, false
	}
	out, err := exec.Command("nvidia-smi", "--query-gpu=temperature.gpu", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return 0, false
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 0 {
		return 0, false
	}
	t, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		return 0, false
	}
	return t, true
}

func buildProjectContext(rootDir string) string {
	clean := filepath.Clean(rootDir)
	info, err := os.Stat(clean)
	if err != nil || !info.IsDir() {
		return ""
	}
	var entries []string
	_ = filepath.WalkDir(clean, func(p string, d os.DirEntry, err error) error {
		if err != nil || len(entries) >= 40 {
			return filepath.SkipDir
		}
		base := d.Name()
		if d.IsDir() && (strings.HasPrefix(base, ".") || base == "node_modules" || base == "vendor" || base == "target") {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			if rel, err := filepath.Rel(clean, p); err == nil {
				entries = append(entries, rel)
			}
		}
		return nil
	})
	var b strings.Builder
	fmt.Fprintf(&b, "Project: %s\nFiles: %s\n", filepath.Base(clean), strings.Join(entries, ", "))
	for _, doc := range []string{"README.md", "SPEC.md", "ROADMAP.md"} {
		dp := filepath.Join(clean, doc)
		if raw, err := os.ReadFile(dp); err == nil {
			s := strings.Join(strings.Fields(string(raw)), " ")
			if len(s) > 220 {
				s = s[:220]
			}
			fmt.Fprintf(&b, "%s: %s\n", doc, s)
		}
	}
	out := b.String()
	if len(out) > 1100 {
		out = out[:1100]
	}
	return out
}

func captureScreenRegion(fullScreen bool) (string, error) {
	snapsDir := filepath.Join(dataDir(), "snaps")
	_ = os.MkdirAll(snapsDir, 0o755)
	dest := filepath.Join(snapsDir, fmt.Sprintf("snap_%s.png", time.Now().Format("20060102_150405")))

	if _, err := exec.LookPath("grim"); err == nil {
		if fullScreen {
			if err := exec.Command("grim", dest).Run(); err == nil {
				return dest, nil
			}
		} else if _, err := exec.LookPath("slurp"); err == nil {
			geomOut, err := exec.Command("slurp").Output()
			if err != nil {
				return "", errors.New("screen selection cancelled")
			}
			geom := strings.TrimSpace(string(geomOut))
			if geom != "" {
				if err := exec.Command("grim", "-g", geom, dest).Run(); err == nil {
					return dest, nil
				}
			}
		}
	}

	if _, err := exec.LookPath("maim"); err == nil {
		args := []string{dest}
		if !fullScreen {
			args = []string{"-s", dest}
		}
		if err := exec.Command("maim", args...).Run(); err != nil {
			return "", errors.New("maim capture cancelled or failed")
		}
		return dest, nil
	}

	if _, err := exec.LookPath("scrot"); err == nil {
		args := []string{dest}
		if !fullScreen {
			args = []string{"-s", dest}
		}
		if err := exec.Command("scrot", args...).Run(); err != nil {
			return "", errors.New("scrot capture cancelled or failed")
		}
		return dest, nil
	}

	if _, err := exec.LookPath("import"); err == nil {
		args := []string{dest}
		if fullScreen {
			args = []string{"-window", "root", dest}
		}
		if err := exec.Command("import", args...).Run(); err != nil {
			return "", errors.New("import capture cancelled or failed")
		}
		return dest, nil
	}

	return "", errors.New("install scrot, maim, grim+slurp, or imagemagick (import) for /snap")
}

func runOCRIfAvailable(imgPath string) string {
	tessBin, err := exec.LookPath("tesseract")
	if err != nil {
		return ""
	}
	out, err := exec.Command(tessBin, imgPath, "stdout", "--psm", "6").Output()
	if err != nil {
		return ""
	}
	cleaned := strings.TrimSpace(strings.Join(strings.Fields(string(out)), " "))
	if len(cleaned) > 2200 {
		cleaned = cleaned[:2200]
	}
	return cleaned
}

func queryLlamaWithImage(serverURL, model, sysPrompt, prompt, imgPath string, maxTokens int) (string, string, error) {
	rawImg, err := os.ReadFile(imgPath)
	if err != nil {
		return "angry", "", err
	}
	dataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(rawImg)

	reqBody := map[string]any{
		"model": model,
		"messages": []map[string]any{
			{
				"role":    "system",
				"content": sysPrompt,
			},
			{
				"role": "user",
				"content": []map[string]any{
					{"type": "text", "text": prompt},
					{"type": "image_url", "image_url": map[string]string{"url": dataURI}},
				},
			},
		},
		"temperature": 0.65,
		"max_tokens":  maxTokens,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "angry", "", err
	}
	client := &http.Client{Timeout: 45 * time.Second}
	req, err := http.NewRequest("POST", serverURL, bytes.NewReader(payload))
	if err != nil {
		return "angry", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "angry", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "angry", "", errors.New("install tesseract for text OCR or load a vision mmproj in llama-server")
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "angry", "", err
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Choices) == 0 {
		return "angry", "", errors.New("unexpected vision LLM response")
	}
	expr, reply := parseExpressionAndText(parsed.Choices[0].Message.Content)
	return expr, reply, nil
}

func stripHTMLToText(rawHTML string) (string, string) {
	cleaned := rawHTML
	skipTags := []string{"script", "style", "noscript", "svg", "nav", "footer", "header", "aside"}
	for _, tag := range skipTags {
		reTagBlock := regexp.MustCompile(`(?is)<` + tag + `\b[^>]*>.*?</` + tag + `>`)
		cleaned = reTagBlock.ReplaceAllString(cleaned, " ")
	}

	title := ""
	reTitle := regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	if m := reTitle.FindStringSubmatch(cleaned); len(m) > 1 {
		title = strings.TrimSpace(strings.Join(strings.Fields(html.UnescapeString(m[1])), " "))
	}

	reBlock := regexp.MustCompile(`(?i)</?(p|div|br|li|tr|h[1-6]|section|article)[^>]*>`)
	cleaned = reBlock.ReplaceAllString(cleaned, " ")
	reTags := regexp.MustCompile(`<[^>]+>`)
	text := reTags.ReplaceAllString(cleaned, " ")
	text = strings.TrimSpace(strings.Join(strings.Fields(html.UnescapeString(text)), " "))
	if len(text) > 3200 {
		text = text[:3200]
	}
	if len(title) > 120 {
		title = title[:120]
	}
	return title, text
}

func fetchURLReadable(rawURL string) (string, string, error) {
	target := strings.TrimSpace(rawURL)
	if !regexp.MustCompile(`(?i)^https?://`).MatchString(target) {
		target = "https://" + target
	}
	client := &http.Client{Timeout: 14 * time.Second}
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 262144))
	if err != nil {
		return "", "", err
	}
	finalURL := target
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	title, text := stripHTMLToText(string(bodyBytes))
	if title == "" {
		title = finalURL
	}
	return title, text, nil
}

func parseExpressionAndText(raw string) (string, string) {
	expr := "neutral"
	reExpr := regexp.MustCompile(`(?i)\[EXPR:(neutral|happy|angry|surprised)\]`)
	if m := reExpr.FindStringSubmatch(raw); len(m) > 1 {
		expr = strings.ToLower(m[1])
		raw = reExpr.ReplaceAllString(raw, "")
	}
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		cleaned = "..."
	}
	return expr, cleaned
}

func normalizeLLMCompletionsURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("empty LLM URL")
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid URL: %s", raw)
	}
	p := strings.TrimRight(u.Path, "/")
	if p == "" {
		u.Path = "/v1/chat/completions"
	} else if p == "/v1" {
		u.Path = "/v1/chat/completions"
	}
	return u.String(), nil
}

func llamaBaseURL(serverURL string) string {
	u, err := url.Parse(serverURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "http://127.0.0.1:8080"
	}
	return u.Scheme + "://" + u.Host
}

func fetchLlamaModels(serverURL string) ([]string, error) {
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get(llamaBaseURL(serverURL) + "/v1/models")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("/v1/models HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 262144))
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	var ids []string
	for _, d := range parsed.Data {
		if strings.TrimSpace(d.ID) != "" {
			ids = append(ids, strings.TrimSpace(d.ID))
		}
	}
	return ids, nil
}

func queryLlama(serverURL, model string, messages []ChatMsg, maxTokens int) (string, string, error) {
	reqBody := map[string]any{
		"model":       model,
		"messages":    messages,
		"temperature": 0.72,
		"max_tokens":  maxTokens,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "angry", "", err
	}
	client := &http.Client{Timeout: 45 * time.Second}
	req, err := http.NewRequest("POST", serverURL, bytes.NewReader(payload))
	if err != nil {
		return "angry", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "angry", "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "angry", "", err
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Choices) == 0 {
		return "angry", "", errors.New("unexpected LLM response format")
	}
	expr, reply := parseExpressionAndText(parsed.Choices[0].Message.Content)
	return expr, reply, nil
}

func fetchLlamaSlots(serverURL string) (int, int, error) {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(llamaBaseURL(serverURL) + "/slots")
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 262144))
	if err != nil {
		return 0, 0, err
	}
	var slots []map[string]any
	if err := json.Unmarshal(raw, &slots); err != nil {
		return 0, 0, err
	}
	busy := 0
	for _, sl := range slots {
		if proc, ok := sl["is_processing"].(bool); ok && proc {
			busy++
			continue
		}
		if st, ok := sl["state"].(string); ok {
			ls := strings.ToLower(st)
			if ls == "processing" || ls == "busy" || ls == "active" {
				busy++
			}
		}
	}
	return busy, len(slots), nil
}

func pollRSSOnce(feeds []string, seen map[string]bool) ([]string, map[string]bool) {
	var newTitles []string
	client := &http.Client{Timeout: 12 * time.Second}
	reItem := regexp.MustCompile(`(?is)<item\b[^>]*>(.*?)</item>|<entry\b[^>]*>(.*?)</entry>`)
	reTitle := regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reGUID := regexp.MustCompile(`(?is)<guid[^>]*>(.*?)</guid>|<id[^>]*>(.*?)</id>`)

	for _, fURL := range feeds {
		u := strings.TrimSpace(fURL)
		if u == "" {
			continue
		}
		req, err := http.NewRequest("GET", u, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Sidecar7-RSS/1.0")
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		raw, err := io.ReadAll(io.LimitReader(resp.Body, 524288))
		_ = resp.Body.Close()
		if err != nil {
			continue
		}
		matches := reItem.FindAllStringSubmatch(string(raw), -1)
		for _, m := range matches {
			block := m[1]
			if block == "" {
				block = m[2]
			}
			tMatch := reTitle.FindStringSubmatch(block)
			if len(tMatch) < 2 {
				continue
			}
			title := strings.TrimSpace(strings.Join(strings.Fields(html.UnescapeString(stripCDATA(tMatch[1]))), " "))
			uid := title
			if gMatch := reGUID.FindStringSubmatch(block); len(gMatch) > 1 {
				g := strings.TrimSpace(stripCDATA(gMatch[1]))
				if g == "" && len(gMatch) > 2 {
					g = strings.TrimSpace(stripCDATA(gMatch[2]))
				}
				if g != "" {
					uid = g
				}
			}
			if title != "" && uid != "" && !seen[uid] {
				seen[uid] = true
				newTitles = append(newTitles, title)
			}
		}
	}
	return newTitles, seen
}

func stripCDATA(s string) string {
	s = strings.TrimPrefix(s, "<![CDATA[")
	s = strings.TrimSuffix(s, "]]>")
	return s
}

func installGitPostCommitHook(targetDir string) (bool, string) {
	cur := filepath.Clean(targetDir)
	gitDir := ""
	for {
		cand := filepath.Join(cur, ".git")
		if info, err := os.Stat(cand); err == nil && info.IsDir() {
			gitDir = cand
			break
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return false, "No .git repository found."
		}
		cur = parent
	}
	hooksDir := filepath.Join(gitDir, "hooks")
	_ = os.MkdirAll(hooksDir, 0o755)
	hookPath := filepath.Join(hooksDir, "post-commit")
	snippet := "\n# --- Sidecar7 IPC post-commit trigger ---\n" +
		"if [ -p \"${HOME}/.sidecar7/sidecar7.pipe\" ]; then\n" +
		"  _sb_msg=$(git log -1 --pretty='%h %s' 2>/dev/null | head -c 90)\n" +
		"  [ -n \"$_sb_msg\" ] && printf 'say happy Commit: %s\\n' \"$_sb_msg\" > \"${HOME}/.sidecar7/sidecar7.pipe\" 2>/dev/null &\n" +
		"fi\n"
	existing, _ := os.ReadFile(hookPath)
	if strings.Contains(string(existing), "Sidecar7 IPC post-commit trigger") {
		return true, "post-commit hook already installed."
	}
	prefix := ""
	if len(existing) == 0 {
		prefix = "#!/bin/sh\n"
	}
	f, err := os.OpenFile(hookPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o755)
	if err != nil {
		return false, fmt.Sprintf("Hook write error: %v", err)
	}
	defer f.Close()
	_, _ = f.WriteString(prefix + snippet)
	_ = os.Chmod(hookPath, 0o755)
	return true, fmt.Sprintf("Installed post-commit hook in %s.", filepath.Base(cur))
}

func applyWindowMakerHints() (bool, string) {
	defsDir := filepath.Join(homeDir(), "GNUstep", "Defaults")
	attrPath := filepath.Join(defsDir, "WMWindowAttributes")
	_ = os.MkdirAll(defsDir, 0o755)

	rule := "  Sidecar7 = {\n    NoTitlebar = No;\n    KeepOnTop = Yes;\n    StartMiniaturized = No;\n  };\n"
	attrMsg := "Created WMWindowAttributes with Sidecar7 rule."
	if raw, err := os.ReadFile(attrPath); err == nil {
		content := string(raw)
		if strings.Contains(content, "Sidecar7 =") {
			attrMsg = "Sidecar7 already in WMWindowAttributes."
		} else {
			_ = os.WriteFile(attrPath+".bak", raw, 0o600)
			if idx := strings.LastIndex(content, "}"); idx != -1 {
				updated := content[:idx] + rule + content[idx:]
				if err := os.WriteFile(attrPath, []byte(updated), 0o600); err == nil {
					attrMsg = "Updated WMWindowAttributes (.bak saved)."
				} else {
					return false, fmt.Sprintf("Failed updating WMWindowAttributes: %v", err)
				}
			}
		}
	} else {
		if err := os.WriteFile(attrPath, []byte("{\n"+rule+"}\n"), 0o600); err != nil {
			return false, fmt.Sprintf("Failed writing WMWindowAttributes: %v", err)
		}
	}

	wmLibDir := filepath.Join(homeDir(), "GNUstep", "Library", "WindowMaker")
	autostartPath := filepath.Join(wmLibDir, "autostart")
	_ = os.MkdirAll(wmLibDir, 0o755)

	binPath := filepath.Join(homeDir(), ".local", "bin", "sidecar7")
	if exe, err := os.Executable(); err == nil && exe != "" {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil && !strings.Contains(resolved, "/go-build") {
			binPath = resolved
		} else if !strings.Contains(exe, "/go-build") {
			binPath = exe
		}
	}

	autoBlock := "\n# --- Sidecar7 Window Maker autostart ---\n" +
		"if ! pgrep -x sidecar7 >/dev/null 2>&1; then\n" +
		fmt.Sprintf("  (sleep 2 && %q >/dev/null 2>&1 &)\n", binPath) +
		"fi\n"

	existingAuto, err := os.ReadFile(autostartPath)
	autoMsg := "Updated Window Maker autostart."
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return false, fmt.Sprintf("Failed reading autostart: %v", err)
		}
		header := "#!/bin/sh\n" + autoBlock
		if err := os.WriteFile(autostartPath, []byte(header), 0o755); err != nil {
			return false, fmt.Sprintf("Failed creating autostart: %v", err)
		}
		autoMsg = "Created Window Maker autostart."
	} else {
		if strings.Contains(string(existingAuto), "Sidecar7 Window Maker autostart") {
			autoMsg = "Sidecar7 already in autostart."
		} else {
			_ = os.WriteFile(autostartPath+".bak", existingAuto, 0o600)
			prefix := ""
			if len(existingAuto) == 0 {
				prefix = "#!/bin/sh\n"
			}
			f, err := os.OpenFile(autostartPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o755)
			if err != nil {
				return false, fmt.Sprintf("Failed appending autostart: %v", err)
			}
			_, writeErr := f.WriteString(prefix + autoBlock)
			_ = f.Close()
			if writeErr != nil {
				return false, fmt.Sprintf("Failed writing autostart: %v", writeErr)
			}
		}
	}
	_ = os.Chmod(autostartPath, 0o755)

	return true, attrMsg + " " + autoMsg
}

func startIPCAndWebhook(cmdQueue chan<- string, stopCh <-chan struct{}) (net.Listener, *http.Server) {
	_ = os.MkdirAll(dataDir(), 0o755)
	sockPath := filepath.Join(dataDir(), "sidecar7.sock")
	pipePath := filepath.Join(dataDir(), "sidecar7.pipe")

	var sockListener net.Listener
	_ = os.Remove(sockPath)
	if ln, err := net.Listen("unix", sockPath); err == nil {
		sockListener = ln
		go func() {
			for {
				select {
				case <-stopCh:
					return
				default:
				}
				if tcpLn, ok := ln.(*net.UnixListener); ok {
					_ = tcpLn.SetDeadline(time.Now().Add(500 * time.Millisecond))
				}
				conn, err := ln.Accept()
				if err != nil {
					continue
				}
				go func(c net.Conn) {
					defer c.Close()
					_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
					sc := bufio.NewScanner(c)
					for sc.Scan() {
						line := strings.TrimSpace(sc.Text())
						if line != "" {
							select {
							case cmdQueue <- line:
							case <-stopCh:
								return
							}
						}
					}
				}(conn)
			}
		}()
	}

	if _, err := os.Stat(pipePath); errors.Is(err, os.ErrNotExist) {
		_ = syscall.Mkfifo(pipePath, 0o600)
	}
	go func() {
		for {
			select {
			case <-stopCh:
				return
			default:
			}
			fd, err := syscall.Open(pipePath, syscall.O_RDONLY|syscall.O_NONBLOCK, 0)
			if err != nil {
				select {
				case <-stopCh:
					return
				case <-time.After(500 * time.Millisecond):
					continue
				}
			}
			f := os.NewFile(uintptr(fd), pipePath)
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if line != "" {
					select {
					case cmdQueue <- line:
					case <-stopCh:
						_ = f.Close()
						return
					}
				}
			}
			_ = f.Close()
			select {
			case <-stopCh:
				return
			case <-time.After(250 * time.Millisecond):
			}
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 65536))
		_ = r.Body.Close()
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		trimmed := strings.TrimSpace(string(body))
		if trimmed != "" {
			var obj map[string]any
			if json.Unmarshal([]byte(trimmed), &obj) == nil && obj != nil {
				if c, ok := obj["cmd"].(string); ok && strings.TrimSpace(c) != "" {
					select {
					case cmdQueue <- strings.TrimSpace(c):
					case <-stopCh:
					}
				} else if txt, ok := obj["text"].(string); ok && strings.TrimSpace(txt) != "" {
					exp := "neutral"
					if e, ok := obj["expr"].(string); ok && strings.TrimSpace(e) != "" {
						exp = strings.TrimSpace(e)
					}
					select {
					case cmdQueue <- fmt.Sprintf("say %s %s", exp, strings.TrimSpace(txt)):
					case <-stopCh:
					}
				}
			} else {
				for _, line := range strings.Split(trimmed, "\n") {
					if strings.TrimSpace(line) != "" {
						select {
						case cmdQueue <- strings.TrimSpace(line):
						case <-stopCh:
						}
					}
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}` + "\n"))
	})

	srv := &http.Server{
		Addr:              webhookAddr,
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logDiag(fmt.Sprintf("Webhook listener note: %v", err))
		}
	}()

	return sockListener, srv
}

func drawWrappedBubble(text string, x, y, w, h int32, th ThemeStyle) {
	if th.Beveled {
		rl.DrawRectangle(x, y, w, h, th.BubbleBg)
		drawBevelBox(x, y, w, h, th.BevelDark, th.BevelLight)
	} else {
		rl.DrawRectangleRounded(rl.NewRectangle(float32(x), float32(y), float32(w), float32(h)), 0.14, 6, th.BubbleBg)
		rl.DrawRectangleRoundedLines(rl.NewRectangle(float32(x), float32(y), float32(w), float32(h)), 0.14, 6, th.Accent)
	}

	words := strings.Fields(text)
	var lines []string
	cur := ""
	maxChars := int(w-16) / 7
	if maxChars < 12 {
		maxChars = 12
	}
	for _, wd := range words {
		if utf8.RuneCountInString(wd) > maxChars {
			wd = string([]rune(wd)[:maxChars])
		}
		test := wd
		if cur != "" {
			test = cur + " " + wd
		}
		if utf8.RuneCountInString(test) <= maxChars {
			cur = test
		} else {
			if cur != "" {
				lines = append(lines, cur)
			}
			cur = wd
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) > 5 {
		lines = lines[:5]
	}
	yy := y + 6
	for _, ln := range lines {
		rl.DrawText(ln, x+8, yy, 13, th.BubbleFg)
		yy += 14
	}
}

func main() {
	_ = os.Setenv("SDL_VIDEO_X11_WMCLASS", "Sidecar7")

	var cfgMu sync.Mutex
	var stateMu sync.Mutex
	var memMu sync.Mutex

	cfg := loadConfig(&cfgMu)
	mem := loadMemory()
	triggers := NewTriggerEngine()
	supervisor := NewSupervisor()
	deck := NewAudioDeck()
	doors := NewDoorGames()
	meshMon := NewMeshMonitor()
	tts := NewVoiceSynth(cfg.VoiceEnabled)
	cmdQueue := make(chan string, 64)
	stopCh := make(chan struct{})

	sockLn, webhookSrv := startIPCAndWebhook(cmdQueue, stopCh)

	curW, curH := winW, winH
	if cfg.DockMode {
		curW, curH = dockSize, dockSize
	}
	if cfg.Borderless || cfg.DockMode {
		rl.SetConfigFlags(rl.FlagWindowUndecorated)
	}
	rl.InitWindow(curW, curH, cfg.BuddyName)
	rl.SetTargetFPS(targetFPS)

	screenW := int32(rl.GetMonitorWidth(0))
	screenH := int32(rl.GetMonitorHeight(0))
	if screenW <= 0 {
		screenW = 1280
	}
	if screenH <= 0 {
		screenH = 800
	}

	winX := float32(screenW-curW) / 2
	winY := float32(screenH - curH - 48)
	if cfg.WinX != nil && cfg.WinY != nil {
		winX = float32(*cfg.WinX)
		winY = float32(*cfg.WinY)
	}
	clampPos := func(x, y float32, w, h int32) (float32, float32) {
		maxX := float32(screenW - w)
		maxY := float32(screenH - h)
		if maxX < 0 {
			maxX = 0
		}
		if maxY < 0 {
			maxY = 0
		}
		if x < 0 {
			x = 0
		} else if x > maxX {
			x = maxX
		}
		if y < 0 {
			y = 0
		} else if y > maxY {
			y = maxY
		}
		return x, y
	}
	winX, winY = clampPos(winX, winY, curW, curH)
	rl.SetWindowPosition(int(winX), int(winY))

	avatar := loadAvatarAsset(cfg.Avatar)
	startTime := time.Now()
	vx := wanderSpeed
	yawDeg := float32(0.0)

	expr := "happy"
	mood := cfg.Mood
	themeName := cfg.Theme
	vizEnabled := cfg.VizEnabled
	bubbleText := cfg.BuddyName + " online. [1-4] snap/dock | [Ctrl+P] palette | /pack /relay /proj"
	bubbleUntil := time.Now().Add(7 * time.Second)
	unreadDockAlert := false
	thinking := false
	fetchingURL := false
	capturingSnap := false
	checkingServers := false
	checkingMesh := false
	checkingWeather := false
	checkingGit := false
	checkingVet := false
	checkingRelay := false
	wandering := cfg.Wandering
	sitting := cfg.Sitting
	sleeping := false
	dockMode := cfg.DockMode
	nightMode := cfg.NightMode
	clipWatch := cfg.ClipWatch
	lastActivity := time.Now()
	lastAmbient := time.Now()
	lastServerPoll := time.Time{}
	lastSlotPoll := time.Time{}
	lastGitPoll := time.Time{}
	lastRelayPoll := time.Time{}
	lastRSSPoll := time.Time{}
	lastThermalPoll := time.Time{}
	lastMediaPoll := time.Time{}
	lastMeshPoll := time.Time{}
	lastWeatherPoll := time.Time{}
	lastClipPoll := time.Now()
	lastWatchPoll := time.Now()
	lastTailPoll := time.Now()
	lastWidgetPoll := time.Time{}
	lastSeenClip := getClipboardText()
	thermalWarnedAt := time.Time{}

	audioPlaying := false
	audioEnergy := float32(0.0)
	nowPlayingTicker := ""
	relayTicker := ""
	vizBars := make([]float32, 8)
	weatherBadge := ""
	gitBadge := ""
	lastVetDiag := ""

	var activeTimerEnd time.Time
	var activeTimerLabel string
	var pomo *PomoState
	var pendingRunCmd string
	var watchedPort *int
	var watchedPortUp *bool
	if cfg.WatchedPort != nil {
		p := *cfg.WatchedPort
		watchedPort = &p
		up, _ := probeTCP("127.0.0.1", p, 1500*time.Millisecond)
		watchedPortUp = &up
	}
	var tailPath string
	var tailOffset int64
	var watchedWidget string
	var watchedWidgetBadge string

	projCtx := ""
	if cfg.ActiveProject != "" {
		if pdir, ok := cfg.Projects[cfg.ActiveProject]; ok {
			projCtx = buildProjectContext(pdir)
		}
	}

	serverStates := map[string]ServerStatus{}
	busySlots := 0
	totalSlots := 0
	rssSeen := map[string]bool{}
	logOffsets := map[string]int64{}
	for k, lp := range cfg.WatchedLogs {
		if fi, err := os.Stat(lp); err == nil {
			logOffsets[k] = fi.Size()
		}
	}

	inputActive := false
	var inputBuf []rune
	paletteOpen := false
	var paletteBuf []rune
	paletteIdx := 0
	menuOpen := false
	var menuPos rl.Vector2
	dragging := false
	var dragStartMouse rl.Vector2
	var dragStartWin rl.Vector2
	dragMoved := false

	say := func(newExpr, msg string, durSec float64, speak bool) {
		cfgMu.Lock()
		name := cfg.BuddyName
		cfgMu.Unlock()

		stateMu.Lock()
		expr = newExpr
		bubbleText = msg
		bubbleUntil = time.Now().Add(time.Duration(durSec * float64(time.Second)))
		sleeping = false
		if dockMode {
			unreadDockAlert = true
		}
		shouldSpeak := speak && tts.enabled
		stateMu.Unlock()

		appendSessionLog(name, fmt.Sprintf("[%s] %s", newExpr, msg))
		if shouldSpeak {
			tts.Speak(msg)
		}
	}

	applyTriggerEvent := func(text, fallbackExpr string, fallbackSpeak bool) (string, bool, bool) {
		m, ok := triggers.Eval(text)
		if !ok {
			return fallbackExpr, fallbackSpeak, false
		}
		if m.Anim != "" {
			stateMu.Lock()
			_, _ = avatar.SetAnimByName(m.Anim)
			stateMu.Unlock()
		}
		return m.Expr, m.Speak || fallbackSpeak, true
	}

	resolveActiveRepoDir := func() string {
		cfgMu.Lock()
		dir := ""
		if cfg.ActiveProject != "" {
			dir = cfg.Projects[cfg.ActiveProject]
		}
		cfgMu.Unlock()
		if strings.TrimSpace(dir) == "" {
			dir, _ = os.Getwd()
		}
		return dir
	}

	setProjCtx := func(val string) {
		stateMu.Lock()
		projCtx = val
		stateMu.Unlock()
	}

	getProjCtx := func() string {
		stateMu.Lock()
		defer stateMu.Unlock()
		return projCtx
	}

	setLastVetDiag := func(val string) {
		stateMu.Lock()
		lastVetDiag = val
		stateMu.Unlock()
	}

	getLastVetDiag := func() string {
		stateMu.Lock()
		defer stateMu.Unlock()
		return lastVetDiag
	}

	buildMessages := func(userPrompt, liveCtx string) []ChatMsg {
		cfgMu.Lock()
		sysPrompt := cfg.PersonaPrompt
		bName := cfg.BuddyName
		cfgMu.Unlock()

		stateMu.Lock()
		curMood := mood
		nm := nightMode
		stateMu.Unlock()
		curProjCtx := getProjCtx()

		memMu.Lock()
		factsCopy := append([]string(nil), mem.Facts...)
		chatsCopy := append([]ChatMsg(nil), mem.Chats...)
		memMu.Unlock()

		hr := time.Now().Hour()
		nightHint := ""
		if nm && hr >= 0 && hr < 3 {
			nightHint = " Late night (00:00-03:00): lean slightly eerie and glitchy."
		}
		sys := sysPrompt + fmt.Sprintf(" Name: %s. Mood: %s.%s", bName, curMood, nightHint)
		if len(factsCopy) > 0 {
			sys += " Saved facts: " + strings.Join(factsCopy[maxInt(0, len(factsCopy)-10):], "; ")
		}
		if curProjCtx != "" {
			sys += "\nProject context:\n" + curProjCtx
		}
		if liveCtx != "" {
			sys += "\nLive context: " + liveCtx
		}
		msgs := []ChatMsg{{Role: "system", Content: sys}}
		startIdx := maxInt(0, len(chatsCopy)-10)
		msgs = append(msgs, chatsCopy[startIdx:]...)
		msgs = append(msgs, ChatMsg{Role: "user", Content: userPrompt})
		return msgs
	}

	askLLM := func(userPrompt, liveCtx string, maxTokens int) bool {
		stateMu.Lock()
		if thinking {
			stateMu.Unlock()
			return false
		}
		thinking = true
		expr = "surprised"
		bubbleText = "Thinking..."
		bubbleUntil = time.Now().Add(35 * time.Second)
		stateMu.Unlock()

		cfgMu.Lock()
		srvURL := cfg.LlamaServerURL
		mdl := cfg.LlamaModel
		cfgMu.Unlock()

		appendSessionLog("USER", userPrompt)
		msgs := buildMessages(userPrompt, liveCtx)
		go func() {
			rExpr, reply, err := queryLlama(srvURL, mdl, msgs, maxTokens)
			stateMu.Lock()
			thinking = false
			stateMu.Unlock()
			if err != nil {
				say("angry", fmt.Sprintf("LLM error: %v", err), 8.0, true)
				return
			}
			say(rExpr, reply, 11.0, true)
			shortU := userPrompt
			if len(shortU) > 500 {
				shortU = shortU[:500]
			}
			memMu.Lock()
			mem.Chats = append(mem.Chats, ChatMsg{Role: "user", Content: shortU})
			mem.Chats = append(mem.Chats, ChatMsg{Role: "assistant", Content: fmt.Sprintf("[EXPR:%s] %s", rExpr, reply)})
			memMu.Unlock()
			saveMemory(&memMu, &mem)
		}()
		return true
	}

	pollRelayAsync := func(manual bool) {
		cfgMu.Lock()
		rURL := cfg.RelayURL
		cfgMu.Unlock()

		stateMu.Lock()
		if checkingRelay {
			stateMu.Unlock()
			return
		}
		checkingRelay = true
		stateMu.Unlock()

		if manual {
			say("surprised", "Polling VektorWeb relay...", 10.0, false)
		}
		go func() {
			tkr, sum, ok := pollVektorRelay(rURL)
			stateMu.Lock()
			checkingRelay = false
			relayTicker = tkr
			stateMu.Unlock()

			if manual {
				if ok {
					say("happy", sum, 8.5, false)
				} else {
					say("angry", sum, 7.0, false)
				}
			}
		}()
	}

	draftCommitMsgAsync := func() {
		repoDir := resolveActiveRepoDir()
		stateMu.Lock()
		if thinking || checkingGit {
			stateMu.Unlock()
			say("neutral", "Already thinking or checking git.", 3.5, false)
			return
		}
		thinking = true
		expr = "surprised"
		bubbleText = "Drafting commit msg..."
		bubbleUntil = time.Now().Add(30 * time.Second)
		stateMu.Unlock()

		cfgMu.Lock()
		srvURL := cfg.LlamaServerURL
		mdl := cfg.LlamaModel
		cfgMu.Unlock()

		go func() {
			branch, dirtyCnt, _, diffStr, err := inspectGitRepo(repoDir)
			if err != nil {
				stateMu.Lock()
				thinking = false
				stateMu.Unlock()
				say("angry", err.Error(), 6.0, false)
				return
			}
			if dirtyCnt == 0 {
				stateMu.Lock()
				thinking = false
				stateMu.Unlock()
				say("neutral", fmt.Sprintf("Git [%s]: working tree clean.", branch), 5.5, false)
				return
			}
			crumbs, _, _ := readRecentCrumbs(4)
			var promptBuf strings.Builder
			fmt.Fprintf(&promptBuf, "Write a single-line conventional git commit message (<=72 chars, no quotes or markdown) for branch '%s'.\n", branch)
			if crumbs != "" {
				fmt.Fprintf(&promptBuf, "Session breadcrumbs: %s\n", crumbs)
			}
			if diffStr != "" {
				fmt.Fprintf(&promptBuf, "%s\n", diffStr)
			}
			_, reply, qErr := queryLlama(srvURL, mdl, buildMessages(promptBuf.String(), getSystemVitals()), 60)
			stateMu.Lock()
			thinking = false
			stateMu.Unlock()
			if qErr != nil {
				say("angry", fmt.Sprintf("Commit msg failed: %v", qErr), 7.0, false)
				return
			}
			msgLine := strings.TrimSpace(strings.Split(strings.Trim(reply, "`\"' "), "\n")[0])
			if msgLine != "" {
				_ = setClipboardText(msgLine)
				say("happy", "Copied: "+msgLine, 10.0, false)
			} else {
				say("angry", "Empty commit message returned.", 5.0, false)
			}
		}()
	}

	runVetAsync := func(rawArg string) {
		trimmed := strings.TrimSpace(rawArg)
		autoFix := false
		targetSpec := trimmed
		if strings.EqualFold(trimmed, "fix") {
			autoFix = true
			targetSpec = ""
		} else if strings.HasPrefix(strings.ToLower(trimmed), "fix ") {
			autoFix = true
			targetSpec = strings.TrimSpace(trimmed[4:])
		}

		baseDir := resolveActiveRepoDir()
		stateMu.Lock()
		if checkingVet {
			stateMu.Unlock()
			say("neutral", "Vet check already running.", 3.5, false)
			return
		}
		checkingVet = true
		stateMu.Unlock()

		say("surprised", "Running go vet & build check...", 15.0, false)
		go func() {
			ok, summary, fullDiag := runVetDiagnostics(targetSpec, baseDir)
			stateMu.Lock()
			checkingVet = false
			stateMu.Unlock()
			if ok {
				setLastVetDiag("")
				say("happy", summary, 6.5, false)
				return
			}
			setLastVetDiag(fullDiag)
			trigExpr, trigSpeak, _ := applyTriggerEvent(summary, "angry", false)
			say(trigExpr, summary, 10.0, trigSpeak)
			if autoFix && fullDiag != "" {
				_ = askLLM("Give the root cause and concise fix for this Go vet/build diagnostic:\n"+fullDiag, getSystemVitals(), 180)
			}
		}()
	}

	pollGitAsync := func(manual bool, summarizeDiff bool) {
		repoDir := resolveActiveRepoDir()
		stateMu.Lock()
		if checkingGit {
			stateMu.Unlock()
			if manual && summarizeDiff {
				say("neutral", "Git check already in progress.", 3.5, false)
			}
			return
		}
		checkingGit = true
		stateMu.Unlock()

		if manual && summarizeDiff {
			say("surprised", "Reading git diff...", 10.0, false)
		}

		go func() {
			branch, dirtyCnt, files, diffStr, err := inspectGitRepo(repoDir)
			nextBadge := ""
			if err == nil {
				if dirtyCnt > 0 {
					nextBadge = fmt.Sprintf("GIT %s*%d", branch, dirtyCnt)
				} else {
					nextBadge = "GIT " + branch
				}
			}

			stateMu.Lock()
			checkingGit = false
			gitBadge = nextBadge
			stateMu.Unlock()

			if summarizeDiff {
				if err != nil {
					say("angry", err.Error(), 6.0, false)
					return
				}
				if dirtyCnt == 0 {
					say("happy", fmt.Sprintf("Git [%s]: working tree clean.", branch), 6.0, false)
					return
				}
				if strings.TrimSpace(diffStr) == "" {
					say("neutral", fmt.Sprintf("Git [%s]: %d untracked/dirty item(s), no diff text.", branch, dirtyCnt), 6.5, false)
					return
				}
				prompt := fmt.Sprintf("Summarize these uncommitted git changes on branch '%s' in 2 concise sentences:\n\n%s", branch, diffStr)
				if !askLLM(prompt, getSystemVitals(), 160) {
					say("neutral", fmt.Sprintf("Git [%s]*%d — LLM busy.", branch, dirtyCnt), 5.0, false)
				}
				return
			}

			if manual {
				if err != nil {
					say("angry", err.Error(), 6.0, false)
					return
				}
				if dirtyCnt == 0 {
					say("happy", fmt.Sprintf("Git [%s]: clean", branch), 6.5, false)
					return
				}
				fList := strings.Join(files, ", ")
				if dirtyCnt > len(files) {
					fList += fmt.Sprintf(" (+%d)", dirtyCnt-len(files))
				}
				msg := fmt.Sprintf("Git [%s]*%d: %s", branch, dirtyCnt, fList)
				if len(msg) > 130 {
					msg = msg[:130]
				}
				say("surprised", msg, 8.0, false)
			}
		}()
	}

	pollWeatherAsync := func(locOverride string, manual bool) {
		cfgMu.Lock()
		loc := cfg.WeatherLoc
		cfgMu.Unlock()
		if strings.TrimSpace(locOverride) != "" {
			loc = strings.TrimSpace(locOverride)
		}
		if loc == "" && !manual {
			return
		}
		stateMu.Lock()
		if checkingWeather {
			stateMu.Unlock()
			return
		}
		checkingWeather = true
		stateMu.Unlock()

		if manual {
			say("surprised", "Checking weather...", 12.0, false)
		}
		go func(targetLoc string) {
			rep, err := fetchWeatherWttr(targetLoc)
			stateMu.Lock()
			checkingWeather = false
			if err == nil {
				weatherBadge = rep.Badge
			}
			stateMu.Unlock()

			if err != nil {
				if manual {
					say("angry", fmt.Sprintf("Weather error: %v", err), 6.0, false)
				}
				return
			}
			if manual {
				trigExpr, trigSpeak, _ := applyTriggerEvent(rep.Summary, rep.Expr, false)
				say(trigExpr, rep.Summary, 10.0, trigSpeak)
			}
		}(loc)
	}

	pollMeshAsync := func(manual bool) {
		stateMu.Lock()
		if checkingMesh {
			stateMu.Unlock()
			return
		}
		checkingMesh = true
		stateMu.Unlock()

		go func() {
			alertMsg, statusMsg, changed, err := meshMon.Poll()
			stateMu.Lock()
			checkingMesh = false
			stateMu.Unlock()

			if changed && alertMsg != "" {
				trigExpr, trigSpeak, _ := applyTriggerEvent(alertMsg, "surprised", true)
				say(trigExpr, alertMsg, 11.0, trigSpeak)
			} else if manual {
				if err != nil {
					say("angry", statusMsg, 6.0, false)
				} else {
					say("happy", statusMsg, 7.5, false)
				}
			}
		}()
	}

	currentTheme := func() ThemeStyle {
		stateMu.Lock()
		tn := themeName
		nm := nightMode
		stateMu.Unlock()
		hr := time.Now().Hour()
		witching := nm && hr >= 0 && hr < 3
		return getThemeStyle(tn, witching)
	}

	snapScreenAsync := func(rawArg string) {
		trimmed := strings.TrimSpace(rawArg)
		fullScreen := false
		question := trimmed
		if strings.EqualFold(trimmed, "full") {
			fullScreen = true
			question = ""
		} else if strings.HasPrefix(strings.ToLower(trimmed), "full ") {
			fullScreen = true
			question = strings.TrimSpace(trimmed[5:])
		}

		stateMu.Lock()
		busy := capturingSnap || thinking || fetchingURL
		if !busy {
			capturingSnap = true
		}
		stateMu.Unlock()
		if busy {
			say("neutral", "Already capturing or thinking.", 3.5, false)
			return
		}

		if fullScreen {
			say("surprised", "Capturing full screen...", 12.0, false)
		} else {
			say("surprised", "Drag mouse to select screen region...", 20.0, false)
		}

		go func() {
			imgPath, err := captureScreenRegion(fullScreen)
			if err != nil {
				stateMu.Lock()
				capturingSnap = false
				stateMu.Unlock()
				say("angry", err.Error(), 6.0, false)
				return
			}

			ocrText := runOCRIfAvailable(imgPath)
			if ocrText != "" {
				stateMu.Lock()
				capturingSnap = false
				stateMu.Unlock()
				prompt := "Explain or diagnose this screen capture text concisely:\n" + ocrText
				if question != "" {
					prompt = fmt.Sprintf("Answer '%s' concisely from this screen capture text:\n%s", question, ocrText)
				}
				if !askLLM(prompt, getSystemVitals(), 170) {
					say("neutral", "Saved snap, LLM busy.", 4.5, false)
				}
				return
			}

			cfgMu.Lock()
			srvURL := cfg.LlamaServerURL
			mdl := cfg.LlamaModel
			sysPrompt := cfg.PersonaPrompt
			cfgMu.Unlock()

			stateMu.Lock()
			thinking = true
			expr = "surprised"
			bubbleText = "Analyzing capture..."
			bubbleUntil = time.Now().Add(35 * time.Second)
			stateMu.Unlock()

			vPrompt := "Explain or diagnose what is shown in this screen capture in 2 concise sentences."
			if question != "" {
				vPrompt = question
			}
			rExpr, reply, vErr := queryLlamaWithImage(srvURL, mdl, sysPrompt, vPrompt, imgPath, 170)
			stateMu.Lock()
			thinking = false
			capturingSnap = false
			stateMu.Unlock()
			if vErr != nil {
				say("angry", fmt.Sprintf("Snap saved (%s), %v", filepath.Base(imgPath), vErr), 8.5, false)
				return
			}
			say(rExpr, reply, 11.0, true)
		}()
	}

	readURLAsync := func(rawArg string) {
		parts := strings.SplitN(strings.TrimSpace(rawArg), " ", 2)
		targetURL := strings.TrimSpace(parts[0])
		question := ""
		if len(parts) > 1 {
			question = strings.TrimSpace(parts[1])
		}
		if targetURL == "" {
			say("neutral", "Usage: /read https://example.com [question]", 5.5, false)
			return
		}
		stateMu.Lock()
		busy := fetchingURL || thinking
		if !busy {
			fetchingURL = true
		}
		stateMu.Unlock()
		if busy {
			say("neutral", "Already reading or thinking.", 3.5, false)
			return
		}
		shortU := targetURL
		if len(shortU) > 42 {
			shortU = shortU[:42]
		}
		say("surprised", "Fetching "+shortU+"...", 25.0, false)
		go func() {
			title, bodyText, err := fetchURLReadable(targetURL)
			stateMu.Lock()
			fetchingURL = false
			stateMu.Unlock()
			if err != nil {
				say("angry", fmt.Sprintf("URL fetch failed: %v", err), 7.5, true)
				return
			}
			if bodyText == "" {
				say("angry", "No readable text found at "+title, 6.0, false)
				return
			}
			prompt := fmt.Sprintf("Summarize this webpage ('%s', %s) in 2 concise sentences:\n\n%s", title, targetURL, bodyText)
			if question != "" {
				prompt = fmt.Sprintf("Answer '%s' concisely from this webpage ('%s', %s):\n\n%s", question, title, targetURL, bodyText)
			}
			if !askLLM(prompt, getSystemVitals(), 160) {
				say("neutral", "Fetched "+title+", LLM busy.", 5.5, false)
			}
		}()
	}

	patchFileAsync := func(rawArg string) {
		parts := strings.SplitN(strings.TrimSpace(rawArg), " ", 2)
		if len(parts) < 2 || strings.TrimSpace(parts[0]) == "" {
			say("neutral", "Usage: /patch <file> <instruction>", 5.5, false)
			return
		}
		absPath := filepath.Clean(parts[0])
		if !filepath.IsAbs(absPath) {
			if wd, err := os.Getwd(); err == nil {
				absPath = filepath.Join(wd, absPath)
			}
		}
		rawBytes, err := os.ReadFile(absPath)
		if err != nil {
			say("angry", fmt.Sprintf("Read error: %v", err), 5.5, false)
			return
		}
		orig := string(rawBytes)
		if len(orig) > 12000 {
			say("angry", "File too large (>12KB) for /patch.", 5.5, false)
			return
		}
		stateMu.Lock()
		if thinking {
			stateMu.Unlock()
			say("neutral", "Already thinking on something.", 3.5, false)
			return
		}
		thinking = true
		stateMu.Unlock()

		cfgMu.Lock()
		srvURL := cfg.LlamaServerURL
		mdl := cfg.LlamaModel
		cfgMu.Unlock()

		say("surprised", "Patching "+filepath.Base(absPath)+"...", 35.0, false)
		inst := strings.TrimSpace(parts[1])
		go func() {
			prompt := fmt.Sprintf("Apply this edit to %s: %s\nReturn ONLY the complete updated file content with no markdown fences.\n\n%s", filepath.Base(absPath), inst, orig)
			_, reply, err := queryLlama(srvURL, mdl, buildMessages(prompt, getSystemVitals()), 1600)
			stateMu.Lock()
			thinking = false
			stateMu.Unlock()
			if err != nil {
				say("angry", fmt.Sprintf("Patch failed: %v", err), 7.0, false)
				return
			}
			clean := strings.TrimSpace(reply)
			clean = regexp.MustCompile("(?m)^```[a-zA-Z0-9_-]*\\s*$").ReplaceAllString(clean, "")
			clean = regexp.MustCompile("(?m)^```\\s*$").ReplaceAllString(clean, "")
			clean = strings.TrimSpace(clean)
			if len(clean) < maxInt(10, len(orig)/4) {
				say("angry", "Patch output too short; left file untouched.", 6.5, false)
				return
			}
			_ = os.WriteFile(absPath+".bak", rawBytes, 0o600)
			if !strings.HasSuffix(clean, "\n") {
				clean += "\n"
			}
			if err := os.WriteFile(absPath, []byte(clean), 0o644); err != nil {
				say("angry", fmt.Sprintf("Write failed: %v", err), 6.5, false)
				return
			}
			say("happy", "Patched "+filepath.Base(absPath)+" (.bak saved).", 8.0, true)
		}()
	}

	pollServersAsync := func(manual bool) {
		cfgMu.Lock()
		targets := append([]ServerTarget(nil), cfg.WatchedServers...)
		cfgMu.Unlock()
		if len(targets) == 0 {
			if manual {
				say("neutral", "No servers watched. Use /servers add host:port [label]", 6.0, false)
			}
			return
		}
		stateMu.Lock()
		if checkingServers {
			stateMu.Unlock()
			return
		}
		checkingServers = true
		stateMu.Unlock()
		if manual {
			say("surprised", fmt.Sprintf("Probing %d server(s)...", len(targets)), 12.0, false)
		}
		go func() {
			var transitions []string
			var summary []string
			for _, t := range targets {
				h, p, ok := parseHostPort(t.Target, 22)
				if !ok {
					continue
				}
				key := fmt.Sprintf("%s:%d", h, p)
				lbl := t.Label
				if lbl == "" {
					lbl = key
				}
				up, ms := probeTCP(h, p, 2500*time.Millisecond)
				stateMu.Lock()
				prev, existed := serverStates[key]
				serverStates[key] = ServerStatus{Up: up, Ms: ms}
				stateMu.Unlock()
				if existed && prev.Up != up {
					if up {
						transitions = append(transitions, fmt.Sprintf("SERVER UP: %s (%dms)", lbl, ms))
					} else {
						transitions = append(transitions, fmt.Sprintf("SERVER DOWN: %s!", lbl))
					}
				}
				if up {
					summary = append(summary, fmt.Sprintf("%s: UP %dms", lbl, ms))
				} else {
					summary = append(summary, fmt.Sprintf("%s: DOWN", lbl))
				}
			}
			stateMu.Lock()
			checkingServers = false
			stateMu.Unlock()

			if len(transitions) > 0 {
				exp := "happy"
				if strings.Contains(transitions[0], "DOWN") {
					exp = "angry"
				}
				trigExpr, trigSpeak, _ := applyTriggerEvent(transitions[0], exp, true)
				say(trigExpr, transitions[0], 14.0, trigSpeak)
			} else if manual && len(summary) > 0 {
				line := strings.Join(summary, " | ")
				if len(line) > 120 {
					line = line[:120]
				}
				exp := "happy"
				if strings.Contains(line, "DOWN") {
					exp = "angry"
				}
				say(exp, line, 9.0, false)
			}
		}()
	}

	applyWindowGeometry := func(wantDock bool, nx, ny float32) {
		var nw, nh int32 = winW, winH
		if wantDock {
			nw, nh = dockSize, dockSize
		}
		rl.SetWindowSize(int(nw), int(nh))
		cx, cy := clampPos(nx, ny, nw, nh)
		winX, winY = cx, cy
		rl.SetWindowPosition(int(winX), int(winY))

		cfgMu.Lock()
		cfg.DockMode = wantDock
		ix, iy := int(winX), int(winY)
		cfg.WinX = &ix
		cfg.WinY = &iy
		cfgMu.Unlock()
		saveConfig(&cfgMu, &cfg)
	}

	setDockMode := func(wantDock bool) {
		stateMu.Lock()
		prevDock := dockMode
		dockMode = wantDock
		unreadDockAlert = false
		if dockMode {
			inputActive = false
			paletteOpen = false
			menuOpen = false
		}
		stateMu.Unlock()

		if prevDock == wantDock {
			return
		}
		applyWindowGeometry(wantDock, winX, winY)
	}

	snapCorner := func(corner int) {
		wantDock := corner == 1 || corner == 4
		stateMu.Lock()
		dockMode = wantDock
		unreadDockAlert = false
		inputActive = false
		paletteOpen = false
		menuOpen = false
		lastActivity = time.Now()
		sleeping = false
		stateMu.Unlock()

		var nw, nh int32 = winW, winH
		if wantDock {
			nw, nh = dockSize, dockSize
		}

		var tx, ty float32
		switch corner {
		case 1:
			tx = float32(screenW-nw) - 12
			ty = 32
		case 2:
			tx = float32(screenW-nw) - 12
			ty = float32(screenH-nh) - 48
		case 3:
			tx = 12
			ty = float32(screenH-nh) - 48
		case 4:
			tx = 12
			ty = 32
		}

		applyWindowGeometry(wantDock, tx, ty)

		modeLbl := "view"
		if wantDock {
			modeLbl = "dock"
		}
		say("neutral", fmt.Sprintf("Snapped #%d (%s).", corner, modeLbl), 3.5, false)
	}

	startPomo := func(workM, breakM float64, phase string, cycle int) {
		mins := workM
		if phase == "break" {
			mins = breakM
		}
		stateMu.Lock()
		pomo = &PomoState{WorkMin: workM, BreakMin: breakM, Phase: phase, Cycle: cycle}
		activeTimerLabel = fmt.Sprintf("POMO#%d %s", cycle, strings.ToUpper(phase))
		activeTimerEnd = time.Now().Add(time.Duration(mins * float64(time.Minute)))
		if phase == "break" {
			sitting = false
			wandering = true
		}
		stateMu.Unlock()
		if phase == "break" {
			say("happy", fmt.Sprintf("Break time (%.0fm)! Stretch or grab water.", mins), 12.0, true)
		} else {
			say("neutral", fmt.Sprintf("Focus block #%d (%.0fm) started.", cycle, mins), 8.0, false)
		}
	}

	var handleCommand func(raw string, depth int)
	handleCommand = func(raw string, depth int) {
		if depth > 4 {
			say("angry", "Macro recursion limit reached.", 4.0, false)
			return
		}
		line := strings.TrimSpace(raw)
		if line == "" {
			return
		}
		if !strings.HasPrefix(line, "/") {
			if regexp.MustCompile(`(?i)^https?://\S+`).MatchString(line) {
				readURLAsync(line)
			} else {
				_ = askLLM(line, getSystemVitals(), 140)
			}
			return
		}

		parts := strings.SplitN(line, " ", 2)
		cmd := strings.ToLower(parts[0])
		arg := ""
		if len(parts) > 1 {
			arg = strings.TrimSpace(parts[1])
		}

		switch cmd {
		case "/help":
			say("neutral", "[1-4] snap | [Ctrl+P] palette | /pack /relay /proj /cp /vet", 11.0, false)
		case "/pack", "/bundle":
			cfgMu.Lock()
			actP := cfg.ActiveProject
			cfgMu.Unlock()
			pCtx := getProjCtx()
			vetErr := getLastVetDiag()
			crumbs, _, _ := readRecentCrumbs(5)

			var pkg strings.Builder
			pkg.WriteString("### Sidecar7 Context Bundle\n")
			if actP != "" {
				fmt.Fprintf(&pkg, "Active Project: %s (%s)\n", actP, resolveActiveRepoDir())
			} else {
				fmt.Fprintf(&pkg, "Working Dir: %s\n", resolveActiveRepoDir())
			}
			pkg.WriteString("Standing Constraints: Keep assets client-side, avoid protocol changes, prefer self-contained Go/Lua/Python binaries with minimal dependencies.\n")
			if pCtx != "" {
				pkg.WriteString("\n" + pCtx + "\n")
			}
			if crumbs != "" {
				fmt.Fprintf(&pkg, "\nRecent Breadcrumbs: %s\n", crumbs)
			}
			if vetErr != "" {
				fmt.Fprintf(&pkg, "\nLatest Vet/Build Diagnostic:\n%s\n", vetErr)
			}
			if arg != "" {
				fmt.Fprintf(&pkg, "\nTask Note: %s\n", arg)
			}
			if setClipboardText(pkg.String()) {
				say("happy", "Copied context bundle to clipboard.", 5.5, false)
			} else {
				say("angry", "Clipboard unavailable for /pack.", 5.0, false)
			}
		case "/relay", "/vektor":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "url", "set":
				if subArg == "" {
					cfgMu.Lock()
					ru := cfg.RelayURL
					cfgMu.Unlock()
					say("neutral", "Relay URL: "+ru, 5.5, false)
					return
				}
				cfgMu.Lock()
				cfg.RelayURL = subArg
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				lastRelayPoll = time.Now()
				pollRelayAsync(true)
			case "watch", "on":
				cfgMu.Lock()
				cfg.RelayWatch = true
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				lastRelayPoll = time.Now()
				say("happy", "Relay ticker watch ON.", 4.5, false)
				pollRelayAsync(true)
			case "off", "stop":
				cfgMu.Lock()
				cfg.RelayWatch = false
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				stateMu.Lock()
				relayTicker = ""
				stateMu.Unlock()
				say("neutral", "Relay ticker watch OFF.", 4.0, false)
			default:
				lastRelayPoll = time.Now()
				pollRelayAsync(true)
			}
		case "/crumb", "/crumbs":
			toks := strings.Fields(arg)
			if len(toks) == 0 {
				recent, total, err := readRecentCrumbs(3)
				if err != nil {
					say("angry", fmt.Sprintf("Error reading crumbs.log: %v", err), 5.0, false)
				} else if total == 0 {
					say("neutral", "No breadcrumbs yet. Use /crumb <note>", 5.0, false)
				} else {
					say("neutral", fmt.Sprintf("Crumbs (%d): %s", total, recent), 8.5, false)
				}
				return
			}
			if len(toks) == 1 && strings.EqualFold(toks[0], "clear") {
				if err := clearCrumbsFile(); err != nil {
					say("angry", fmt.Sprintf("Failed clearing crumbs.log: %v", err), 5.0, false)
				} else {
					say("happy", "Cleared crumbs.log.", 4.5, false)
				}
				return
			}
			if strings.EqualFold(toks[0], "list") || strings.EqualFold(toks[0], "ls") {
				limit := 3
				if len(toks) > 1 {
					if n, err := strconv.Atoi(toks[1]); err == nil && n > 0 {
						limit = clampInt(n, 1, 15)
					}
				}
				recent, total, err := readRecentCrumbs(limit)
				if err != nil {
					say("angry", fmt.Sprintf("Error reading crumbs.log: %v", err), 5.0, false)
				} else if total == 0 {
					say("neutral", "No breadcrumbs yet. Use /crumb <note>", 5.0, false)
				} else {
					say("neutral", fmt.Sprintf("Crumbs (%d): %s", total, recent), 8.5, false)
				}
				return
			}
			noteText := arg
			if strings.EqualFold(toks[0], "add") && len(toks) > 1 {
				noteText = strings.TrimSpace(strings.TrimPrefix(arg, toks[0]))
			}
			cfgMu.Lock()
			act := cfg.ActiveProject
			cfgMu.Unlock()
			if err := appendCrumb(noteText, act); err != nil {
				say("angry", fmt.Sprintf("Crumb error: %v", err), 5.0, false)
			} else {
				say("happy", "Dropped crumb.", 4.0, false)
			}
		case "/cp", "/checkpoint":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "list", "ls":
				cps, err := listCheckpoints()
				if err != nil {
					say("angry", fmt.Sprintf("Checkpoint list error: %v", err), 5.5, false)
					return
				}
				if len(cps) == 0 {
					say("neutral", "No checkpoints yet. Run /cp [file|dir]", 5.5, false)
					return
				}
				startIdx := maxInt(0, len(cps)-4)
				var items []string
				for i := startIdx; i < len(cps); i++ {
					items = append(items, fmt.Sprintf("#%d:%s", i+1, cps[i].ID))
				}
				say("neutral", fmt.Sprintf("Checkpoints (%d): %s", len(cps), strings.Join(items, " | ")), 8.5, false)
			case "restore", "undo", "rollback":
				cpID, dstPath, err := restoreCheckpoint(subArg)
				if err != nil {
					say("angry", err.Error(), 6.0, false)
					return
				}
				cfgMu.Lock()
				actProj := cfg.ActiveProject
				pdir, hasProj := cfg.Projects[actProj]
				cfgMu.Unlock()
				if hasProj && filepath.Clean(pdir) == filepath.Clean(dstPath) {
					setProjCtx(buildProjectContext(pdir))
				}
				lastGitPoll = time.Time{}
				say("happy", fmt.Sprintf("Restored %s -> %s", cpID, filepath.Base(dstPath)), 7.0, false)
			case "save":
				cpID, err := createCheckpoint(subArg, resolveActiveRepoDir())
				if err != nil {
					say("angry", err.Error(), 6.0, false)
					return
				}
				say("happy", "Saved checkpoint: "+cpID, 6.5, false)
			default:
				cpID, err := createCheckpoint(arg, resolveActiveRepoDir())
				if err != nil {
					say("angry", err.Error(), 6.0, false)
					return
				}
				say("happy", "Saved checkpoint: "+cpID, 6.5, false)
			}
		case "/vet", "/lint":
			runVetAsync(arg)
		case "/git":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			lastGitPoll = time.Now()
			switch sub {
			case "msg", "commitmsg", "message":
				draftCommitMsgAsync()
			case "diff", "sum", "summary", "explain":
				pollGitAsync(true, true)
			default:
				pollGitAsync(true, false)
			}
		case "/llm", "/model":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "model", "use", "set":
				if subArg == "" {
					cfgMu.Lock()
					curM := cfg.LlamaModel
					cfgMu.Unlock()
					say("neutral", "Model: "+curM+". Usage: /llm model <name>", 5.5, false)
					return
				}
				cfgMu.Lock()
				cfg.LlamaModel = subArg
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				say("happy", "Switched LLM model to "+subArg+".", 5.0, false)
			case "url", "endpoint", "host":
				if subArg == "" {
					cfgMu.Lock()
					curU := cfg.LlamaServerURL
					cfgMu.Unlock()
					say("neutral", "Endpoint: "+curU, 6.0, false)
					return
				}
				normURL, err := normalizeLLMCompletionsURL(subArg)
				if err != nil {
					say("angry", err.Error(), 5.5, false)
					return
				}
				cfgMu.Lock()
				cfg.LlamaServerURL = normURL
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				stateMu.Lock()
				busySlots = 0
				totalSlots = 0
				stateMu.Unlock()
				lastSlotPoll = time.Time{}
				say("happy", "LLM URL -> "+llamaBaseURL(normURL), 5.5, false)
			case "models", "list":
				cfgMu.Lock()
				srvURL := cfg.LlamaServerURL
				curM := cfg.LlamaModel
				cfgMu.Unlock()
				go func() {
					models, err := fetchLlamaModels(srvURL)
					if err != nil {
						say("angry", fmt.Sprintf("Models query failed: %v", err), 6.0, false)
						return
					}
					if len(models) == 0 {
						say("neutral", "Server reported 0 models (active: "+curM+").", 6.0, false)
						return
					}
					if len(models) > 5 {
						models = models[:5]
					}
					say("happy", "Models: "+strings.Join(models, ", "), 8.5, false)
				}()
			case "ping", "health":
				cfgMu.Lock()
				srvURL := cfg.LlamaServerURL
				curM := cfg.LlamaModel
				cfgMu.Unlock()
				go func() {
					t0 := time.Now()
					busy, tot, err := fetchLlamaSlots(srvURL)
					ms := int(time.Since(t0).Milliseconds())
					if ms < 1 {
						ms = 1
					}
					if err != nil {
						say("angry", fmt.Sprintf("LLM offline (%s): %v", llamaBaseURL(srvURL), err), 7.0, false)
						return
					}
					stateMu.Lock()
					busySlots = busy
					totalSlots = tot
					stateMu.Unlock()
					say("happy", fmt.Sprintf("LLM ONLINE (%dms) | %s | Slots %d/%d", ms, curM, busy, tot), 7.0, false)
				}()
			default:
				cfgMu.Lock()
				srvURL := cfg.LlamaServerURL
				curM := cfg.LlamaModel
				cfgMu.Unlock()
				stateMu.Lock()
				b, t := busySlots, totalSlots
				stateMu.Unlock()
				say("neutral", fmt.Sprintf("%s @ %s (slots %d/%d)", curM, llamaBaseURL(srvURL), b, t), 7.5, false)
			}
		case "/snap", "/screenshot":
			snapScreenAsync(arg)
		case "/weather", "/wx":
			lowArg := strings.ToLower(arg)
			switch lowArg {
			case "", "check", "now":
				lastWeatherPoll = time.Now()
				pollWeatherAsync("", true)
			case "off", "stop":
				cfgMu.Lock()
				cfg.WeatherLoc = ""
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				stateMu.Lock()
				weatherBadge = ""
				stateMu.Unlock()
				say("neutral", "Disabled background weather polling.", 4.5, false)
			default:
				cfgMu.Lock()
				cfg.WeatherLoc = arg
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				lastWeatherPoll = time.Now()
				pollWeatherAsync(arg, true)
			}
		case "/mesh", "/reticulum", "/meshtastic":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "check", "poll", "now":
				pollMeshAsync(true)
			case "watch", "on":
				meshMon.SetEnabled(true)
				lastMeshPoll = time.Time{}
				say("happy", "Mesh telemetry watch ON.", 4.5, false)
				pollMeshAsync(true)
			case "off", "stop":
				meshMon.SetEnabled(false)
				say("neutral", "Mesh telemetry watch OFF.", 4.0, false)
			case "mode":
				if applied, ok := meshMon.SetMode(subArg); ok {
					lastMeshPoll = time.Time{}
					say("happy", "Mesh mode set to "+applied+".", 5.0, false)
					pollMeshAsync(true)
				} else {
					say("neutral", "Usage: /mesh mode auto | rnstatus | meshtastic", 5.5, false)
				}
			case "cmd":
				if subArg == "" {
					say("neutral", "Usage: /mesh cmd <command>", 4.5, false)
					return
				}
				meshMon.SetCustomCmd(subArg)
				lastMeshPoll = time.Time{}
				say("happy", "Custom mesh cmd set: "+subArg, 5.0, false)
				pollMeshAsync(true)
			default:
				say("neutral", meshMon.LastSummary(), 8.0, false)
			}
		case "/door", "/doors", "/bbs":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "buckshot", "buck", "shells":
				dExpr, dMsg := doors.HandleBuckshot(subArg)
				say(dExpr, dMsg, 10.0, false)
			case "hack", "crack", "deck", "ice":
				dExpr, dMsg := doors.HandleHack(subArg)
				say(dExpr, dMsg, 10.0, false)
			default:
				say("neutral", "BBS Doors: /door buckshot <live> <blank> | /door hack [4hex]", 8.0, false)
			}
		case "/radio":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "add":
				toks := splitShellArgs(subArg)
				if len(toks) < 2 {
					say("neutral", "Usage: /radio add <name> <stream_url>", 5.5, false)
					return
				}
				name := strings.TrimSpace(toks[0])
				streamURL := strings.TrimSpace(toks[1])
				cfgMu.Lock()
				cfg.RadioStations = append(cfg.RadioStations, RadioStation{Name: name, URL: streamURL})
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				say("happy", "Added station '"+name+"'.", 5.0, false)
			case "del", "rm":
				target := strings.ToLower(subArg)
				cfgMu.Lock()
				var kept []RadioStation
				for i, st := range cfg.RadioStations {
					if strings.ToLower(st.Name) != target && strconv.Itoa(i+1) != target {
						kept = append(kept, st)
					}
				}
				cfg.RadioStations = kept
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				say("neutral", "Updated radio stations.", 4.5, false)
			case "play", "on", "start":
				cfgMu.Lock()
				stations := append([]RadioStation(nil), cfg.RadioStations...)
				cfgMu.Unlock()
				idx := 0
				if subArg != "" {
					if n, err := strconv.Atoi(subArg); err == nil && n > 0 {
						idx = n - 1
					} else {
						q := strings.ToLower(subArg)
						for i, st := range stations {
							if strings.Contains(strings.ToLower(st.Name), q) {
								idx = i
								break
							}
						}
					}
				}
				ok, msg := deck.PlayRadio(stations, idx)
				if ok {
					stateMu.Lock()
					nowPlayingTicker = msg
					stateMu.Unlock()
					say("happy", msg, 6.0, false)
				} else {
					say("angry", msg, 6.0, false)
				}
			case "next":
				cfgMu.Lock()
				stations := append([]RadioStation(nil), cfg.RadioStations...)
				cfgMu.Unlock()
				ok, msg := deck.StepRadio(stations, 1)
				if ok {
					stateMu.Lock()
					nowPlayingTicker = msg
					stateMu.Unlock()
					say("happy", msg, 5.5, false)
				} else {
					say("angry", msg, 5.0, false)
				}
			case "prev":
				cfgMu.Lock()
				stations := append([]RadioStation(nil), cfg.RadioStations...)
				cfgMu.Unlock()
				ok, msg := deck.StepRadio(stations, -1)
				if ok {
					stateMu.Lock()
					nowPlayingTicker = msg
					stateMu.Unlock()
					say("happy", msg, 5.5, false)
				} else {
					say("angry", msg, 5.0, false)
				}
			case "pause":
				ok, msg := deck.TogglePause()
				if ok {
					say("neutral", msg, 4.0, false)
				} else {
					say("angry", msg, 4.5, false)
				}
			case "stop", "off":
				msg := deck.Stop()
				stateMu.Lock()
				nowPlayingTicker = ""
				stateMu.Unlock()
				say("neutral", msg, 4.0, false)
			default:
				cfgMu.Lock()
				stations := append([]RadioStation(nil), cfg.RadioStations...)
				cfgMu.Unlock()
				if len(stations) == 0 {
					say("neutral", "No stations. Use /radio add <name> <url>", 5.5, false)
					return
				}
				var items []string
				for i, st := range stations {
					if i >= 4 {
						break
					}
					items = append(items, fmt.Sprintf("#%d %s", i+1, st.Name))
				}
				say("neutral", "Stations: "+strings.Join(items, " | "), 7.5, false)
			}
		case "/mod", "/chip":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			cfgMu.Lock()
			modDir := cfg.ModDir
			cfgMu.Unlock()

			switch sub {
			case "dir":
				if subArg == "" {
					if modDir == "" {
						modDir = "~/mods or ~/Music"
					}
					say("neutral", "Mod dir: "+modDir, 5.5, false)
					return
				}
				clean := filepath.Clean(subArg)
				if fi, err := os.Stat(clean); err != nil || !fi.IsDir() {
					say("angry", "Directory not found: "+clean, 5.0, false)
					return
				}
				cfgMu.Lock()
				cfg.ModDir = clean
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				files := scanModuleFiles(clean)
				say("happy", fmt.Sprintf("Set mod dir (%d modules found).", len(files)), 5.5, false)
			case "play", "start":
				ok, msg := deck.PlayModule(modDir, subArg, false)
				if ok {
					stateMu.Lock()
					nowPlayingTicker = msg
					stateMu.Unlock()
					say("happy", msg, 6.0, false)
				} else {
					say("angry", msg, 6.0, false)
				}
			case "random", "rand", "shuffle":
				ok, msg := deck.PlayModule(modDir, "", true)
				if ok {
					stateMu.Lock()
					nowPlayingTicker = msg
					stateMu.Unlock()
					say("happy", msg, 6.0, false)
				} else {
					say("angry", msg, 6.0, false)
				}
			case "next":
				ok, msg := deck.StepModule(modDir, 1)
				if ok {
					stateMu.Lock()
					nowPlayingTicker = msg
					stateMu.Unlock()
					say("happy", msg, 5.5, false)
				} else {
					say("angry", msg, 5.0, false)
				}
			case "prev":
				ok, msg := deck.StepModule(modDir, -1)
				if ok {
					stateMu.Lock()
					nowPlayingTicker = msg
					stateMu.Unlock()
					say("happy", msg, 5.5, false)
				} else {
					say("angry", msg, 5.0, false)
				}
			case "pause":
				ok, msg := deck.TogglePause()
				if ok {
					say("neutral", msg, 4.0, false)
				} else {
					say("angry", msg, 4.5, false)
				}
			case "stop", "off":
				msg := deck.Stop()
				stateMu.Lock()
				nowPlayingTicker = ""
				stateMu.Unlock()
				say("neutral", msg, 4.0, false)
			default:
				files := scanModuleFiles(modDir)
				if len(files) == 0 {
					say("neutral", "No tracker modules found. Use /mod dir <path>", 5.5, false)
				} else {
					say("neutral", fmt.Sprintf("Modules: %d found (/mod play, /mod random, /mod next)", len(files)), 6.5, false)
				}
			}
		case "/triggers", "/trigger":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "reload":
				cnt, err := triggers.Load()
				if err != nil {
					say("angry", fmt.Sprintf("Triggers reload error: %v", err), 6.0, false)
				} else {
					say("happy", fmt.Sprintf("Reloaded %d trigger(s) from triggers.json.", cnt), 5.0, false)
				}
			case "add":
				toks := splitShellArgs(subArg)
				if len(toks) < 3 {
					say("neutral", "Usage: /triggers add <name> <regex> <expr> [anim]", 6.0, false)
					return
				}
				animName := ""
				if len(toks) > 3 {
					animName = toks[3]
				}
				if err := triggers.Add(toks[0], toks[1], toks[2], animName, false); err != nil {
					say("angry", fmt.Sprintf("Bad regex: %v", err), 5.5, false)
				} else {
					say("happy", fmt.Sprintf("Saved trigger '%s' -> %s.", toks[0], normalizeExpr(toks[2])), 5.5, false)
				}
			case "del", "rm", "remove":
				if subArg == "" {
					say("neutral", "Usage: /triggers del <name>", 4.5, false)
					return
				}
				if triggers.Remove(subArg) {
					say("neutral", "Removed trigger '"+subArg+"'.", 4.5, false)
				} else {
					say("angry", "Trigger not found: "+subArg, 4.5, false)
				}
			case "test":
				if subArg == "" {
					say("neutral", "Usage: /triggers test <sample text>", 4.5, false)
					return
				}
				if m, ok := triggers.Eval(subArg); ok {
					if m.Anim != "" {
						stateMu.Lock()
						_, _ = avatar.SetAnimByName(m.Anim)
						stateMu.Unlock()
					}
					say(m.Expr, fmt.Sprintf("Matched '%s' -> expr=%s anim=%s", m.RuleName, m.Expr, m.Anim), 7.0, m.Speak)
				} else {
					say("neutral", "No trigger matched sample text.", 4.5, false)
				}
			case "path":
				say("neutral", triggersFilePath(), 6.0, false)
			default:
				say("neutral", triggers.ListSummary(), 8.0, false)
			}
		case "/palette":
			stateMu.Lock()
			wasDocked := dockMode
			stateMu.Unlock()
			if wasDocked {
				setDockMode(false)
			}
			stateMu.Lock()
			paletteOpen = true
			inputActive = false
			menuOpen = false
			paletteIdx = 0
			stateMu.Unlock()
			paletteBuf = nil
		case "/stand", "/still", "/stay":
			stateMu.Lock()
			wandering = false
			sitting = false
			stateMu.Unlock()
			say("neutral", "Standing still.", 3.5, false)
		case "/sit":
			stateMu.Lock()
			sitting = !sitting
			if sitting {
				wandering = false
			}
			sVal := sitting
			stateMu.Unlock()
			if sVal {
				say("neutral", "Taking a seat.", 3.5, false)
			} else {
				say("neutral", "Standing by.", 3.5, false)
			}
		case "/wander":
			stateMu.Lock()
			wandering = !wandering
			if wandering {
				sitting = false
			}
			wVal := wandering
			stateMu.Unlock()
			if wVal {
				say("neutral", "Roaming desktop.", 3.5, false)
			} else {
				say("neutral", "Standing still.", 3.5, false)
			}
		case "/notes":
			lowArg := strings.ToLower(arg)
			switch {
			case lowArg == "clear" || lowArg == "wipe" || lowArg == "reset":
				if err := clearNotesFile(); err != nil {
					say("angry", fmt.Sprintf("Failed clearing notes.md: %v", err), 5.0, false)
				} else {
					say("happy", "Cleared notes.md.", 4.5, false)
				}
			case lowArg == "path":
				say("neutral", filepath.Join(dataDir(), "notes.md"), 6.0, false)
			default:
				limit := 3
				if n, err := strconv.Atoi(lowArg); err == nil && n > 0 {
					limit = clampInt(n, 1, 20)
				}
				recent, total, err := readRecentNotes(limit)
				if err != nil {
					say("angry", fmt.Sprintf("Error reading notes.md: %v", err), 5.0, false)
				} else if total == 0 {
					say("neutral", "notes.md is empty. Use /note, /link, or /todo.", 5.0, false)
				} else {
					say("happy", fmt.Sprintf("Notes (%d): %s", total, recent), 9.0, false)
				}
			}
		case "/recall":
			if arg == "" {
				say("neutral", "Usage: /recall <keyword> [optional question]", 5.5, false)
				return
			}
			rParts := strings.SplitN(arg, " ", 2)
			kw := strings.TrimSpace(rParts[0])
			question := ""
			if len(rParts) > 1 {
				question = strings.TrimSpace(rParts[1])
			}

			memMu.Lock()
			factsSnap := append([]string(nil), mem.Facts...)
			memMu.Unlock()

			cfgMu.Lock()
			projDir := ""
			if cfg.ActiveProject != "" {
				projDir = cfg.Projects[cfg.ActiveProject]
			}
			cfgMu.Unlock()

			hits := searchLocalKnowledge(kw, factsSnap, projDir)
			if len(hits) == 0 {
				say("neutral", fmt.Sprintf("No local notes/facts matching '%s'.", kw), 5.0, false)
				return
			}
			if question == "" {
				preview := strings.Join(hits[maxInt(0, len(hits)-2):], " | ")
				if len(preview) > 150 {
					preview = preview[:150]
				}
				say("happy", fmt.Sprintf("Recall (%d): %s", len(hits), preview), 9.5, false)
			} else {
				ctxBlock := strings.Join(hits, "\n")
				prompt := fmt.Sprintf("Answer '%s' concisely using these local notes/docs:\n%s", question, ctxBlock)
				_ = askLLM(prompt, getSystemVitals(), 160)
			}
		case "/widget", "/widgets":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "new", "create":
				dest, err := createSampleWidget(subArg)
				if err != nil {
					say("angry", fmt.Sprintf("Widget create failed: %v", err), 5.5, false)
				} else {
					say("happy", "Created "+filepath.Base(dest)+" in ~/.sidecar7/widgets/", 6.5, false)
				}
			case "watch":
				if strings.EqualFold(subArg, "off") || subArg == "" {
					stateMu.Lock()
					watchedWidget = ""
					watchedWidgetBadge = ""
					stateMu.Unlock()
					say("neutral", "Stopped widget polling.", 4.0, false)
					return
				}
				if _, ok := resolveWidgetPath(subArg); !ok {
					say("angry", "Widget not found: "+subArg, 4.5, false)
					return
				}
				stateMu.Lock()
				watchedWidget = subArg
				watchedWidgetBadge = subArg + ":..."
				stateMu.Unlock()
				lastWidgetPoll = time.Time{}
				say("happy", "Watching widget '"+subArg+"' (30s interval).", 5.0, false)
			case "run":
				if subArg == "" {
					say("neutral", "Usage: /widget run <name>", 4.5, false)
					return
				}
				go func(wName string) {
					wExpr, outTxt, err := runWidgetScript(wName)
					if err != nil {
						say("angry", outTxt, 7.0, false)
					} else {
						say(wExpr, outTxt, 8.5, false)
					}
				}(subArg)
			case "", "list":
				scripts := listWidgetScripts()
				if len(scripts) == 0 {
					say("neutral", "No widgets in ~/.sidecar7/widgets (try /widget new disk.sh)", 6.5, false)
				} else {
					say("neutral", "Widgets: "+strings.Join(scripts, ", "), 7.0, false)
				}
			default:
				go func(wName string) {
					wExpr, outTxt, err := runWidgetScript(wName)
					if err != nil {
						say("angry", outTxt, 7.0, false)
					} else {
						say(wExpr, outTxt, 8.5, false)
					}
				}(sub)
			}
		case "/anim":
			stateMu.Lock()
			opts := avatar.AnimOptions()
			curForced := avatar.ForcedAnim
			stateMu.Unlock()

			lowArg := strings.ToLower(arg)
			switch {
			case lowArg == "" || lowArg == "list":
				cur := curForced
				if cur == "" {
					cur = "auto"
				}
				say("neutral", fmt.Sprintf("Mode: %s. Anims: %s", cur, strings.Join(opts, ", ")), 7.0, false)
			case lowArg == "auto":
				stateMu.Lock()
				avatar.ForcedAnim = ""
				stateMu.Unlock()
				say("happy", "Animation set to auto.", 4.0, false)
			case lowArg == "next":
				if len(opts) == 0 {
					say("neutral", "No named animations on avatar.", 4.0, false)
					return
				}
				nextAnim := ""
				for i, o := range opts {
					if o == curForced {
						if i+1 < len(opts) {
							nextAnim = opts[i+1]
						}
						break
					}
				}
				if curForced == "" {
					nextAnim = opts[0]
				}
				stateMu.Lock()
				avatar.ForcedAnim = nextAnim
				stateMu.Unlock()
				if nextAnim == "" {
					say("happy", "Anim: auto", 3.5, false)
				} else {
					say("happy", "Anim: "+nextAnim, 3.5, false)
				}
			default:
				stateMu.Lock()
				matched, ok := avatar.SetAnimByName(arg)
				stateMu.Unlock()
				if ok {
					say("happy", "Playing animation: "+matched, 4.5, false)
				} else {
					say("angry", "Unknown anim '"+arg+"'.", 5.0, false)
				}
			}
		case "/avatars":
			avail := listAvailableAvatars()
			if len(avail) <= 1 {
				say("neutral", "Put images or .glb/.obj in "+avatarsDir(), 6.0, false)
				return
			}
			cfgMu.Lock()
			cur := cfg.Avatar
			cfgMu.Unlock()
			nxt := avail[0]
			for i, a := range avail {
				if a == cur {
					nxt = avail[(i+1)%len(avail)]
					break
				}
			}
			handleCommand("/avatar "+nxt, depth+1)
		case "/name":
			if arg == "" {
				cfgMu.Lock()
				bn := cfg.BuddyName
				cfgMu.Unlock()
				say("neutral", "Name: "+bn+". Usage: /name <new_name>", 5.0, false)
				return
			}
			cfgMu.Lock()
			cfg.BuddyName = arg
			cfgMu.Unlock()
			rl.SetWindowTitle(arg)
			saveConfig(&cfgMu, &cfg)
			say("happy", "Call me "+arg+" now.", 4.5, false)
		case "/about":
			upM := int(time.Since(startTime).Minutes())
			cfgMu.Lock()
			bn := cfg.BuddyName
			mdl := cfg.LlamaModel
			cfgMu.Unlock()
			stateMu.Lock()
			avLbl := avatar.Label
			avKind := strings.ToUpper(avatar.Kind)
			stateMu.Unlock()
			say("happy", fmt.Sprintf("%s | %s (%s) | %s | Up: %dm", bn, avLbl, avKind, mdl, upM), 8.0, false)
		case "/top":
			cfgMu.Lock()
			cfg.AlwaysOnTop = !cfg.AlwaysOnTop
			topVal := cfg.AlwaysOnTop
			cfgMu.Unlock()
			if topVal {
				rl.SetWindowState(rl.FlagWindowTopmost)
				say("neutral", "Always-on-top ON.", 3.5, false)
			} else {
				rl.ClearWindowState(rl.FlagWindowTopmost)
				say("neutral", "Always-on-top OFF.", 3.5, false)
			}
		case "/monitor":
			cnt := int32(rl.GetMonitorCount())
			if cnt > 1 {
				screenW = int32(rl.GetMonitorWidth(0))
				screenH = int32(rl.GetMonitorHeight(0))
				nx, ny := clampPos(winX+120, winY, winW, winH)
				winX, winY = nx, ny
				rl.SetWindowPosition(int(winX), int(winY))
				say("happy", "Shifted window across displays.", 4.0, false)
			} else {
				say("neutral", "Single monitor detected.", 4.0, false)
			}
		case "/clip":
			clip := getClipboardText()
			if clip == "" {
				say("angry", "Clipboard empty.", 4.5, false)
				return
			}
			if len(clip) > 1200 {
				clip = clip[:1200]
			}
			if arg != "" {
				_ = askLLM(arg+"\n\nClipboard:\n"+clip, getSystemVitals(), 140)
			} else {
				_ = askLLM("Summarize or react briefly to my clipboard:\n"+clip, getSystemVitals(), 140)
			}
		case "/roast":
			clip := getClipboardText()
			if clip == "" {
				say("angry", "Nothing in clipboard to roast.", 4.5, false)
				return
			}
			if len(clip) > 1200 {
				clip = clip[:1200]
			}
			_ = askLLM("Give a dry, witty 2-sentence roast of this clipboard snippet:\n"+clip, getSystemVitals(), 140)
		case "/calc":
			if arg == "" {
				say("neutral", "Usage: /calc (1024 * 32) / 8", 5.0, false)
				return
			}
			val, err := evalSafeMath(arg)
			if err != nil {
				say("angry", fmt.Sprintf("Math error: %v", err), 5.0, false)
			} else {
				say("happy", fmt.Sprintf("%s = %g", arg, val), 8.0, false)
			}
		case "/timer":
			if arg == "" {
				stateMu.Lock()
				tEnd := activeTimerEnd
				tLbl := activeTimerLabel
				stateMu.Unlock()
				if !tEnd.IsZero() && time.Now().Before(tEnd) {
					rem := int(time.Until(tEnd).Seconds())
					say("neutral", fmt.Sprintf("Timer '%s': %dm %ds left.", tLbl, rem/60, rem%60), 5.0, false)
				} else {
					say("neutral", "Usage: /timer 25 focus", 5.0, false)
				}
				return
			}
			tp := strings.SplitN(arg, " ", 2)
			mins, err := strconv.ParseFloat(tp[0], 64)
			if err != nil || mins <= 0 {
				say("angry", "Give minutes first, e.g. /timer 15 coffee", 5.0, false)
				return
			}
			lbl := "Timer"
			if len(tp) > 1 && strings.TrimSpace(tp[1]) != "" {
				lbl = strings.TrimSpace(tp[1])
			}
			stateMu.Lock()
			pomo = nil
			activeTimerLabel = lbl
			activeTimerEnd = time.Now().Add(time.Duration(mins * float64(time.Minute)))
			stateMu.Unlock()
			say("happy", fmt.Sprintf("Timer set: %gm (%s).", mins, lbl), 5.0, false)
		case "/watch":
			lowArg := strings.ToLower(arg)
			if lowArg == "" {
				stateMu.Lock()
				wp := watchedPort
				up := watchedPortUp
				stateMu.Unlock()
				if wp != nil {
					say("neutral", fmt.Sprintf("Watching 127.0.0.1:%d (up=%v)", *wp, up != nil && *up), 5.0, false)
				} else {
					say("neutral", "Usage: /watch 8080 (or /watch off)", 5.0, false)
				}
				return
			}
			if lowArg == "off" {
				stateMu.Lock()
				watchedPort = nil
				watchedPortUp = nil
				stateMu.Unlock()
				cfgMu.Lock()
				cfg.WatchedPort = nil
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				say("neutral", "Port watchdog stopped.", 4.0, false)
				return
			}
			p, err := strconv.Atoi(lowArg)
			if err != nil || p <= 0 || p > 65535 {
				say("angry", "Invalid port number.", 4.5, false)
				return
			}
			up, _ := probeTCP("127.0.0.1", p, 1500*time.Millisecond)
			stateMu.Lock()
			watchedPort = &p
			watchedPortUp = &up
			stateMu.Unlock()
			cfgMu.Lock()
			cfg.WatchedPort = &p
			cfgMu.Unlock()
			saveConfig(&cfgMu, &cfg)
			exp := "angry"
			st := "DOWN"
			if up {
				exp = "happy"
				st = "ONLINE"
			}
			say(exp, fmt.Sprintf("Watching port %d: %s.", p, st), 6.0, false)
		case "/run":
			if arg == "" {
				say("neutral", "Usage: /run <cmd>, then /run confirm", 5.0, false)
				return
			}
			if strings.EqualFold(arg, "confirm") {
				stateMu.Lock()
				toRun := pendingRunCmd
				pendingRunCmd = ""
				stateMu.Unlock()
				if toRun == "" {
					say("angry", "No queued command to confirm.", 4.0, false)
					return
				}
				toks := splitShellArgs(toRun)
				if len(toks) == 0 {
					say("angry", "Empty command cannot be executed.", 4.0, false)
					return
				}
				out, err := exec.Command(toks[0], toks[1:]...).CombinedOutput()
				if err != nil {
					say("angry", fmt.Sprintf("Command failed: %v", err), 6.0, false)
					return
				}
				first := strings.TrimSpace(strings.Split(string(out), "\n")[0])
				if first == "" {
					first = "Done (no output)."
				}
				if len(first) > 110 {
					first = first[:110]
				}
				say("happy", first, 8.0, false)
				return
			}
			stateMu.Lock()
			pendingRunCmd = arg
			stateMu.Unlock()
			say("surprised", "Queued '"+arg+"'. Type '/run confirm' to run.", 8.0, false)
		case "/note":
			if arg == "" {
				say("neutral", "Notes: "+filepath.Join(dataDir(), "notes.md"), 6.0, false)
				return
			}
			cfgMu.Lock()
			act := cfg.ActiveProject
			cfgMu.Unlock()
			appendNote(arg, act)
			say("happy", "Saved to notes.md.", 4.5, false)
		case "/remember":
			if arg == "" {
				memMu.Lock()
				fc := len(mem.Facts)
				memMu.Unlock()
				say("neutral", fmt.Sprintf("Stored facts: %d", fc), 4.5, false)
				return
			}
			memMu.Lock()
			mem.Facts = append(mem.Facts, arg)
			memMu.Unlock()
			saveMemory(&memMu, &mem)
			say("happy", "Locked into memory.json.", 4.5, false)
		case "/forget":
			memMu.Lock()
			mem.Facts = nil
			mem.Chats = nil
			memMu.Unlock()
			saveMemory(&memMu, &mem)
			say("neutral", "Wiped local memory.", 4.5, false)
		case "/mood":
			switch strings.ToLower(arg) {
			case "chill", "wired", "grumpy", "glitch":
				mVal := strings.ToLower(arg)
				stateMu.Lock()
				mood = mVal
				stateMu.Unlock()
				say("happy", "Mood switched to "+mVal+".", 4.0, false)
			default:
				stateMu.Lock()
				curM := mood
				stateMu.Unlock()
				say("neutral", "Mood: "+curM+" (chill, wired, grumpy, glitch)", 5.0, false)
			}
		case "/rps":
			ch := strings.ToLower(arg)
			if ch != "rock" && ch != "paper" && ch != "scissors" {
				say("neutral", "Usage: /rps rock | paper | scissors", 4.5, false)
				return
			}
			moves := []string{"rock", "paper", "scissors"}
			pick := moves[rand.Intn(len(moves))]
			if ch == pick {
				say("neutral", "I threw "+pick+". Tie.", 5.0, false)
			} else if (ch == "rock" && pick == "scissors") || (ch == "paper" && pick == "rock") || (ch == "scissors" && pick == "paper") {
				say("angry", "I threw "+pick+". You got lucky.", 5.0, false)
			} else {
				say("happy", "I threw "+pick+". Too easy.", 5.0, false)
			}
		case "/roll":
			sides := 20
			if v, err := strconv.Atoi(arg); err == nil && v >= 2 {
				sides = v
			}
			val := rand.Intn(sides) + 1
			exp := "neutral"
			if val == sides {
				exp = "happy"
			}
			say(exp, fmt.Sprintf("Rolled d%d: %d", sides, val), 5.0, false)
		case "/coin":
			side := "HEADS"
			if rand.Intn(2) == 1 {
				side = "TAILS"
			}
			say("neutral", "Coin flip: "+side, 4.5, false)
		case "/music":
			if ok, lbl := deck.IsPlaying(); ok || lbl != "" {
				say("happy", lbl, 6.5, false)
				return
			}
			trk, playing, _ := probeMediaActivity()
			if trk != "" {
				st := "Paused"
				exp := "neutral"
				if playing {
					st = "Playing"
					exp = "happy"
				}
				say(exp, fmt.Sprintf("%s: %s", st, trk), 7.0, false)
			} else {
				say("neutral", "Nothing playing (/radio play or /mod play).", 4.5, false)
			}
		case "/scan":
			target := arg
			if target == "" {
				target = "."
			}
			scanner := ""
			for _, b := range []string{"clamscan", "clamdscan"} {
				if p, err := exec.LookPath(b); err == nil {
					scanner = p
					break
				}
			}
			if scanner == "" {
				say("angry", "No clamscan/clamdscan found in PATH.", 6.0, false)
				return
			}
			say("surprised", "Scanning "+filepath.Base(target)+"...", 20.0, false)
			go func() {
				out, err := exec.Command(scanner, "-r", "--infected", target).CombinedOutput()
				if err != nil {
					say("angry", fmt.Sprintf("AV alert/note: %s", strings.TrimSpace(string(out))), 10.0, true)
				} else {
					say("happy", "Clean scan ("+filepath.Base(target)+"): 0 threats.", 7.0, false)
				}
			}()
		case "/tail":
			lowArg := strings.ToLower(arg)
			if lowArg == "" {
				stateMu.Lock()
				tp := tailPath
				stateMu.Unlock()
				if tp == "" {
					tp = "none"
				}
				say("neutral", "Tailing: "+tp+". Usage: /tail <logfile|off>", 6.0, false)
				return
			}
			if lowArg == "off" {
				stateMu.Lock()
				tailPath = ""
				tailOffset = 0
				stateMu.Unlock()
				say("neutral", "Stopped log tail.", 4.0, false)
				return
			}
			lp := filepath.Clean(arg)
			fi, err := os.Stat(lp)
			if err != nil || fi.IsDir() {
				say("angry", "Log file not found.", 4.5, false)
				return
			}
			stateMu.Lock()
			tailPath = lp
			tailOffset = fi.Size()
			stateMu.Unlock()
			say("happy", "Tailing "+filepath.Base(lp)+" for errors.", 5.0, false)
		case "/ctx":
			if arg == "" || strings.EqualFold(arg, "off") {
				setProjCtx("")
				say("neutral", "Cleared project context.", 4.0, false)
				return
			}
			ctx := buildProjectContext(arg)
			if ctx == "" {
				say("angry", "Directory not found.", 4.5, false)
				return
			}
			setProjCtx(ctx)
			say("happy", "Loaded context for "+filepath.Base(filepath.Clean(arg))+".", 5.0, false)
		case "/theme", "/skin":
			lowArg := strings.ToLower(arg)
			if lowArg == "list" {
				say("neutral", "Themes: cyber97, nextstep, amber, vfd", 6.0, false)
				return
			}
			nextTheme := ""
			if lowArg == "" || lowArg == "next" {
				stateMu.Lock()
				cur := themeName
				stateMu.Unlock()
				idx := 0
				for i, name := range themeOrder {
					if name == cur {
						idx = (i + 1) % len(themeOrder)
						break
					}
				}
				nextTheme = themeOrder[idx]
			} else {
				st := getThemeStyle(lowArg, false)
				nextTheme = st.Name
			}
			stateMu.Lock()
			themeName = nextTheme
			stateMu.Unlock()
			cfgMu.Lock()
			cfg.Theme = nextTheme
			cfgMu.Unlock()
			saveConfig(&cfgMu, &cfg)
			say("happy", "Theme: "+nextTheme, 4.5, false)
		case "/viz":
			stateMu.Lock()
			vizEnabled = !vizEnabled
			vVal := vizEnabled
			stateMu.Unlock()
			cfgMu.Lock()
			cfg.VizEnabled = vVal
			cfgMu.Unlock()
			saveConfig(&cfgMu, &cfg)
			st := "OFF"
			if vVal {
				st = "ON"
			}
			say("happy", "Audio visualizer: "+st, 4.0, false)
		case "/dock":
			switch strings.ToLower(arg) {
			case "on", "1", "true":
				setDockMode(true)
			case "off", "0", "false":
				setDockMode(false)
			default:
				stateMu.Lock()
				cur := dockMode
				stateMu.Unlock()
				setDockMode(!cur)
			}
		case "/read":
			readURLAsync(arg)
		case "/patch":
			patchFileAsync(arg)
		case "/clipwatch":
			stateMu.Lock()
			clipWatch = !clipWatch
			cwVal := clipWatch
			stateMu.Unlock()
			cfgMu.Lock()
			cfg.ClipWatch = cwVal
			cfgMu.Unlock()
			saveConfig(&cfgMu, &cfg)
			st := "OFF"
			if cwVal {
				st = "ON"
			}
			say("happy", "Clipboard watcher: "+st, 4.5, false)
		case "/voice", "/tts":
			if tts.engine == "" {
				say("angry", tts.StatusStr(), 6.0, false)
				return
			}
			tts.mu.Lock()
			tts.enabled = !tts.enabled
			en := tts.enabled
			tts.mu.Unlock()
			if !en {
				tts.Stop()
			}
			cfgMu.Lock()
			cfg.VoiceEnabled = en
			cfgMu.Unlock()
			saveConfig(&cfgMu, &cfg)
			say("happy", tts.StatusStr(), 4.5, en)
		case "/night", "/horror":
			stateMu.Lock()
			nightMode = !nightMode
			nmVal := nightMode
			stateMu.Unlock()
			cfgMu.Lock()
			cfg.NightMode = nmVal
			cfgMu.Unlock()
			saveConfig(&cfgMu, &cfg)
			st := "OFF"
			if nmVal {
				st = "ON (00:00-03:00)"
			}
			say("surprised", "Night glitch mode: "+st, 5.0, false)
		case "/wmaker":
			ok, msg := applyWindowMakerHints()
			if ok {
				say("happy", msg, 7.0, false)
			} else {
				say("angry", msg, 7.0, false)
			}
		case "/githook":
			target := arg
			if target == "" {
				target = resolveActiveRepoDir()
			}
			ok, msg := installGitPostCommitHook(target)
			if ok {
				say("happy", msg, 6.5, false)
			} else {
				say("angry", msg, 6.5, false)
			}
		case "/proj":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "add":
				ptoks := strings.SplitN(subArg, " ", 2)
				if len(ptoks) < 2 {
					say("neutral", "Usage: /proj add <name> <dir>", 5.5, false)
					return
				}
				pname := strings.ToLower(strings.TrimSpace(ptoks[0]))
				pdir := filepath.Clean(strings.TrimSpace(ptoks[1]))
				if info, err := os.Stat(pdir); err != nil || !info.IsDir() {
					say("angry", "Directory not found: "+pdir, 5.0, false)
					return
				}
				ctx := buildProjectContext(pdir)
				cfgMu.Lock()
				if cfg.Projects == nil {
					cfg.Projects = map[string]string{}
				}
				cfg.Projects[pname] = pdir
				cfg.ActiveProject = pname
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				setProjCtx(ctx)
				lastGitPoll = time.Time{}
				say("happy", "Project '"+pname+"' active.", 5.0, false)
			case "switch", "use":
				pname := strings.ToLower(subArg)
				cfgMu.Lock()
				pdir, ok := cfg.Projects[pname]
				if ok {
					cfg.ActiveProject = pname
				}
				cfgMu.Unlock()
				if !ok {
					say("angry", "Unknown project '"+pname+"'.", 5.0, false)
					return
				}
				ctx := buildProjectContext(pdir)
				saveConfig(&cfgMu, &cfg)
				setProjCtx(ctx)
				lastGitPoll = time.Time{}
				say("happy", "Switched to project '"+pname+"'.", 5.0, false)
			case "del", "rm", "remove":
				pname := strings.ToLower(subArg)
				if pname == "" {
					say("neutral", "Usage: /proj del <name>", 4.5, false)
					return
				}
				cfgMu.Lock()
				_, existed := cfg.Projects[pname]
				wasActive := cfg.ActiveProject == pname
				if existed {
					delete(cfg.Projects, pname)
					if wasActive {
						cfg.ActiveProject = ""
					}
				}
				cfgMu.Unlock()
				if !existed {
					say("angry", "Unknown project '"+pname+"'.", 4.5, false)
					return
				}
				saveConfig(&cfgMu, &cfg)
				if wasActive {
					setProjCtx("")
					lastGitPoll = time.Time{}
				}
				say("neutral", "Deleted project '"+pname+"'.", 4.5, false)
			case "open", "term", "shell":
				targetDir := resolveActiveRepoDir()
				if subArg != "" {
					cfgMu.Lock()
					pdir, ok := cfg.Projects[strings.ToLower(subArg)]
					cfgMu.Unlock()
					if ok {
						targetDir = pdir
					} else {
						targetDir = filepath.Clean(subArg)
					}
				}
				termBin, err := openTerminalInDir(targetDir)
				if err != nil {
					say("angry", err.Error(), 6.0, false)
				} else {
					say("happy", fmt.Sprintf("Opened %s in %s.", termBin, filepath.Base(targetDir)), 5.0, false)
				}
			case "off":
				cfgMu.Lock()
				cfg.ActiveProject = ""
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				setProjCtx("")
				lastGitPoll = time.Time{}
				say("neutral", "Cleared active project.", 4.0, false)
			default:
				cfgMu.Lock()
				var names []string
				for k := range cfg.Projects {
					names = append(names, k)
				}
				act := cfg.ActiveProject
				cfgMu.Unlock()
				sort.Strings(names)
				if len(names) == 0 {
					say("neutral", "No projects. Use /proj add <name> <dir>", 5.5, false)
				} else {
					say("neutral", fmt.Sprintf("Projects (%s): %s", act, strings.Join(names, ", ")), 7.0, false)
				}
			}
		case "/svc":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "add":
				stoks := strings.SplitN(subArg, " ", 2)
				if len(stoks) < 2 {
					say("neutral", "Usage: /svc add <name> <cmd>", 5.5, false)
					return
				}
				sname := strings.ToLower(strings.TrimSpace(stoks[0]))
				scmd := strings.TrimSpace(stoks[1])
				cfgMu.Lock()
				cfg.Services[sname] = scmd
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				say("happy", "Registered service '"+sname+"'.", 5.0, false)
			case "start":
				sname := strings.ToLower(subArg)
				cfgMu.Lock()
				scmd, ok := cfg.Services[sname]
				cfgMu.Unlock()
				if !ok {
					say("angry", "Unknown service '"+sname+"'.", 4.5, false)
					return
				}
				okStart, msg := supervisor.Start(sname, scmd)
				if okStart {
					say("happy", msg, 5.5, false)
				} else {
					say("angry", msg, 5.5, false)
				}
			case "stop":
				okStop, msg := supervisor.Stop(strings.ToLower(subArg))
				if okStop {
					say("neutral", msg, 5.0, false)
				} else {
					say("angry", msg, 5.0, false)
				}
			case "restart":
				sname := strings.ToLower(subArg)
				cfgMu.Lock()
				scmd, ok := cfg.Services[sname]
				cfgMu.Unlock()
				if !ok {
					say("angry", "Unknown service '"+sname+"'.", 4.5, false)
					return
				}
				okR, msg := supervisor.Restart(sname, scmd)
				if okR {
					say("happy", msg, 5.5, false)
				} else {
					say("angry", msg, 5.5, false)
				}
			case "del", "rm":
				sname := strings.ToLower(subArg)
				_, _ = supervisor.Stop(sname)
				cfgMu.Lock()
				delete(cfg.Services, sname)
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				say("neutral", "Removed service '"+sname+"'.", 4.5, false)
			default:
				cfgMu.Lock()
				snap := map[string]string{}
				for k, v := range cfg.Services {
					snap[k] = v
				}
				cfgMu.Unlock()
				say("neutral", supervisor.StatusSummary(snap), 7.0, false)
			}
		case "/macro":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "add":
				mtoks := strings.SplitN(subArg, " ", 2)
				if len(mtoks) < 2 {
					say("neutral", "Usage: /macro add <name> <cmd1>; <cmd2>", 5.5, false)
					return
				}
				mname := strings.ToLower(strings.TrimSpace(mtoks[0]))
				mseq := strings.TrimSpace(mtoks[1])
				cfgMu.Lock()
				cfg.Macros[mname] = mseq
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				say("happy", "Saved macro '"+mname+"'.", 5.0, false)
			case "del", "rm":
				mname := strings.ToLower(subArg)
				cfgMu.Lock()
				delete(cfg.Macros, mname)
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				say("neutral", "Deleted macro '"+mname+"'.", 4.5, false)
			case "list":
				cfgMu.Lock()
				var keys []string
				for k := range cfg.Macros {
					keys = append(keys, k)
				}
				cfgMu.Unlock()
				if len(keys) == 0 {
					say("neutral", "No macros saved.", 4.5, false)
				} else {
					say("neutral", "Macros: "+strings.Join(keys, ", "), 6.5, false)
				}
			default:
				target := sub
				if sub == "run" {
					target = strings.ToLower(subArg)
				}
				cfgMu.Lock()
				seqStr, ok := cfg.Macros[target]
				cfgMu.Unlock()
				if !ok {
					say("angry", "Unknown macro '"+target+"'.", 4.5, false)
					return
				}
				for _, step := range strings.Split(seqStr, ";") {
					if strings.TrimSpace(step) != "" {
						handleCommand(strings.TrimSpace(step), depth+1)
					}
				}
			}
		case "/pomo":
			switch strings.ToLower(arg) {
			case "off", "stop":
				stateMu.Lock()
				pomo = nil
				activeTimerEnd = time.Time{}
				activeTimerLabel = ""
				stateMu.Unlock()
				say("neutral", "Pomodoro stopped.", 4.0, false)
			case "next":
				stateMu.Lock()
				curP := pomo
				stateMu.Unlock()
				if curP == nil {
					startPomo(25, 5, "work", 1)
				} else if curP.Phase == "work" {
					startPomo(curP.WorkMin, curP.BreakMin, "break", curP.Cycle)
				} else {
					startPomo(curP.WorkMin, curP.BreakMin, "work", curP.Cycle+1)
				}
			case "":
				startPomo(25, 5, "work", 1)
			default:
				toks := strings.Fields(arg)
				wm, err1 := strconv.ParseFloat(toks[0], 64)
				bm := 5.0
				if len(toks) > 1 {
					if v, err2 := strconv.ParseFloat(toks[1], 64); err2 == nil && v > 0 {
						bm = v
					}
				}
				if err1 != nil || wm <= 0 {
					say("angry", "Usage: /pomo [work_min] [break_min] | next | off", 5.5, false)
					return
				}
				startPomo(wm, bm, "work", 1)
			}
		case "/logs":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "add":
				ltoks := strings.SplitN(subArg, " ", 2)
				if len(ltoks) < 2 {
					say("neutral", "Usage: /logs add <name> <path>", 5.5, false)
					return
				}
				lname := strings.ToLower(strings.TrimSpace(ltoks[0]))
				lpath := filepath.Clean(strings.TrimSpace(ltoks[1]))
				fi, err := os.Stat(lpath)
				if err != nil || fi.IsDir() {
					say("angry", "Log file not found: "+lpath, 5.0, false)
					return
				}
				cfgMu.Lock()
				cfg.WatchedLogs[lname] = lpath
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				stateMu.Lock()
				logOffsets[lname] = fi.Size()
				stateMu.Unlock()
				say("happy", "Watching log '"+lname+"'.", 5.0, false)
			case "del", "rm":
				lname := strings.ToLower(subArg)
				cfgMu.Lock()
				delete(cfg.WatchedLogs, lname)
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				stateMu.Lock()
				delete(logOffsets, lname)
				stateMu.Unlock()
				say("neutral", "Removed log '"+lname+"'.", 4.5, false)
			case "off":
				cfgMu.Lock()
				cfg.WatchedLogs = map[string]string{}
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				stateMu.Lock()
				logOffsets = map[string]int64{}
				stateMu.Unlock()
				say("neutral", "Cleared log watchers.", 4.5, false)
			default:
				cfgMu.Lock()
				var keys []string
				for k := range cfg.WatchedLogs {
					keys = append(keys, k)
				}
				cfgMu.Unlock()
				if len(keys) == 0 {
					say("neutral", "No log watchers. Use /logs add <name> <path>", 5.5, false)
				} else {
					say("neutral", "Watched logs: "+strings.Join(keys, ", "), 6.5, false)
				}
			}
		case "/fix":
			clip := arg
			if clip == "" {
				clip = getLastVetDiag()
			}
			if clip == "" {
				clip = getClipboardText()
			}
			if clip == "" {
				say("angry", "Run /vet first or copy an error.", 5.0, false)
				return
			}
			if len(clip) > 1600 {
				clip = clip[:1600]
			}
			_ = askLLM("Give the root cause and concise fix for this error:\n"+clip, getSystemVitals(), 180)
		case "/pet":
			stateMu.Lock()
			mood = "chill"
			stateMu.Unlock()
			say("happy", "*purrs in 8-bit* Mood: chill.", 4.5, false)
		case "/coffee":
			stateMu.Lock()
			mood = "wired"
			stateMu.Unlock()
			say("surprised", "Caffeine injected. Mood: wired.", 4.5, false)
		case "/link":
			lnk := arg
			if lnk == "" {
				lnk = getClipboardText()
			}
			if lnk == "" {
				say("neutral", "Usage: /link <url> (or copy a URL first)", 5.0, false)
				return
			}
			cfgMu.Lock()
			act := cfg.ActiveProject
			cfgMu.Unlock()
			appendNote("[LINK] "+lnk, act)
			say("happy", "Bookmarked link to notes.md.", 4.5, false)
		case "/todo":
			if arg == "" {
				say("neutral", "Usage: /todo <task>", 4.5, false)
				return
			}
			cfgMu.Lock()
			act := cfg.ActiveProject
			cfgMu.Unlock()
			appendNote("[ ] TODO: "+arg, act)
			say("happy", "Added todo to notes.md.", 4.5, false)
		case "/servers":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "add":
				tToks := strings.SplitN(subArg, " ", 2)
				h, p, ok := parseHostPort(tToks[0], 22)
				if !ok {
					say("angry", "Use format host:port (e.g. whitenode45.ddns.net:22)", 5.5, false)
					return
				}
				norm := fmt.Sprintf("%s:%d", h, p)
				lbl := norm
				if len(tToks) > 1 && strings.TrimSpace(tToks[1]) != "" {
					lbl = strings.TrimSpace(tToks[1])
				}
				cfgMu.Lock()
				exists := false
				for _, x := range cfg.WatchedServers {
					if x.Target == norm {
						exists = true
						break
					}
				}
				if !exists {
					cfg.WatchedServers = append(cfg.WatchedServers, ServerTarget{Target: norm, Label: lbl})
				}
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				pollServersAsync(true)
			case "del", "rm":
				cfgMu.Lock()
				var kept []ServerTarget
				for _, x := range cfg.WatchedServers {
					if x.Target != subArg && x.Label != subArg {
						kept = append(kept, x)
					}
				}
				cfg.WatchedServers = kept
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				stateMu.Lock()
				delete(serverStates, subArg)
				stateMu.Unlock()
				say("neutral", "Removed server target if present.", 4.5, false)
			case "check":
				pollServersAsync(true)
			default:
				cfgMu.Lock()
				snap := append([]ServerTarget(nil), cfg.WatchedServers...)
				cfgMu.Unlock()
				if len(snap) == 0 {
					say("neutral", "No servers watched. Use /servers add host:port [label]", 6.0, false)
					return
				}
				var items []string
				stateMu.Lock()
				for i, x := range snap {
					if i >= 4 {
						break
					}
					st, ok := serverStates[x.Target]
					tag := "..."
					if ok {
						if st.Up {
							tag = fmt.Sprintf("UP %dms", st.Ms)
						} else {
							tag = "DOWN"
						}
					}
					lbl := x.Label
					if lbl == "" {
						lbl = x.Target
					}
					items = append(items, fmt.Sprintf("#%d %s [%s]", i+1, lbl, tag))
				}
				stateMu.Unlock()
				say("neutral", strings.Join(items, " | "), 9.0, false)
			}
		case "/ping":
			h, p, ok := parseHostPort(arg, 22)
			if !ok {
				say("angry", "Usage: /ping whitenode45.ddns.net:22", 5.0, false)
				return
			}
			say("surprised", fmt.Sprintf("Probing %s:%d...", h, p), 10.0, false)
			go func() {
				up, ms := probeTCP(h, p, 3*time.Second)
				if up {
					say("happy", fmt.Sprintf("%s:%d ONLINE (%dms).", h, p, ms), 7.0, false)
				} else {
					say("angry", fmt.Sprintf("%s:%d DOWN / unreachable.", h, p), 8.0, true)
				}
			}()
		case "/slots":
			cfgMu.Lock()
			srvURL := cfg.LlamaServerURL
			mdl := cfg.LlamaModel
			cfgMu.Unlock()
			go func() {
				busy, tot, err := fetchLlamaSlots(srvURL)
				if err != nil {
					say("angry", fmt.Sprintf("Slots unavailable: %v", err), 5.5, false)
					return
				}
				stateMu.Lock()
				busySlots = busy
				totalSlots = tot
				stateMu.Unlock()
				exp := "happy"
				if busy > 0 {
					exp = "surprised"
				}
				say(exp, fmt.Sprintf("Slots: %d/%d busy (%s)", busy, tot, mdl), 6.5, false)
			}()
		case "/rss":
			subParts := strings.SplitN(arg, " ", 2)
			sub := strings.ToLower(subParts[0])
			subArg := ""
			if len(subParts) > 1 {
				subArg = strings.TrimSpace(subParts[1])
			}
			switch sub {
			case "add":
				if subArg == "" {
					say("neutral", "Usage: /rss add https://example.com/feed.xml", 5.5, false)
					return
				}
				cfgMu.Lock()
				cfg.RSSFeeds = append(cfg.RSSFeeds, subArg)
				feeds := append([]string(nil), cfg.RSSFeeds...)
				cfgMu.Unlock()
				saveConfig(&cfgMu, &cfg)
				say("happy", "Added RSS feed. Polling...", 4.5, false)
				go func() {
					stateMu.Lock()
					seenCopy := map[string]bool{}
					for k, v := range rssSeen {
						seenCopy[k] = v
					}
					stateMu.Unlock()
					titles, updatedSeen := pollRSSOnce(feeds, seenCopy)
					stateMu.Lock()
					rssSeen = updatedSeen
					stateMu.Unlock()
					if len(titles) > 0 {
						msg := "RSS: " + titles[0]
						trigExpr, trigSpeak, _ := applyTriggerEvent(msg, "surprised", true)
						say(trigExpr, msg, 12.0, trigSpeak)
					} else {
						say("neutral", "RSS checked: no new items.", 5.0, false)
					}
				}()
			case "check":
				cfgMu.Lock()
				feeds := append([]string(nil), cfg.RSSFeeds...)
				cfgMu.Unlock()
				if len(feeds) == 0 {
					say("neutral", "No RSS feeds configured.", 4.5, false)
					return
				}
				go func() {
					stateMu.Lock()
					seenCopy := map[string]bool{}
					for k, v := range rssSeen {
						seenCopy[k] = v
					}
					stateMu.Unlock()
					titles, updatedSeen := pollRSSOnce(feeds, seenCopy)
					stateMu.Lock()
					rssSeen = updatedSeen
					stateMu.Unlock()
					if len(titles) > 0 {
						msg := "RSS: " + titles[0]
						trigExpr, trigSpeak, _ := applyTriggerEvent(msg, "surprised", true)
						say(trigExpr, msg, 12.0, trigSpeak)
					} else {
						say("happy", "RSS checked: no new items.", 5.0, false)
					}
				}()
			default:
				cfgMu.Lock()
				fc := len(cfg.RSSFeeds)
				cfgMu.Unlock()
				say("neutral", fmt.Sprintf("Subscribed RSS feeds: %d", fc), 5.0, false)
			}
		case "/stats":
			say("neutral", getSystemVitals(), 10.0, false)
		case "/avatar":
			if arg == "" {
				avail := listAvailableAvatars()
				stateMu.Lock()
				avLbl := avatar.Label
				avKind := avatar.Kind
				stateMu.Unlock()
				say("neutral", fmt.Sprintf("Current: %s (%s) | Avail: %s", avLbl, avKind, strings.Join(avail, ", ")), 7.5, false)
				return
			}
			newAv := loadAvatarAsset(arg)
			stateMu.Lock()
			oldAv := avatar
			avatar = newAv
			stateMu.Unlock()
			oldAv.Unload()
			cfgMu.Lock()
			cfg.Avatar = arg
			cfgMu.Unlock()
			saveConfig(&cfgMu, &cfg)
			say("happy", fmt.Sprintf("Loaded %s (%s).", newAv.Label, strings.ToUpper(newAv.Kind)), 5.0, false)
		case "/save":
			cfgMu.Lock()
			ix, iy := int(winX), int(winY)
			cfg.WinX = &ix
			cfg.WinY = &iy
			stateMu.Lock()
			cfg.Wandering = wandering
			cfg.Sitting = sitting
			cfg.DockMode = dockMode
			cfg.NightMode = nightMode
			cfg.ClipWatch = clipWatch
			cfg.Mood = mood
			cfg.Theme = themeName
			cfg.VizEnabled = vizEnabled
			cfg.WatchedPort = watchedPort
			stateMu.Unlock()
			cfgMu.Unlock()
			saveConfig(&cfgMu, &cfg)
			say("happy", "Saved config.", 4.0, false)
		default:
			say("surprised", "Unknown command "+cmd+". Try /help", 4.5, false)
		}
	}

	defer func() {
		close(stopCh)
		deck.Stop()
		supervisor.StopAll()
		tts.Stop()
		if sockLn != nil {
			_ = sockLn.Close()
		}
		if webhookSrv != nil {
			_ = webhookSrv.Close()
		}
		stateMu.Lock()
		avToUnload := avatar
		stateMu.Unlock()
		avToUnload.Unload()
		rl.CloseWindow()
	}()

	for !rl.WindowShouldClose() {
		dt := float64(rl.GetFrameTime())
		if dt <= 0 || dt > 0.25 {
			dt = 1.0 / float64(targetFPS)
		}
		now := time.Now()
		elapsed := now.Sub(startTime).Seconds()

		if rl.IsFileDropped() {
			dropped := rl.LoadDroppedFiles()
			for _, fpath := range dropped {
				ext := strings.ToLower(filepath.Ext(fpath))
				if ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp" || ext == ".bmp" || ext == ".glb" || ext == ".gltf" || ext == ".obj" {
					handleCommand("/avatar "+fpath, 0)
				} else if ext == ".mod" || ext == ".xm" || ext == ".it" || ext == ".s3m" || ext == ".mptm" || ext == ".sid" || ext == ".nsf" || ext == ".spc" {
					handleCommand("/mod play "+filepath.Base(fpath), 0)
				} else if info, err := os.Stat(fpath); err == nil && info.IsDir() {
					handleCommand("/avatar "+fpath, 0)
				} else if rawB, err := os.ReadFile(fpath); err == nil {
					snippet := string(rawB)
					if len(snippet) > 2000 {
						snippet = snippet[:2000]
					}
					_ = askLLM("Briefly summarize or inspect "+filepath.Base(fpath)+":\n"+snippet, getSystemVitals(), 140)
				}
			}
			rl.UnloadDroppedFiles()
		}

		for i := 0; i < 16; i++ {
			select {
			case rawLine := <-cmdQueue:
				stateMu.Lock()
				lastActivity = now
				sleeping = false
				stateMu.Unlock()
				low := strings.ToLower(rawLine)
				if strings.HasPrefix(low, "say ") {
					p := strings.SplitN(rawLine, " ", 3)
					if len(p) == 3 && (strings.EqualFold(p[1], "neutral") || strings.EqualFold(p[1], "happy") || strings.EqualFold(p[1], "angry") || strings.EqualFold(p[1], "surprised")) {
						trigExpr, trigSpeak, _ := applyTriggerEvent(p[2], strings.ToLower(p[1]), true)
						say(trigExpr, p[2], 9.0, trigSpeak)
					} else {
						txt := strings.TrimPrefix(rawLine, "say ")
						trigExpr, trigSpeak, _ := applyTriggerEvent(txt, "neutral", true)
						say(trigExpr, txt, 9.0, trigSpeak)
					}
				} else if strings.HasPrefix(low, "expr ") {
					ne := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(rawLine, "expr ")))
					if ne == "neutral" || ne == "happy" || ne == "angry" || ne == "surprised" {
						stateMu.Lock()
						expr = ne
						stateMu.Unlock()
					}
				} else if strings.HasPrefix(low, "anim ") {
					handleCommand("/anim "+strings.TrimSpace(strings.TrimPrefix(rawLine, "anim ")), 0)
				} else if strings.HasPrefix(low, "ask ") {
					_ = askLLM(strings.TrimSpace(strings.TrimPrefix(rawLine, "ask ")), getSystemVitals(), 140)
				} else if strings.HasPrefix(rawLine, "/") {
					handleCommand(rawLine, 0)
				} else {
					trigExpr, trigSpeak, matched := applyTriggerEvent(rawLine, "neutral", false)
					if matched {
						say(trigExpr, rawLine, 9.5, trigSpeak)
					} else {
						handleCommand(rawLine, 0)
					}
				}
			default:
				break
			}
		}

		for _, cr := range supervisor.PollCrashes() {
			msg := fmt.Sprintf("Service '%s' exited (%s)!", cr[0], cr[1])
			trigExpr, trigSpeak, _ := applyTriggerEvent(msg, "angry", true)
			say(trigExpr, msg, 12.0, trigSpeak)
		}

		stateMu.Lock()
		tEnd := activeTimerEnd
		tLbl := activeTimerLabel
		curPomo := pomo
		wpPtr := watchedPort
		tpStr := tailPath
		wwName := watchedWidget
		stateMu.Unlock()

		if !tEnd.IsZero() && !now.Before(tEnd) {
			if curPomo != nil {
				if curPomo.Phase == "work" {
					startPomo(curPomo.WorkMin, curPomo.BreakMin, "break", curPomo.Cycle)
				} else {
					startPomo(curPomo.WorkMin, curPomo.BreakMin, "work", curPomo.Cycle+1)
				}
			} else {
				stateMu.Lock()
				activeTimerEnd = time.Time{}
				activeTimerLabel = ""
				stateMu.Unlock()
				say("surprised", "Time's up: "+tLbl+"!", 15.0, true)
			}
		}

		if wpPtr != nil && now.Sub(lastWatchPoll).Seconds() >= 10.0 {
			lastWatchPoll = now
			portNum := *wpPtr
			go func() {
				up, _ := probeTCP("127.0.0.1", portNum, 1500*time.Millisecond)
				stateMu.Lock()
				prev := watchedPortUp
				nextUp := up
				watchedPortUp = &nextUp
				stateMu.Unlock()
				if prev != nil && *prev != up {
					if up {
						say("happy", fmt.Sprintf("Port %d went ONLINE!", portNum), 11.0, true)
					} else {
						say("angry", fmt.Sprintf("Port %d went DOWN!", portNum), 11.0, true)
					}
				}
			}()
		}

		if tpStr != "" && now.Sub(lastTailPoll).Seconds() >= 2.0 {
			lastTailPoll = now
			if fi, err := os.Stat(tpStr); err == nil && !fi.IsDir() {
				stateMu.Lock()
				off := tailOffset
				if fi.Size() < off {
					off = 0
				}
				if fi.Size() > off {
					if f, err := os.Open(tpStr); err == nil {
						_, _ = f.Seek(off, io.SeekStart)
						chunk, _ := io.ReadAll(f)
						tailOffset, _ = f.Seek(0, io.SeekCurrent)
						_ = f.Close()
						stateMu.Unlock()
						reErr := regexp.MustCompile(`(?i)\b(panic|error|fatal|segfault|traceback)\b`)
						for _, ln := range strings.Split(string(chunk), "\n") {
							trimmed := strings.TrimSpace(ln)
							if trimmed == "" {
								continue
							}
							trigExpr, trigSpeak, matched := applyTriggerEvent(trimmed, "angry", true)
							if matched || reErr.MatchString(trimmed) {
								if len(trimmed) > 95 {
									trimmed = trimmed[:95]
								}
								say(trigExpr, "Log alert: "+trimmed, 10.0, trigSpeak)
								break
							}
						}
					} else {
						stateMu.Unlock()
					}
				} else {
					stateMu.Unlock()
				}
			}
		}

		if wwName != "" && now.Sub(lastWidgetPoll).Seconds() >= 30.0 {
			lastWidgetPoll = now
			go func(wName string) {
				_, outTxt, err := runWidgetScript(wName)
				shortB := outTxt
				if len(shortB) > 22 {
					shortB = shortB[:22]
				}
				stateMu.Lock()
				if err != nil {
					watchedWidgetBadge = wName + ":ERR"
				} else {
					watchedWidgetBadge = shortB
				}
				stateMu.Unlock()
			}(wwName)
		}

		if now.Sub(lastGitPoll).Seconds() >= gitPollSec {
			lastGitPoll = now
			pollGitAsync(false, false)
		}

		if meshMon.IsEnabled() && now.Sub(lastMeshPoll).Seconds() >= meshPollSec {
			lastMeshPoll = now
			pollMeshAsync(false)
		}

		cfgMu.Lock()
		hasServers := len(cfg.WatchedServers) > 0
		rssFeeds := append([]string(nil), cfg.RSSFeeds...)
		rssSec := cfg.RSSPollSec
		llmURL := cfg.LlamaServerURL
		wLoc := cfg.WeatherLoc
		rWatch := cfg.RelayWatch
		watchedLogs := map[string]string{}
		for k, v := range cfg.WatchedLogs {
			watchedLogs[k] = v
		}
		cfgMu.Unlock()

		if rWatch && now.Sub(lastRelayPoll).Seconds() >= relayPollSec {
			lastRelayPoll = now
			pollRelayAsync(false)
		}

		if wLoc != "" && now.Sub(lastWeatherPoll).Seconds() >= weatherPollSec {
			lastWeatherPoll = now
			pollWeatherAsync(wLoc, false)
		}

		if hasServers && now.Sub(lastServerPoll).Seconds() >= serverPollSec {
			lastServerPoll = now
			pollServersAsync(false)
		}

		if now.Sub(lastSlotPoll).Seconds() >= slotPollSec {
			lastSlotPoll = now
			go func() {
				if b, t, err := fetchLlamaSlots(llmURL); err == nil {
					stateMu.Lock()
					busySlots = b
					totalSlots = t
					stateMu.Unlock()
				}
			}()
		}

		if now.Sub(lastMediaPoll).Seconds() >= mediaPollSec {
			lastMediaPoll = now
			go func() {
				deckPlaying, deckLabel := deck.IsPlaying()
				if deckPlaying {
					meta := deck.PollMetadata()
					if meta != "" {
						deckLabel = meta
					}
					stateMu.Lock()
					audioPlaying = true
					audioEnergy = 0.88
					nowPlayingTicker = deckLabel
					stateMu.Unlock()
					return
				}
				trk, playing, energy := probeMediaActivity()
				stateMu.Lock()
				audioPlaying = playing
				audioEnergy = energy
				if deckLabel != "" {
					nowPlayingTicker = deckLabel
				} else if playing && trk != "" {
					nowPlayingTicker = trk
				} else {
					nowPlayingTicker = ""
				}
				stateMu.Unlock()
			}()
		}

		if now.Sub(lastThermalPoll).Seconds() >= 15.0 {
			lastThermalPoll = now
			if gtemp, ok := getGPUTemp(); ok && gtemp >= 82 && now.Sub(thermalWarnedAt).Seconds() > 180.0 {
				thermalWarnedAt = now
				say("angry", fmt.Sprintf("Thermal alert: GPU at %dC!", gtemp), 10.0, true)
			}
		}

		if len(rssFeeds) > 0 && now.Sub(lastRSSPoll).Seconds() >= math.Max(60.0, rssSec) {
			lastRSSPoll = now
			go func() {
				stateMu.Lock()
				seenCopy := map[string]bool{}
				for k, v := range rssSeen {
					seenCopy[k] = v
				}
				stateMu.Unlock()
				titles, updated := pollRSSOnce(feedsOr(rssFeeds), seenCopy)
				stateMu.Lock()
				rssSeen = updated
				stateMu.Unlock()
				if len(titles) > 0 {
					msg := "RSS: " + titles[0]
					trigExpr, trigSpeak, _ := applyTriggerEvent(msg, "surprised", true)
					say(trigExpr, msg, 13.0, trigSpeak)
				}
			}()
		}

		if len(watchedLogs) > 0 {
			for lname, lpath := range watchedLogs {
				fi, err := os.Stat(lpath)
				if err != nil || fi.IsDir() {
					continue
				}
				stateMu.Lock()
				off := logOffsets[lname]
				if fi.Size() < off {
					off = 0
				}
				if fi.Size() > off {
					if f, err := os.Open(lpath); err == nil {
						_, _ = f.Seek(off, io.SeekStart)
						chunk, _ := io.ReadAll(f)
						logOffsets[lname], _ = f.Seek(0, io.SeekCurrent)
						_ = f.Close()
						stateMu.Unlock()
						reErr := regexp.MustCompile(`(?i)\b(panic|error|fatal|segfault|traceback)\b`)
						for _, ln := range strings.Split(string(chunk), "\n") {
							trimmed := strings.TrimSpace(ln)
							if trimmed == "" {
								continue
							}
							trigExpr, trigSpeak, matched := applyTriggerEvent(trimmed, "angry", true)
							if matched || reErr.MatchString(trimmed) {
								if len(trimmed) > 95 {
									trimmed = trimmed[:95]
								}
								say(trigExpr, fmt.Sprintf("[%s] %s", lname, trimmed), 10.0, trigSpeak)
								break
							}
						}
						continue
					}
				}
				stateMu.Unlock()
			}
		}

		stateMu.Lock()
		cwEnabled := clipWatch
		isBusyLLM := thinking || fetchingURL || capturingSnap
		stateMu.Unlock()
		if cwEnabled && !isBusyLLM && now.Sub(lastClipPoll).Seconds() >= clipWatchSec {
			lastClipPoll = now
			curClip := getClipboardText()
			if curClip != "" && curClip != lastSeenClip {
				lastSeenClip = curClip
				reErrClip := regexp.MustCompile(`(?i)\b(panic:|Traceback \(most recent call last\)|fatal error:|undefined:|syntax error)\b`)
				if reErrClip.MatchString(curClip) {
					shortC := curClip
					if len(shortC) > 1500 {
						shortC = shortC[:1500]
					}
					_ = askLLM("Diagnose this clipboard error and give a concise fix:\n"+shortC, getSystemVitals(), 180)
				} else if regexp.MustCompile(`(?i)^https?://\S+$`).MatchString(strings.TrimSpace(curClip)) {
					readURLAsync(strings.TrimSpace(curClip))
				}
			}
		}

		stateMu.Lock()
		if !sleeping && !thinking && !inputActive && !paletteOpen && now.Sub(lastActivity).Seconds() > sleepAfterSec {
			sleeping = true
			wandering = false
			bubbleText = "Zzz..."
			bubbleUntil = now.Add(4 * time.Second)
		}
		canAmbient := !sleeping && !thinking && !inputActive && !paletteOpen && !dockMode && now.Sub(lastAmbient).Seconds() > ambientEverySec
		if canAmbient {
			lastAmbient = now
		}
		stateMu.Unlock()
		if canAmbient {
			_ = askLLM("Drop a short, unprompted idle comment about sitting on the desktop right now.", getSystemVitals(), 100)
		}

		stateMu.Lock()
		isDocked := dockMode
		isInput := inputActive
		isPalette := paletteOpen
		isMenu := menuOpen
		stateMu.Unlock()

		ctrlHeld := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
		shiftHeld := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)

		if ctrlHeld && rl.IsKeyPressed(rl.KeyP) {
			if isDocked {
				setDockMode(false)
			}
			stateMu.Lock()
			paletteOpen = !paletteOpen
			inputActive = false
			menuOpen = false
			paletteIdx = 0
			lastActivity = now
			sleeping = false
			stateMu.Unlock()
			paletteBuf = nil
			isPalette = paletteOpen
			isInput = false
		}

		if isPalette {
			for {
				ch := rl.GetCharPressed()
				if ch == 0 {
					break
				}
				if ch >= 32 && ch != 127 {
					paletteBuf = append(paletteBuf, ch)
					paletteIdx = 0
				}
			}
			if rl.IsKeyPressed(rl.KeyBackspace) && len(paletteBuf) > 0 {
				paletteBuf = paletteBuf[:len(paletteBuf)-1]
				paletteIdx = 0
			}
			matches := filterPalette(string(paletteBuf))
			if rl.IsKeyPressed(rl.KeyDown) && len(matches) > 0 {
				paletteIdx = (paletteIdx + 1) % len(matches)
			}
			if rl.IsKeyPressed(rl.KeyUp) && len(matches) > 0 {
				paletteIdx = (paletteIdx - 1 + len(matches)) % len(matches)
			}
			if rl.IsKeyPressed(rl.KeyEscape) {
				paletteBuf = nil
				stateMu.Lock()
				paletteOpen = false
				stateMu.Unlock()
			}
			if rl.IsKeyPressed(rl.KeyEnter) {
				paletteBuf = nil
				stateMu.Lock()
				paletteOpen = false
				lastActivity = now
				sleeping = false
				stateMu.Unlock()
				if len(matches) > 0 {
					chosen := matches[clampInt(paletteIdx, 0, len(matches)-1)]
					if chosen.Prefill {
						inputBuf = []rune(chosen.Command)
						stateMu.Lock()
						inputActive = true
						stateMu.Unlock()
					} else {
						handleCommand(chosen.Command, 0)
					}
				}
			}
		} else if !isInput {
			if ctrlHeld && rl.IsKeyPressed(rl.KeyC) {
				stateMu.Lock()
				cb := bubbleText
				stateMu.Unlock()
				_ = setClipboardText(cb)
			} else if ctrlHeld && rl.IsKeyPressed(rl.KeyV) {
				if p := strings.Join(strings.Fields(getClipboardText()), " "); p != "" {
					if isDocked {
						setDockMode(false)
					}
					inputBuf = []rune(p)
					stateMu.Lock()
					inputActive = true
					menuOpen = false
					lastActivity = now
					sleeping = false
					stateMu.Unlock()
				}
			} else {
				if rl.IsKeyPressed(rl.KeyOne) || rl.IsKeyPressed(rl.KeyKp1) {
					snapCorner(1)
				}
				if rl.IsKeyPressed(rl.KeyTwo) || rl.IsKeyPressed(rl.KeyKp2) {
					snapCorner(2)
				}
				if rl.IsKeyPressed(rl.KeyThree) || rl.IsKeyPressed(rl.KeyKp3) {
					snapCorner(3)
				}
				if rl.IsKeyPressed(rl.KeyFour) || rl.IsKeyPressed(rl.KeyKp4) {
					snapCorner(4)
				}
				if rl.IsKeyPressed(rl.KeyD) {
					handleCommand("/dock", 0)
				}
				if rl.IsKeyPressed(rl.KeyT) && shiftHeld {
					handleCommand("/theme next", 0)
				}
				if rl.IsKeyPressed(rl.KeyV) {
					handleCommand("/viz", 0)
				}
				if rl.IsKeyPressed(rl.KeyA) {
					handleCommand("/anim next", 0)
				}
				if rl.IsKeyPressed(rl.KeyW) {
					handleCommand("/wander", 0)
				}
				if rl.IsKeyPressed(rl.KeyS) {
					handleCommand("/sit", 0)
				}
				if rl.IsKeyPressed(rl.KeyN) {
					handleCommand("/avatars", 0)
				}
				if rl.IsKeyPressed(rl.KeyQ) {
					break
				}
			}
		}

		if isInput {
			for {
				ch := rl.GetCharPressed()
				if ch == 0 {
					break
				}
				if ch >= 32 && ch != 127 {
					inputBuf = append(inputBuf, ch)
				}
			}
			if rl.IsKeyPressed(rl.KeyBackspace) && len(inputBuf) > 0 {
				inputBuf = inputBuf[:len(inputBuf)-1]
			}
			if rl.IsKeyPressed(rl.KeyEscape) {
				inputBuf = nil
				stateMu.Lock()
				inputActive = false
				stateMu.Unlock()
			}
			if ctrlHeld && rl.IsKeyPressed(rl.KeyV) {
				if p := strings.Join(strings.Fields(getClipboardText()), " "); p != "" {
					inputBuf = append(inputBuf, []rune(p)...)
				}
			}
			if ctrlHeld && rl.IsKeyPressed(rl.KeyC) {
				stateMu.Lock()
				cb := bubbleText
				stateMu.Unlock()
				payload := strings.TrimSpace(string(inputBuf))
				if payload == "" {
					payload = cb
				}
				_ = setClipboardText(payload)
			}
			if rl.IsKeyPressed(rl.KeyEnter) {
				msg := strings.TrimSpace(string(inputBuf))
				inputBuf = nil
				stateMu.Lock()
				inputActive = false
				lastActivity = now
				sleeping = false
				stateMu.Unlock()
				if msg != "" {
					handleCommand(msg, 0)
				}
			}
		} else if !isPalette && rl.IsKeyPressed(rl.KeyEnter) {
			if isDocked {
				setDockMode(false)
			}
			stateMu.Lock()
			inputActive = true
			menuOpen = false
			lastActivity = now
			sleeping = false
			stateMu.Unlock()
		}

		menuOpts := []string{
			"Command Palette [Ctrl+P]",
			"Pack Prompt (/pack)",
			"Relay Check (/relay check)",
			"Project Open (/proj open)",
			"Git Commit Msg (/git msg)",
			"Git Status (/git)",
			"Git Diff Summary (/git diff)",
			"Crumb: Recent (/crumb)",
			"Checkpoint Save (/cp)",
			"Checkpoint Restore (/cp restore)",
			"Vet & Build Check (/vet)",
			"Vet + Auto-Fix (/vet fix)",
			"LLM Status (/llm status)",
			"Snap Region (/snap)",
			"Weather (/weather check)",
			"Mesh Poll (/mesh check)",
			"BBS Door: Hex Hack",
			"Radio: Play (/radio play)",
			"Chip/Mod: Random (/mod random)",
			"Audio: Stop (/radio stop)",
			"Chat / Command",
			"Stand Still (/stand)",
			"Sit / Stand (/sit)",
			"Cycle Theme (/theme)",
			"64x64 Mini-Dock [D]",
			"Next Avatar [N]",
			"Check Servers",
			"Save Config",
		}
		menuActions := []string{
			"/palette",
			"/pack",
			"/relay check",
			"/proj open",
			"/git msg",
			"/git status",
			"/git diff",
			"/crumb list",
			"/cp",
			"/cp restore",
			"/vet",
			"/vet fix",
			"/llm status",
			"/snap",
			"/weather check",
			"/mesh check",
			"/door hack",
			"/radio play",
			"/mod random",
			"/radio stop",
			"__chat__",
			"/stand",
			"/sit",
			"/theme next",
			"/dock",
			"/avatars",
			"/servers check",
			"/save",
		}

		mousePos := rl.GetMousePosition()
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			stateMu.Lock()
			lastActivity = now
			sleeping = false
			stateMu.Unlock()

			if isDocked {
				dragging = true
				dragMoved = false
				dragStartMouse = mousePos
				dragStartWin = rl.NewVector2(winX, winY)
			} else if isPalette {
				px, py, pw, ph := int32(18), int32(52), winW-36, int32(250)
				palBox := rl.NewRectangle(float32(px), float32(py), float32(pw), float32(ph))
				if rl.CheckCollisionPointRec(mousePos, palBox) {
					matches := filterPalette(string(paletteBuf))
					sel := clampInt(paletteIdx, 0, maxInt(0, len(matches)-1))
					startRow := 0
					if sel >= 11 {
						startRow = sel - 10
					}
					row := int((mousePos.Y - float32(py+29)) / 19)
					if row >= 0 && row < 11 && startRow+row < len(matches) {
						chosen := matches[startRow+row]
						paletteBuf = nil
						stateMu.Lock()
						paletteOpen = false
						stateMu.Unlock()
						if chosen.Prefill {
							inputBuf = []rune(chosen.Command)
							stateMu.Lock()
							inputActive = true
							stateMu.Unlock()
						} else {
							handleCommand(chosen.Command, 0)
						}
					}
				} else {
					paletteBuf = nil
					stateMu.Lock()
					paletteOpen = false
					stateMu.Unlock()
				}
			} else if isMenu {
				menuOpen = false
				mwBox := int32(188)
				mhBox := int32(len(menuOpts)*18 + 8)
				mx := int32(menuPos.X)
				my := int32(menuPos.Y)
				if mx+mwBox > winW-4 {
					mx = winW - mwBox - 4
				}
				if my+mhBox > winH-4 {
					my = winH - mhBox - 4
				}
				if mousePos.X >= float32(mx) && mousePos.X <= float32(mx+mwBox) && mousePos.Y >= float32(my) && mousePos.Y <= float32(my+mhBox) {
					itemIdx := int((mousePos.Y - float32(my+4)) / 18)
					if itemIdx >= 0 && itemIdx < len(menuActions) {
						act := menuActions[itemIdx]
						if act == "__chat__" {
							stateMu.Lock()
							inputActive = true
							stateMu.Unlock()
						} else {
							handleCommand(act, 0)
						}
					}
				}
			} else {
				barRect := rl.NewRectangle(12, float32(winH-36), float32(winW-24), 26)
				if rl.CheckCollisionPointRec(mousePos, barRect) {
					stateMu.Lock()
					inputActive = true
					stateMu.Unlock()
				} else {
					dragging = true
					dragMoved = false
					dragStartMouse = mousePos
					dragStartWin = rl.NewVector2(winX, winY)
				}
			}
		}

		if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
			if isDocked {
				setDockMode(false)
			} else if isPalette {
				paletteBuf = nil
				stateMu.Lock()
				paletteOpen = false
				stateMu.Unlock()
			} else {
				stateMu.Lock()
				menuOpen = !menuOpen
				menuPos = mousePos
				stateMu.Unlock()
			}
		}

		if dragging {
			if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
				dx := mousePos.X - dragStartMouse.X
				dy := mousePos.Y - dragStartMouse.Y
				if math.Abs(float64(dx)) > 3 || math.Abs(float64(dy)) > 3 {
					dragMoved = true
				}
				cwNow, chNow := winW, winH
				if isDocked {
					cwNow, chNow = dockSize, dockSize
				}
				nx, ny := clampPos(dragStartWin.X+dx, dragStartWin.Y+dy, cwNow, chNow)
				winX, winY = nx, ny
				rl.SetWindowPosition(int(winX), int(winY))
			} else {
				wasDockTap := isDocked && !dragMoved
				dragging = false
				if wasDockTap {
					setDockMode(false)
				}
			}
		}

		stateMu.Lock()
		isWalk := wandering && !dockMode && !sitting && !sleeping && !dragging && !inputActive && !paletteOpen && !thinking && !menuOpen
		isSit := sitting
		curExpr := expr
		curBubble := bubbleText
		curBubbleUntil := bubbleUntil
		curSleep := sleeping
		curMood := mood
		curBusy := busySlots
		curTot := totalSlots
		curUnread := unreadDockAlert
		curTimerEnd := activeTimerEnd
		curTimerLbl := activeTimerLabel
		curViz := vizEnabled
		isAudio := audioPlaying
		energy := audioEnergy
		npTicker := nowPlayingTicker
		curRelayTicker := relayTicker
		wxBadge := weatherBadge
		curGitBadge := gitBadge
		wwBadge := watchedWidgetBadge
		avKind := avatar.Kind
		stateMu.Unlock()

		meshBadge := meshMon.Badge()

		for i := range vizBars {
			freq := 2.4 + float64(i)*1.35
			var target float32
			if isAudio {
				wave := float32(0.5 + 0.5*math.Sin(elapsed*freq*2.3+float64(i)*0.9))
				jitter := float32(0.75 + 0.25*rand.Float64())
				target = energy * wave * jitter
			} else if curViz {
				target = float32(0.10 + 0.08*math.Sin(elapsed*2.0+float64(i)*0.7))
			} else {
				target = 0.0
			}
			vizBars[i] = vizBars[i]*0.65 + target*0.35
		}

		if curBusy > 0 && !curSleep {
			curExpr = "surprised"
		}

		if isWalk {
			winX += float32(dt) * vx
			if winX <= 0 {
				winX = 0
				vx = wanderSpeed
			} else if winX >= float32(screenW-winW) {
				winX = float32(screenW - winW)
				if winX < 0 {
					winX = 0
				}
				vx = -wanderSpeed
			}
			rl.SetWindowPosition(int(winX), int(winY))
		}

		spinSpeed := float32(45.0)
		if isWalk {
			spinSpeed = 95.0
		} else if curSleep {
			spinSpeed = 12.0
		} else if isAudio {
			spinSpeed = 75.0
		}
		yawDeg = float32(math.Mod(float64(yawDeg)+dt*float64(spinSpeed), 360.0))

		th := currentTheme()
		hr := time.Now().Hour()
		stateMu.Lock()
		witching := nightMode && hr >= 0 && hr < 3
		stateMu.Unlock()

		rl.BeginDrawing()
		rl.ClearBackground(th.Bg)

		if isDocked {
			ledCol := rl.NewColor(85, 235, 145, 255)
			stateMu.Lock()
			for _, s := range serverStates {
				if !s.Up {
					ledCol = rl.NewColor(245, 75, 85, 255)
					break
				}
			}
			stateMu.Unlock()
			if curExpr == "angry" {
				ledCol = rl.NewColor(245, 75, 85, 255)
			} else if isBusyLLM || curBusy > 0 {
				ledCol = rl.NewColor(245, 200, 80, 255)
			} else if curSleep {
				ledCol = rl.NewColor(95, 110, 140, 255)
			}

			if th.Beveled {
				drawBevelBox(0, 0, dockSize, dockSize, th.BevelLight, th.BevelDark)
				rl.DrawRectangle(4, 4, dockSize-8, dockSize-8, th.StageBg)
				drawBevelBox(4, 4, dockSize-8, dockSize-8, th.BevelDark, th.BevelLight)
			} else {
				rl.DrawRectangleLines(0, 0, dockSize, dockSize, th.Accent)
			}

			stateMu.Lock()
			if avKind == "2d" {
				if tex, ok := avatar.Frame2D(curExpr, isWalk, curSleep, now.Before(curBubbleUntil), elapsed); ok {
					src := rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height))
					dst := rl.NewRectangle(8, 8, 48, 48)
					rl.DrawTexturePro(tex, src, dst, rl.NewVector2(0, 0), 0, rl.White)
				}
			} else {
				bob := float32(math.Sin(elapsed*3.5) * 1.5)
				avatar.Render3D(yawDeg, 10.0, bob, curExpr, th.Accent, elapsed, isWalk, curSleep, false)
			}
			stateMu.Unlock()

			if curViz {
				drawVisualizerBars(7, dockSize-13, dockSize-14, 8, vizBars, th.Accent, rl.NewColor(25, 28, 34, 180))
			}

			rl.DrawCircle(dockSize-9, 9, 4, ledCol)
			if curUnread && int(elapsed*3)%2 == 0 {
				rl.DrawText("!", 6, 5, 14, rl.NewColor(255, 220, 95, 255))
			} else if curSleep {
				rl.DrawText("z", 6, 5, 12, th.Accent)
			}
			rl.EndDrawing()
			continue
		}

		if th.Beveled {
			drawBevelBox(0, 0, winW, winH, th.BevelLight, th.BevelDark)
			drawBevelBox(1, 1, winW-2, winH-2, th.BevelLight, th.BevelDark)
		} else {
			rl.DrawRectangleLines(0, 0, winW, winH, th.Accent)
		}

		rl.DrawRectangle(2, 2, winW-4, 20, th.TitleBg)
		cfgMu.Lock()
		bName := cfg.BuddyName
		actP := cfg.ActiveProject
		cfgMu.Unlock()
		stanceTag := "STILL"
		if isWalk {
			stanceTag = "ROAM"
		} else if isSit {
			stanceTag = "SIT"
		}
		hdr := fmt.Sprintf("%s [%s/%s] • %s", bName, th.Name, stanceTag, curMood)
		if actP != "" {
			hdr = fmt.Sprintf("%s/%s [%s] • %s", bName, actP, th.Name, curMood)
		}
		rl.DrawText(hdr, 8, 5, 12, th.TitleFg)

		if now.Before(curBubbleUntil) || isBusyLLM {
			drawWrappedBubble(curBubble, 12, 26, winW-24, 76, th)
		}

		stage := rl.NewRectangle(16, 110, float32(winW-32), 212)
		if th.Beveled {
			rl.DrawRectangle(int32(stage.X), int32(stage.Y), int32(stage.Width), int32(stage.Height), th.StageBg)
			drawBevelBox(int32(stage.X), int32(stage.Y), int32(stage.Width), int32(stage.Height), th.BevelDark, th.BevelLight)
		} else {
			rl.DrawRectangleRounded(stage, 0.04, 6, th.StageBg)
			rl.DrawRectangleRoundedLines(stage, 0.04, 6, th.StageBorder)
		}

		glitchDX := float32(0)
		if witching && rand.Float64() < 0.08 {
			glitchDX = float32(rand.Intn(9) - 4)
		}

		beatBob := float32(math.Sin(elapsed*3.2) * 3.0)
		if isAudio {
			beatBob = float32(math.Sin(elapsed*7.5) * 5.0 * float64(energy))
		}
		if isSit {
			beatBob += 10
		}
		if curSleep {
			beatBob += 14
		}

		stateMu.Lock()
		if avKind == "2d" {
			if tex, ok := avatar.Frame2D(curExpr, isWalk, curSleep, now.Before(curBubbleUntil), elapsed); ok {
				src := rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height))
				if isWalk && vx < 0 {
					src.Width = -src.Width
				}
				dst := rl.NewRectangle(stage.X+stage.Width/2-76+glitchDX, stage.Y+stage.Height/2-88+beatBob, 152, 176)
				rl.DrawTexturePro(tex, src, dst, rl.NewVector2(0, 0), 0, rl.White)
			}
		} else {
			rl.BeginScissorMode(int32(stage.X)+2, int32(stage.Y)+2, int32(stage.Width)-4, int32(stage.Height)-4)
			pitch := float32(12.0)
			if isSit {
				pitch = 22.0
			} else if curSleep {
				pitch = 35.0
			}
			avatar.Render3D(yawDeg, pitch, -beatBob*0.4, curExpr, th.Accent, elapsed, isWalk, curSleep, true)
			rl.EndScissorMode()
		}
		stateMu.Unlock()

		if curViz {
			vxPos := int32(stage.X) + 10
			vyPos := int32(stage.Y+stage.Height) - 34
			drawVisualizerBars(vxPos, vyPos, 54, 24, vizBars, th.Accent, rl.NewColor(12, 14, 18, 190))
		}

		activeMarquee := npTicker
		if activeMarquee == "" {
			activeMarquee = curRelayTicker
		}
		if activeMarquee != "" {
			marqX := int32(stage.X) + 70
			marqW := int32(stage.Width) - 76
			marqY := int32(stage.Y+stage.Height) - 18
			rl.BeginScissorMode(marqX, marqY-2, marqW, 16)
			txtW := rl.MeasureText(activeMarquee, 11)
			drawX := marqX
			if txtW > marqW {
				span := txtW + 32
				off := int32(math.Mod(elapsed*26.0, float64(span)))
				drawX = marqX - off
				rl.DrawText(activeMarquee, drawX+span, marqY, 11, th.Accent)
			}
			rl.DrawText(activeMarquee, drawX, marqY, 11, th.Accent)
			rl.EndScissorMode()
		}

		if th.Scanlines {
			for sy := int32(stage.Y) + 3; sy < int32(stage.Y+stage.Height)-2; sy += 4 {
				rl.DrawLine(int32(stage.X)+2, sy, int32(stage.X+stage.Width)-2, sy, rl.NewColor(0, 0, 0, 55))
			}
		}

		if curSleep {
			zOff := int32(math.Mod(elapsed*18, 24))
			rl.DrawText("Zzz", int32(stage.X+stage.Width)-42, int32(stage.Y)+28-zOff, 14, th.Accent)
		}

		var badges []string
		if !curTimerEnd.IsZero() && now.Before(curTimerEnd) {
			rem := int(curTimerEnd.Sub(now).Seconds())
			badges = append(badges, fmt.Sprintf("%s %02d:%02d", curTimerLbl, rem/60, rem%60))
		}
		stateMu.Lock()
		if len(serverStates) > 0 {
			upCnt := 0
			for _, st := range serverStates {
				if st.Up {
					upCnt++
				}
			}
			badges = append(badges, fmt.Sprintf("SRV %d/%d", upCnt, len(serverStates)))
		}
		if cwEnabled {
			badges = append(badges, "CLIP")
		}
		if curTot > 0 {
			badges = append(badges, fmt.Sprintf("SLOTS %d/%d", curBusy, curTot))
		}
		stateMu.Unlock()
		if curGitBadge != "" {
			badges = append(badges, curGitBadge)
		}
		if wxBadge != "" {
			badges = append(badges, wxBadge)
		}
		if meshBadge != "" {
			badges = append(badges, meshBadge)
		}
		if svcN := supervisor.RunningCount(); svcN > 0 {
			badges = append(badges, fmt.Sprintf("SVC %d", svcN))
		}
		if wwBadge != "" {
			badges = append(badges, wwBadge)
		}
		if len(badges) > 0 {
			bLine := strings.Join(badges, " | ")
			if len(bLine) > 42 {
				bLine = bLine[:42]
			}
			badgeCol := rl.NewColor(240, 210, 120, 255)
			if th.Beveled {
				badgeCol = rl.NewColor(20, 20, 26, 255)
			}
			rl.DrawText(bLine, 14, winH-54, 11, badgeCol)
		}

		bar := rl.NewRectangle(12, float32(winH-36), float32(winW-24), 26)
		if th.Beveled {
			rl.DrawRectangle(int32(bar.X), int32(bar.Y), int32(bar.Width), int32(bar.Height), th.InputBg)
			drawBevelBox(int32(bar.X), int32(bar.Y), int32(bar.Width), int32(bar.Height), th.BevelDark, th.BevelLight)
		} else {
			rl.DrawRectangleRounded(bar, 0.2, 6, th.InputBg)
			barBorder := th.StageBorder
			if isInput {
				barBorder = th.Accent
			}
			rl.DrawRectangleRoundedLines(bar, 0.2, 6, barBorder)
		}

		promptText := "[Enter] chat [Ctrl+P] palette"
		if isInput {
			promptText = "> " + string(inputBuf) + "_"
			if len(promptText) > 35 {
				promptText = "<" + promptText[len(promptText)-34:]
			}
		}
		rl.DrawText(promptText, int32(bar.X)+7, int32(bar.Y)+6, 13, th.InputFg)

		if isPalette {
			px, py, pw, ph := int32(18), int32(52), winW-36, int32(250)
			rl.DrawRectangle(px, py, pw, ph, rl.NewColor(18, 20, 26, 245))
			rl.DrawRectangleLines(px, py, pw, ph, th.Accent)
			rl.DrawText("PALETTE: "+string(paletteBuf)+"_", px+8, py+7, 12, th.Accent)
			rl.DrawLine(px+4, py+24, px+pw-4, py+24, th.StageBorder)

			matches := filterPalette(string(paletteBuf))
			if len(matches) == 0 {
				rl.DrawText("No matching commands.", px+10, py+34, 12, rl.NewColor(160, 165, 178, 255))
			} else {
				sel := clampInt(paletteIdx, 0, len(matches)-1)
				startRow := 0
				if sel >= 11 {
					startRow = sel - 10
				}
				for row := 0; row < 11 && startRow+row < len(matches); row++ {
					idx := startRow + row
					ry := py + 29 + int32(row)*19
					if idx == sel {
						rl.DrawRectangle(px+4, ry-1, pw-8, 18, rl.NewColor(48, 62, 86, 255))
					}
					lbl := matches[idx].Label
					if len(lbl) > 36 {
						lbl = lbl[:36]
					}
					rl.DrawText(lbl, px+8, ry+2, 12, rl.NewColor(235, 238, 245, 255))
				}
			}
		}

		if isMenu {
			mwBox := int32(188)
			mhBox := int32(len(menuOpts)*18 + 8)
			mx := int32(menuPos.X)
			my := int32(menuPos.Y)
			if mx+mwBox > winW-4 {
				mx = winW - mwBox - 4
			}
			if my+mhBox > winH-4 {
				my = winH - mhBox - 4
			}
			rl.DrawRectangle(mx, my, mwBox, mhBox, rl.NewColor(20, 22, 28, 255))
			rl.DrawRectangleLines(mx, my, mwBox, mhBox, th.Accent)
			for idx, lbl := range menuOpts {
				ry := my + 4 + int32(idx)*18
				if rl.CheckCollisionPointRec(mousePos, rl.NewRectangle(float32(mx+2), float32(ry), float32(mwBox-4), 17)) {
					rl.DrawRectangle(mx+2, ry, mwBox-4, 17, rl.NewColor(48, 58, 78, 255))
				}
				rl.DrawText(lbl, mx+8, ry+2, 12, rl.NewColor(235, 238, 245, 255))
			}
		}

		rl.EndDrawing()
	}
}

func feedsOr(in []string) []string {
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
