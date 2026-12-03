package editor

import (
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nsgo-dev/game/internal/releaseplan"
	"github.com/nsgo-dev/game/pkg/project"
	"github.com/nsgo-dev/nsgo/targets"
)

// MiniProgramPreflight contains the non-secret inputs checked before a
// developer-tool upload starts. The upload key itself is never returned in a
// readiness item or error.
type MiniProgramPreflight struct {
	Provider string
	// MiniGame is true for a mini game upload, whose AppID nsgo.yaml keeps under minigame.appid rather than miniprogram.appid.
	MiniGame    bool
	AppID       string
	Version     string
	Description string
	UploadKey   string
	RemoteIP    string
	IPAllowlist []string
}

// MaxMiniProgramDescriptionLen is the most characters a WeChat or Douyin version description may have.
const MaxMiniProgramDescriptionLen = 200

// minMiniProgramUploadKeyLen is the shortest upload key the preflight accepts, in bytes.
const minMiniProgramUploadKeyLen = 16

// maxMiniProgramAppIDLen bounds an AppID; WeChat's (wx…) and Douyin's (tt…) are 18 characters.
const maxMiniProgramAppIDLen = 32

// miniProgramProvider returns the mini program platform name dest publishes to (the name after miniprogram_ in its NSGo target and its key under nsgo.yaml's miniprogram.appid), or false when dest is not a mini program destination.
func miniProgramProvider(dest PublishDestination) (string, bool) {
	switch dest {
	case PublishDestWeChat:
		return "wechat", true
	case PublishDestDouyin:
		return "douyin", true
	default:
		return "", false
	}
}

// miniAppIDSection is the nsgo.yaml section that keeps the AppID of an upload row for platform: minigame for a mini game preset, which is registered apart from its mini program, else miniprogram.
func miniAppIDSection(platform string) string {
	if platform == releaseplan.MiniGamePlatform {
		return releaseplan.MiniGamePlatform
	}
	return targets.MiniProgram
}

// miniAppIDKey is the nsgo.yaml key of provider's AppID for an upload row of platform, such as minigame.appid.wechat.
func miniAppIDKey(platform, provider string) string {
	return miniAppIDSection(platform) + ".appid." + provider
}

// miniPublishTarget returns the provider and the NSGo target that dest uploads for an export preset of platform that built builtTargets. A minigame preset uploads its minigame_<provider> target and a mini program preset its miniprogram_<provider> target; a minigame preset whose builtTargets name neither that target nor the whole minigame platform is refused, since it built no package for that provider.
func miniPublishTarget(platform string, dest PublishDestination, builtTargets []string) (provider, target string, err error) {
	provider, ok := miniProgramProvider(dest)
	if !ok {
		return "", "", fmt.Errorf("%w: %q", ErrInvalidPublishDestination, dest)
	}
	if platform != releaseplan.MiniGamePlatform {
		return provider, targets.MiniProgram + "_" + provider, nil
	}
	target = releaseplan.MiniGamePlatform + "_" + provider
	if len(builtTargets) > 0 && !slices.Contains(builtTargets, target) && !slices.Contains(builtTargets, releaseplan.MiniGamePlatform) {
		return "", "", fmt.Errorf("editor: this minigame preset builds %s, not %s; add %s to its targets before uploading to %s", strings.Join(builtTargets, ", "), target, target, dest.DisplayName())
	}
	return provider, target, nil
}

// ValidateMiniProgramAppID checks that appID looks like an AppID the provider ("wechat" or "douyin") issues: its prefix (wx or tt) followed by ASCII letters and digits only. The error names nsgo.yaml's miniprogram.appid key, where the AppID is kept.
func ValidateMiniProgramAppID(provider, appID string) error {
	return validateMiniAppID(targets.MiniProgram, provider, appID)
}

// validateMiniAppID is ValidateMiniProgramAppID for an AppID nsgo.yaml keeps under section (miniprogram or minigame), which the missing-AppID error names.
func validateMiniAppID(section, provider, appID string) error {
	var prefix string
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "wechat":
		provider, prefix = "wechat", "wx"
	case "douyin":
		provider, prefix = "douyin", "tt"
	default:
		return fmt.Errorf("editor: unsupported mini-program provider %q", provider)
	}
	if appID == "" {
		return fmt.Errorf("editor: mini-program app id is required: set %s.appid.%s in nsgo.yaml", section, provider)
	}
	ok := strings.HasPrefix(appID, prefix) && len(appID) > len(prefix) && len(appID) <= maxMiniProgramAppIDLen
	for i := 0; ok && i < len(appID); i++ {
		c := appID[i]
		ok = c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	if !ok {
		return fmt.Errorf("editor: %q is not a %s mini-program app id (%s followed by letters and digits)", appID, provider, prefix)
	}
	return nil
}

