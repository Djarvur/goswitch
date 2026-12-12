// Package config holds the daemon's YAML configuration: the schema of all
// hotkeys, timeouts, correction and MACR parameters (D-31), strict decoding
// where a typo'd key invalidates the whole document (D-33) and the hot
// reload watcher publishing last-good snapshots (D-32). The package stays
// free of D-Bus and the engine — it resolves bindings through the pure
// internal/hotkey name tables.
package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Djarvur/goswitch/internal/hotkey"
)

// Range ceilings and list caps of the schema — the DoS guard rails every
// Validate error cites (T-03-02-02, ASVS V5).
const (
	maxTapWindowMs  = 2000
	maxVerifyWaitMs = 2000
	minBackspaceCap = 1
	maxBackspaceCap = 500
	maxMACRApps     = 64

	minAutocorrectWordLen = 2
	maxAutocorrectWordLen = 16

	// maxCorrectionTerminals caps the terminal-class identity list
	// (plan 10-02) — the same DoS guard as every identity list
	// (the MaxAutocorrectBlocklist / maxMACRApps precedent).
	maxCorrectionTerminals = 64
)

// MaxAutocorrectBlocklist is the schema ceiling of autocorrect.apps_blocklist
// — the ONE source of the 64-entry cap: Autocorrect.validate cites it in its
// DoS refusal (T-06-04-01), the writer's append guard refuses before the
// append (plan 11-03), and the session actor / tray menu read it for the
// full state and the fullness label (plans 11-02/11-04).
const MaxAutocorrectBlocklist = 64

// The documented default values (config_schema): the tap window is
// ADR-002's DefaultWindow in milliseconds, the verify wait the Phase 2
// surrounding-text timer, the Backspace cap D-27's series bound. The
// autocorrect thresholds are the detector's start values pending the
// internal/detect golden corpus (plan 06-05) — change the defaults and
// detect.Params TOGETHER, never one side.
const (
	defaultTapWindowMs   = 300
	defaultVerifyWaitMs  = 100
	defaultBackspaceCap  = 50
	defaultMinWordLen    = 4
	defaultTrigramMargin = 2.0
	defaultTrigramFloor  = 1.0
)

// Validation refusals — package sentinels (the err113 discipline of the
// strict lint: no dynamically created error values), each wrapped with the
// offending field and value so every error names its field (D-33).
var (
	errTapWindowRange     = errors.New("must be in (0, 2000] ms")
	errVerifyWaitRange    = errors.New("must be in (0, 2000] ms")
	errBackspaceCapRange  = errors.New("must be in [1, 500]")
	errTapKeyBare         = errors.New("must be a bare key name — modifiers belong to word_layout_combo")
	errMACRLettersReq     = errors.New("is required when macr.enabled is true")
	errMACRLetterToken    = errors.New("must be a single lowercase letter a-z")
	errMACRAppsOverCeil   = errors.New("entries, at most 64 allowed")
	errMACRAltModifierSet = errors.New("must be ctrl_l, ctrl_r or empty (empty = not introduced)")

	errAutocorrectBlocklistOverCeil = errors.New("entries, at most 64 allowed")
	errAutocorrectBlocklistRegex    = errors.New("must be a valid regular expression")
	errAutocorrectBlocklistEmpty    = errors.New("must not be empty or blank — an empty pattern matches everything")
	errAutocorrectMinWordLenRange   = errors.New("must be in [2, 16]")
	errAutocorrectThresholdRange    = errors.New("must be positive, with trigram_margin >= trigram_floor")

	errCorrectionTerminalsOverCeil = errors.New("entries, at most 64 allowed")
	errCorrectionTerminalsRegex    = errors.New("must be a valid regular expression")
	errCorrectionTerminalsEmpty    = errors.New("must not be empty or blank — an empty pattern matches everything")
)

// altModifierCandidates is the closed set of alternative MACR modifiers
// (ADR-005 b.3) — empty means "do not introduce one". A function, not a
// package-level var: the strict lint forbids mutable globals (matrix.go
// idiom).
func altModifierCandidates() []string {
	return []string{"", "ctrl_l", "ctrl_r"}
}

// The default terminal identity anchor (plan 10-07, gap G-10-1): the
// identity source of the terminal class was dead by construction — the
// correction.terminals key is absent on the host AND in every stand-case
// document (10-UAT missing #2) — so classification leaned only on the
// churn-fragile behavioral and role sources. The two names are the UAT
// verdict's verbatim terminals (G-10-1, 2026-10-13); substring RE2
// semantics — `gnome-terminal` finds gnome-terminal-server — and explicit
// ^…$ anchoring stays the author's choice, the blocklist precedent.
// Functions, not package vars: the strict lint forbids mutable globals
// (the altModifierCandidates idiom), and a returned slice must never alias
// package state a caller could mutate.
const (
	defaultTerminalGnomeTerminal = "gnome-terminal"
	defaultTerminalWezterm       = "wezterm"
)

// DefaultTerminals returns a fresh copy of the default identity anchor —
// the value an absent correction.terminals key normalizes to and the
// built-in defaults carry.
func DefaultTerminals() []string {
	return []string{defaultTerminalGnomeTerminal, defaultTerminalWezterm}
}

// Hotkeys are the daemon's key bindings, expressed as closed-table name
// strings resolved by hotkey.ParseBinding (D-31: name strings, combos
// "+"-joined with the key last).
type Hotkeys struct {
	TapKey          string `yaml:"tap_key"`
	WordLayoutCombo string `yaml:"word_layout_combo"`
	ModeSwitchChord string `yaml:"mode_switch_chord"`
	// ReportCombo is the «сообщить о неверной конвертации» binding (quick
	// task 261212-ido): its press records the last correction attempt (the
	// performed one or a refusal) as one JSONL line in the conversions.log
	// consent surface — log-only, the field text is never touched. An EMPTY
	// value (or a missing key — the same decode) is the DISABLED state, the
	// mode_switch_chord precedent: documents written before the key load
	// with the binding off, never defaulted on.
	ReportCombo string `yaml:"report_combo"`
}

// Timeouts are the timing parameters, in milliseconds.
type Timeouts struct {
	TapWindowMs  int `yaml:"tap_window_ms"`
	VerifyWaitMs int `yaml:"verify_wait_ms"`
}

// Correction carries the replacement-ladder parameters: the D-27 Backspace
// series cap, the D-28 opt-in clipboard rung, the post-correction script
// flip switch (owner decision 2, quick plan 260927-vu8) and the terminal
// class of Phase 10 (TERM-02/D-55): anchored RE2 identity patterns naming
// the terminal applications. An ABSENT key normalizes to the default
// identity anchor (DefaultTerminals, plan 10-07 gap G-10-1 — the anchor
// named verbatim in the UAT verdict); an EXPLICIT empty list is the
// conscious opt-out — classification not configured, the pre-10-07
// behavior kept as a deliberate choice (the D-54 precedent survives as the
// opt-out form). The consumer is the classification seam of plan 10-03
// (the «configured identity» source of the terminal veto), and the list is
// capped like every identity list (the MaxAutocorrectBlocklist precedent).
type Correction struct {
	BackspaceCap        int      `yaml:"backspace_cap"`
	ClipboardRung       bool     `yaml:"clipboard_rung"`
	FlipAfterCorrection bool     `yaml:"flip_after_correction"`
	Terminals           []string `yaml:"terminals"`
}

// MACR is the Super→Ctrl remapping layer (ADR-005): a global switch, the
// remapped letter set, per-app allow lists and the alternative modifier —
// which defaults to empty, i.e. NOT introduced (ADR-005 b.3).
type MACR struct {
	Enabled     bool     `yaml:"enabled"`
	Letters     string   `yaml:"letters"`
	Apps        []string `yaml:"apps"`
	AltModifier string   `yaml:"alt_modifier"`
}