// ValidateMiniProgramDescription checks a version description: at most MaxMiniProgramDescriptionLen characters on one line, with no control characters.
func ValidateMiniProgramDescription(description string) error {
	if !utf8.ValidString(description) {
		return errors.New("editor: mini-program description is not valid UTF-8")
	}
	if n := utf8.RuneCountInString(description); n > MaxMiniProgramDescriptionLen {
		return fmt.Errorf("editor: mini-program description has %d characters, more than the %d WeChat and Douyin accept", n, MaxMiniProgramDescriptionLen)
	}
	for _, r := range description {
		if unicode.IsControl(r) {
			return errors.New("editor: mini-program description must be one line without control characters")
		}
	}
	return nil
}

// ValidateMiniProgramPreflight validates app identity, a major.minor.patch version, a description of at most MaxMiniProgramDescriptionLen characters, upload key, and optional source-IP restrictions before an upload reaches a provider.
func ValidateMiniProgramPreflight(p MiniProgramPreflight) error {
	provider := strings.ToLower(strings.TrimSpace(p.Provider))
	if provider != "wechat" && provider != "douyin" {
		return fmt.Errorf("editor: unsupported mini-program provider %q", p.Provider)
	}
	section := targets.MiniProgram
	if p.MiniGame {
		section = releaseplan.MiniGamePlatform
	}
	if err := validateMiniAppID(section, provider, p.AppID); err != nil {
		return err
	}
	version := strings.TrimSpace(p.Version)
	if version == "" {
		return errors.New("editor: mini-program version is required")
	}
	if !isMajorMinorPatch(version) {
		return fmt.Errorf("editor: mini-program version %q is not major.minor.patch (such as 1.2.3)", version)
	}
	if err := ValidateMiniProgramDescription(p.Description); err != nil {
		return err
	}
	if err := validateMiniProgramUploadKey(p.UploadKey); err != nil {
		return err
	}
	if strings.TrimSpace(p.RemoteIP) == "" || len(p.IPAllowlist) == 0 {
		return nil
	}
	remote, err := netip.ParseAddr(strings.TrimSpace(p.RemoteIP))
	if err != nil {
		return fmt.Errorf("editor: invalid mini-program source IP: %w", err)
	}
	for _, raw := range p.IPAllowlist {
		prefix, parseErr := netip.ParsePrefix(strings.TrimSpace(raw))
		if parseErr == nil && prefix.Contains(remote) {
			return nil
		}
	}
	return errors.New("editor: mini-program source IP is outside the configured allowlist")
}

func validateMiniProgramUploadKey(key string) error {
	if len(key) < minMiniProgramUploadKeyLen {
		return errors.New("editor: mini-program upload key is too short")
	}
	return nil
}

// miniProgramInvalidIPPattern finds the address in WeChat's allowlist refusal, such as "invalid ip: 203.0.113.7, reference: …" (error code -10008).
var miniProgramInvalidIPPattern = regexp.MustCompile(`(?i)invalid ip:?\s*([0-9a-f:.]+)`)

// ParseMiniProgramRefusedIP returns the address in a developer tool's "invalid ip: X" refusal, the address the vendor saw the upload come from and the one to add to the upload IP allowlist, or false when text holds no such refusal.
func ParseMiniProgramRefusedIP(text string) (netip.Addr, bool) {
	m := miniProgramInvalidIPPattern.FindStringSubmatch(text)
	if m == nil {
		return netip.Addr{}, false
	}
	raw := m[1]
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		// A refusal that ends a sentence carries a trailing period.
		addr, err = netip.ParseAddr(strings.TrimRight(raw, "."))
	}
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

// miniProgramKeyRejections are lower-case fragments of the developer tools' refusals of an upload key itself, as opposed to the address it is used from.
var miniProgramKeyRejections = []string{
	"invalid signature",
	"signature error",
	"signature verification failed",
	"invalid private key",
	"invalid privatekey",
	"private key is invalid",
	"privatekey is invalid",
	"upload key rejected",
	"签名错误",
	"私钥错误",
	"密钥错误",
}

// IsMiniProgramKeyRejection reports whether a developer tool's error text says the upload key itself was refused, rather than the address or the package.
func IsMiniProgramKeyRejection(text string) bool {
	lower := strings.ToLower(text)
	for _, frag := range miniProgramKeyRejections {
		if strings.Contains(lower, frag) {
			return true
		}
	}
	return false
}

var (
	// miniProgramPEMPattern matches a PEM block, or the start of one cut off by the end of the text.
	miniProgramPEMPattern = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]+-----.*?(?:-----END [A-Z0-9 ]+-----|\z)`)
	// miniProgramKeyPathPattern matches a path to a key file, such as WeChat's private.<appid>.key.
	miniProgramKeyPathPattern = regexp.MustCompile(`(?i)[^\s"'()<>\[\]{},;=|]*\.(?:key|pem|p8)\b`)
)

// scrubMiniProgramText removes from a developer tool's output or error every copy of the upload key and every line of it, PEM blocks, and paths to key files, so none reaches a snapshot, a log line or an error.
func scrubMiniProgramText(text string, secrets []string) string {
	text = redactSecrets(text, miniProgramSecretFragments(secrets))
	text = miniProgramPEMPattern.ReplaceAllString(text, "<redacted-private-key>")
	return miniProgramKeyPathPattern.ReplaceAllString(text, "<redacted-key-path>")
}