// Autocorrect is the automatic wrong-layout correction layer's schema
// section (D-54, opt-in): the global switch, the per-app blocklist of
// regex patterns (the D-53 revision — a match FORBIDS the correction;
// substring RE2 matching, explicit ^…$ anchoring, order carries no
// meaning) and the detector thresholds. The zero value is the OFF
// state: a document without the section decodes disabled, never
// activated (default off everywhere, D-54).
type Autocorrect struct {
	Enabled       bool     `yaml:"enabled"`
	AppsBlocklist []string `yaml:"apps_blocklist"`
	MinWordLen    int      `yaml:"min_word_len"`
	TrigramMargin float64  `yaml:"trigram_margin"`
	TrigramFloor  float64  `yaml:"trigram_floor"`
}

// The sound-theme event names of the built-in defaults (owner decision
// «Звуки при переключении», 2026-10-04): the flip tone and the
// autocorrect tone both play through the desktop's sound theme — both
// names verified present in this desktop's Yaru theme. The flip tone is
// NOT configurable — the owner asked for the switch and the distinct
// autocorrect event only.
const (
	DefaultSoundFlipEvent        = "bell"
	DefaultSoundAutocorrectEvent = "message"
)

// Sound is the acoustic-feedback schema section (owner decision «Звуки
// при переключении», 2026-10-04): the master switch and the distinct
// autocorrect tone's sound-theme event name. Enabled is a POINTER on
// purpose: Load never overlays defaults (the complete-document contract,
// 03-02), so an absent section decodes nil — and nil must read "on" (the
// owner's default-ON verdict), which a plain bool's zero value could not
// express. An empty AutocorrectEvent reads as the built-in default
// event. No validation: both keys are optional, and an event name is
// only checkable against the runtime desktop's sound theme.
type Sound struct {
	Enabled          *bool  `yaml:"enabled"`
	AutocorrectEvent string `yaml:"autocorrect_event"`
}

// EffectiveEnabled reports the section's effective switch: nil (the
// absent key or the whole absent section) means ON — the owner's
// default — so only an explicit enabled: false silences the sounds.
func (s Sound) EffectiveEnabled() bool {
	return s.Enabled == nil || *s.Enabled
}

// EffectiveAutocorrectEvent resolves the autocorrect tone's event name:
// an empty document value reads as the built-in default event.
func (s Sound) EffectiveAutocorrectEvent() string {
	if s.AutocorrectEvent == "" {
		return DefaultSoundAutocorrectEvent
	}

	return s.AutocorrectEvent
}

// A11y is the accessibility-magic schema section (D-8-1/REV, the owner's
// 2026-10-06 revision): the GLOBAL switch of the accessibility magic —
// nothing else. The former a11y.apps RE2 pattern list and all application
// matching semantics are REMOVED from the contract (D-8-5/REV annulled —
// the regex validation and the 64-entry ceiling existed for the list
// alone): the toolkit-accessibility key is desktop-wide, so the owner's
// verbatim verdict «раз настройка глобальная, то список не нужен, а нужен
// bool параметр, по дефолту настройка включен» collapses the section to
// one key, and the strict decoder refuses any other (a document carrying
// the removed list key is rejected whole — the loud D-33 migration). The
// magic set itself is FIXED by D-8-6/REV (the global toolkit-accessibility
// key plus the IsEnabled belt). Enabled is a POINTER on purpose — the
// Sound section's precedent (07-08): Load never overlays defaults (the
// complete-document contract, 03-02), so an absent section or key decodes
// nil — and nil must read "on" (the owner's deliberate default-ON verdict,
// D-8-6/REV, NOT the D-54 autocorrect precedent), which a plain bool's
// zero value could not express.
type A11y struct {
	Enabled *bool `yaml:"enabled"`
}

// EffectiveEnabled reports the section's effective switch — the SINGLE
// definition of the a11y semantics every consumer reads (the actor fold
// reads only this): nil (the absent key or the whole absent section) means
// ON — the owner's default-ON verdict (D-8-6/REV, the SPEC revision of
// 2026-10-06) — so only an explicit enabled: false stops the daemon from
// applying the magic. It is the section's ONLY method: there is no
// matching left to gate and no other key to resolve.
func (a A11y) EffectiveEnabled() bool {
	return a.Enabled == nil || *a.Enabled
}

// Config is the whole daemon configuration: exactly the seven sections
// hotkeys / timeouts / correction / macr / autocorrect / sound / a11y
// (D-31, D-54).
type Config struct {
	Hotkeys     Hotkeys     `yaml:"hotkeys"`
	Timeouts    Timeouts    `yaml:"timeouts"`
	Correction  Correction  `yaml:"correction"`
	MACR        MACR        `yaml:"macr"`
	Autocorrect Autocorrect `yaml:"autocorrect"`
	Sound       Sound       `yaml:"sound"`
	A11y        A11y        `yaml:"a11y"`
}

// Defaults returns the documented built-in defaults: the daemon runs on
// them when -config is absent, so they must equal the Phase 2 behavior —
// the tap window is ADR-002's DefaultWindow (300 ms), the Backspace cap
// D-27's 50, the clipboard rung off (D-28), MACR off with no
// alternative modifier (ADR-005 b.3), the post-correction script flip
// ON (owner decision 2, 2026-09-27: the mode follows a changed
// correction), the autocorrect layer OFF with a nil blocklist (D-54), the
// sound section ON with the built-in autocorrect event and the a11y
// section ON — the accessibility magic ships ENABLED by the owner's
// deliberate default-ON verdict (D-8-6/REV, the SPEC revision of
// 2026-10-06; a11y is not autocorrect, the D-54 default-off precedent does
// not reach it).
func Defaults() Config {
	return Config{
		Hotkeys: Hotkeys{
			TapKey:          defTapKey,
			WordLayoutCombo: defCombo,
			ModeSwitchChord: defModeSwitchChord,
			ReportCombo:     defReportCombo,
		},
		Timeouts: Timeouts{
			TapWindowMs:  defaultTapWindowMs,
			VerifyWaitMs: defaultVerifyWaitMs,
		},
		Correction: Correction{
			BackspaceCap:        defaultBackspaceCap,
			ClipboardRung:       false,
			FlipAfterCorrection: true,
			// The default identity anchor rides the built-in defaults too
			// (plan 10-07, G-10-1): the no-file daemon serves Defaults()
			// verbatim (the adopted path), so an absent document and no
			// document classify identically.
			Terminals: DefaultTerminals(),
		},
		MACR: MACR{
			Enabled:     false,
			Letters:     "",
			Apps:        nil,
			AltModifier: "",
		},
		// The thresholds are the detector's start values pending the
		// internal/detect golden corpus (plan 06-05) — change the defaults
		// and detect.Params TOGETHER, never one side.
		Autocorrect: Autocorrect{
			Enabled:       false,
			AppsBlocklist: nil,
			MinWordLen:    defaultMinWordLen,
			TrigramMargin: defaultTrigramMargin,
			TrigramFloor:  defaultTrigramFloor,
		},
		// The sounds ship ON (the owner's default-ON verdict) with the
		// built-in autocorrect event name — an absent document section
		// reads the same through the Effective* accessors.
		Sound: Sound{
			Enabled:          boolPtr(true),
			AutocorrectEvent: DefaultSoundAutocorrectEvent,
		},
		// The accessibility magic ships ON (the owner's default-ON verdict,
		// D-8-6/REV): an absent document section reads the same through the
		// EffectiveEnabled accessor.
		A11y: A11y{
			Enabled: boolPtr(true),
		},
	}
}

// boolPtr returns a pointer to v — the Sound and A11y sections'
// pointer-bool defaults need an addressable literal.
func boolPtr(v bool) *bool { return &v }

// The documented default binding names (shared with the corpus).
const (
	defTapKey          = "shift_r"
	defCombo           = "shift+ctrl_r"
	defModeSwitchChord = "super+space"
	// defReportCombo is the report_combo default (quick task 261212-ido):
	// Right Shift is the bare-tap territory, Shift+RightCtrl the word
	// combo, Super+Space the mode chord, and GNOME itself owns Alt+Shift_L
	// and Super+Space (switch-input-source) — Ctrl+RightAlt (ctrl+alt_r)
	// is the free, memorable gesture for «сообщить о неверной конвертации».
	defReportCombo = "ctrl+alt_r"
)