// miniProgramSecretFragments returns secrets with each of their lines long enough to identify the key, since a tool prints a PEM key one line at a time.
func miniProgramSecretFragments(secrets []string) []string {
	out := slices.Clone(secrets)
	for _, s := range secrets {
		for line := range strings.Lines(s) {
			if line = strings.TrimSpace(line); len(line) >= minMiniProgramUploadKeyLen && !strings.HasPrefix(line, "-----") {
				out = append(out, line)
			}
		}
	}
	return out
}

// isMajorMinorPatch reports whether version is three dot-separated runs of ASCII digits, such as 1.2.3, the form WeChat and Douyin accept for an uploaded version.
func isMajorMinorPatch(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return false
			}
		}
	}
	return true
}

// miniProgramAppID returns the AppID nsgo.yaml beside the open project sets for dest under miniprogram.appid, or "" when dest is not a mini program destination or none is set.
func (e *Editor) miniProgramAppID(dest PublishDestination) string {
	return e.miniAppID(targets.MiniProgram, dest)
}

// miniAppID returns the AppID nsgo.yaml beside the open project sets for dest under the section an upload row of platform reads (miniAppIDSection): minigame.appid for a minigame preset, else miniprogram.appid; "" when dest is not a mini program destination or none is set.
func (e *Editor) miniAppID(platform string, dest PublishDestination) string {
	provider, ok := miniProgramProvider(dest)
	if !ok || e == nil || e.ProjectPath == "" {
		return ""
	}
	cfg, err := releaseplan.ReadNSGoSettings(filepath.Dir(e.ProjectPath))
	if err != nil {
		return ""
	}
	if miniAppIDSection(platform) == releaseplan.MiniGamePlatform {
		return cfg.MiniGameAppID[provider]
	}
	return cfg.MiniProgramAppID[provider]
}

// SetMiniProgramAppID validates appID and saves it as the AppID of dest (PublishDestWeChat or PublishDestDouyin) in nsgo.yaml's miniprogram.appid beside the open project, the AppID NSGo builds the mini program with, keeping every other key and comment. The AppID is not a secret, so it lives in the project; the upload key stays in the system keychain. Mini game rows keep their own AppID (SetMiniGameAppID).
func (e *Editor) SetMiniProgramAppID(dest PublishDestination, appID string) error {
	return e.setMiniAppID(targets.MiniProgram, dest, appID)
}

// SetMiniGameAppID is SetMiniProgramAppID for a mini game: it saves appID under nsgo.yaml's minigame.appid, the AppID NSGo builds and uploads the minigame_<provider> target with, and sets it on the minigame rows of Review uploads that point at dest.
func (e *Editor) SetMiniGameAppID(dest PublishDestination, appID string) error {
	return e.setMiniAppID(releaseplan.MiniGamePlatform, dest, appID)
}

// setMiniAppID saves appID as dest's AppID under nsgo.yaml's section (miniprogram or minigame) and sets it on the Review uploads rows that point at dest and read that section.
func (e *Editor) setMiniAppID(section string, dest PublishDestination, appID string) error {
	if e == nil || e.ProjectPath == "" {
		return ErrNoProject
	}
	provider, ok := miniProgramProvider(dest)
	if !ok {
		return fmt.Errorf("editor: %s is not a mini-program destination", dest.DisplayName())
	}
	appID = strings.TrimSpace(appID)
	if err := validateMiniAppID(section, provider, appID); err != nil {
		return err
	}
	target, err := resolveBuildReleasePath(filepath.Dir(e.ProjectPath), project.NSGoFileName, true)
	if err != nil {
		return err
	}
	existing, err := os.ReadFile(target)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	set := project.SetNSGoMiniProgramAppID
	if section == releaseplan.MiniGamePlatform {
		set = project.SetNSGoMiniGameAppID
	}
	updated, err := set(existing, provider, appID)
	if err != nil {
		return err
	}
	if err := writeFileAtomic(target, updated); err != nil {
		return err
	}
	e.filesRev++
	e.buildRelease.mu.Lock()
	for i := range e.buildRelease.uploadReview.items {
		it := &e.buildRelease.uploadReview.items[i]
		if it.Destination == dest && miniAppIDSection(it.Platform) == section {
			it.AppID = appID
		}
	}
	e.buildRelease.rev++
	e.buildRelease.mu.Unlock()
	return nil
}

// miniAppIDSectionFor is the nsgo.yaml section an AppID typed for dest is saved under: minigame when every Review uploads row pointing at dest is a minigame preset's, else miniprogram.
func (e *Editor) miniAppIDSectionFor(dest PublishDestination) string {
	e.buildRelease.mu.Lock()
	defer e.buildRelease.mu.Unlock()
	game := false
	for _, it := range e.buildRelease.uploadReview.items {
		if it.Destination != dest {
			continue
		}
		if miniAppIDSection(it.Platform) != releaseplan.MiniGamePlatform {
			return targets.MiniProgram
		}
		game = true
	}
	if game {
		return releaseplan.MiniGamePlatform
	}
	return targets.MiniProgram
}