// Validate enforces the ranges and closed vocabularies; every error names
// the offending field, and any violation invalidates the whole config
// (D-33 — never a partially applied file).
func (c Config) Validate() error {
	if err := c.Hotkeys.validate(); err != nil {
		return err
	}
	if err := c.Timeouts.validate(); err != nil {
		return err
	}
	if err := c.Correction.validate(); err != nil {
		return err
	}
	if err := c.MACR.validate(); err != nil {
		return err
	}
	if err := c.Autocorrect.validate(); err != nil {
		return err
	}

	// The a11y section carries no validation: its single enabled key is a
	// bool — there is nothing to range-check, and the matching semantics
	// the old list validation served are removed from the contract
	// (D-8-5/REV annulled). The strict decoder owns the section's shape.
	return nil
}

// validate resolves the bindings through the closed hotkey name tables —
// an unknown name anywhere rejects the config (D-33). The tap key must
// additionally be a BARE key (WR-02): tap semantics are key-only — the FSM
// tracks a single keyval and no modifier state — so a modifier-bearing
// tap_key would pass the binding grammar and "apply" while its modifier
// tokens are silently ignored. The word-layout combo, the mode-switch
// chord and report_combo are the modifier-bearing bindings.
func (h Hotkeys) validate() error {
	if strings.Contains(h.TapKey, "+") {
		return fmt.Errorf("hotkeys.tap_key %q: %w", h.TapKey, errTapKeyBare)
	}
	if _, err := hotkey.ParseBinding(h.TapKey); err != nil {
		return fmt.Errorf("hotkeys.tap_key %q: %w", h.TapKey, err)
	}
	if _, err := hotkey.ParseBinding(h.WordLayoutCombo); err != nil {
		return fmt.Errorf("hotkeys.word_layout_combo %q: %w", h.WordLayoutCombo, err)
	}
	// The chord is DISABLED by an empty value — the missing-key
	// compatibility rule (the macr.alt_modifier empty precedent):
	// documents written before the key exist load unchanged with the
	// chord off, never defaulted on. The guard form (not the old early
	// return): the third branch below must stay reachable when the chord
	// is empty.
	if h.ModeSwitchChord != "" {
		if _, err := hotkey.ParseBinding(h.ModeSwitchChord); err != nil {
			return fmt.Errorf("hotkeys.mode_switch_chord %q: %w", h.ModeSwitchChord, err)
		}
	}
	// report_combo — the same empty-disables form (quick task 261212-ido):
	// documents written before the key exist load with the binding off,
	// never defaulted on; a non-empty name outside the closed tables
	// rejects the whole config (D-33).
	if h.ReportCombo != "" {
		if _, err := hotkey.ParseBinding(h.ReportCombo); err != nil {
			return fmt.Errorf("hotkeys.report_combo %q: %w", h.ReportCombo, err)
		}
	}

	return nil
}

// validate enforces the millisecond ceilings: a giant window or verify
// wait is a DoS vector, not a setting (T-03-02-02).
func (t Timeouts) validate() error {
	if t.TapWindowMs <= 0 || t.TapWindowMs > maxTapWindowMs {
		return fmt.Errorf("timeouts.tap_window_ms = %d: %w", t.TapWindowMs, errTapWindowRange)
	}
	if t.VerifyWaitMs <= 0 || t.VerifyWaitMs > maxVerifyWaitMs {
		return fmt.Errorf("timeouts.verify_wait_ms = %d: %w", t.VerifyWaitMs, errVerifyWaitRange)
	}

	return nil
}

// validate enforces the Backspace series cap range (D-27: the ladder's
// destructive series is bounded) and the terminal-class grammar
// (plan 10-02, the D-53 precedents): the identity list is capped
// unconditionally — a giant list is a DoS vector even while no consumer
// reads it (T-10-02-01) — and every pattern is compiled here, the only
// place a broken regex is visible before runtime; an empty or blank
// pattern is refused before the compile attempt (an empty string is a
// VALID RE2 that matches everything — the silent match-everything trap).
func (c Correction) validate() error {
	if c.BackspaceCap < minBackspaceCap || c.BackspaceCap > maxBackspaceCap {
		return fmt.Errorf(
			"correction.backspace_cap = %d: %w",
			c.BackspaceCap, errBackspaceCapRange,
		)
	}
	if len(c.Terminals) > maxCorrectionTerminals {
		return fmt.Errorf(
			"correction.terminals has %d %w",
			len(c.Terminals), errCorrectionTerminalsOverCeil,
		)
	}
	for i, pattern := range c.Terminals {
		if strings.TrimSpace(pattern) == "" {
			return fmt.Errorf("correction.terminals[%d] %q: %w", i, pattern, errCorrectionTerminalsEmpty)
		}
		if _, err := regexp.Compile(pattern); err != nil {
			return fmt.Errorf("correction.terminals[%d] = %q: %w", i, pattern, errCorrectionTerminalsRegex)
		}
	}

	return nil
}

// validate enforces the MACR grammar: letters are required once the layer
// is on and only single lowercase a–z tokens are allowed; the app list is
// capped; the alternative modifier is the two-name closed set of ADR-005
// b.3 candidates.
func (m MACR) validate() error {
	if m.Enabled && m.Letters == "" {
		return fmt.Errorf("macr.letters %w", errMACRLettersReq)
	}
	if m.Letters != "" {
		for _, tok := range strings.Split(m.Letters, ",") {
			if len(tok) != 1 || tok[0] < 'a' || tok[0] > 'z' {
				return fmt.Errorf("macr.letters token %q: %w", tok, errMACRLetterToken)
			}
		}
	}
	if len(m.Apps) > maxMACRApps {
		return fmt.Errorf("macr.apps has %d %w", len(m.Apps), errMACRAppsOverCeil)
	}
	if !slices.Contains(altModifierCandidates(), m.AltModifier) {
		return fmt.Errorf("macr.alt_modifier %q: %w", m.AltModifier, errMACRAltModifierSet)
	}

	return nil
}

// validate enforces the autocorrect grammar (D-54/D-53): the blocklist is
// capped unconditionally — a giant list is a DoS vector even while the
// layer is dormant (T-06-04-01, the maxMACRApps precedent) — and every
// pattern is compiled here, the only place a broken regex is visible
// before runtime; an empty or blank pattern is refused before the compile
// attempt (an empty string is a VALID RE2 that matches everything — the
// silent "block everywhere" trap, T-07-02-03). The threshold ranges bite
// on every ENABLED section (the ACTIVE condition, plan 07-02 Q4c): an
// empty blocklist no longer silences the layer — it forbids nothing — so
// enabled with zero thresholds would fire the detector degenerately and
// is refused loudly instead; a dormant (disabled) section keeps the zero
// value valid (default off everywhere, D-54). Every error names its field
// and, where one exists, the element index (D-33).
func (a Autocorrect) validate() error {
	if len(a.AppsBlocklist) > MaxAutocorrectBlocklist {
		return fmt.Errorf(
			"autocorrect.apps_blocklist has %d %w",
			len(a.AppsBlocklist), errAutocorrectBlocklistOverCeil,
		)
	}
	for i, pattern := range a.AppsBlocklist {
		if strings.TrimSpace(pattern) == "" {
			return fmt.Errorf("autocorrect.apps_blocklist[%d] %q: %w", i, pattern, errAutocorrectBlocklistEmpty)
		}
		if _, err := regexp.Compile(pattern); err != nil {
			return fmt.Errorf("autocorrect.apps_blocklist[%d] = %q: %w", i, pattern, errAutocorrectBlocklistRegex)
		}
	}
	if !a.Enabled {
		return nil
	}
	if a.MinWordLen < minAutocorrectWordLen || a.MinWordLen > maxAutocorrectWordLen {
		return fmt.Errorf("autocorrect.min_word_len = %d: %w", a.MinWordLen, errAutocorrectMinWordLenRange)
	}
	if a.TrigramFloor <= 0 {
		return fmt.Errorf("autocorrect.trigram_floor = %v: %w", a.TrigramFloor, errAutocorrectThresholdRange)
	}
	if a.TrigramMargin <= 0 || a.TrigramMargin < a.TrigramFloor {
		return fmt.Errorf("autocorrect.trigram_margin = %v: %w", a.TrigramMargin, errAutocorrectThresholdRange)
	}

	return nil
}
