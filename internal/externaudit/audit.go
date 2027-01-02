package externaudit

import (
	"fmt"
	"os"
	"path/filepath"
)

// Document is the user-facing `gom.externaudit.v1` JSON artifact.
// The scanner is heuristic: rows report reviewed registry state, not a proof
// that a callback never escapes.
type Document struct {
	Schema   string      `json:"schema"`
	Root     string      `json:"root"`
	Registry string      `json:"registry"`
	OK       bool        `json:"ok"`
	Summary  Summary     `json:"summary"`
	Targets  []TargetRow `json:"targets"`
	Problems []string    `json:"problems"`
}

type Summary struct {
	Targets             int `json:"targets"`
	Signals             int `json:"signals"`
	AllowedSignals      int `json:"allowed_signals"`
	UnregisteredSignals int `json:"unregistered_signals"`
	Problems            int `json:"problems"`
}

type TargetRow struct {
	Dir          string      `json:"dir"`
	Name         string      `json:"name"`
	Index        int         `json:"index"`
	Backing      string      `json:"backing"`
	TargetReason string      `json:"target_reason,omitempty"`
	Signals      []SignalRow `json:"signals"`
}

type SignalRow struct {
	Kind   string `json:"kind"`
	Detail string `json:"detail,omitempty"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// Audit scans root and validates the registry. relativeDirs selects the
// user-facing target directory form (relative to root); the repo-internal
// legacy tool passes false to keep its historical stdlib-prefixed keys.
func Audit(root, registryPath string, relativeDirs bool) (Document, error) {
	doc := Document{
		Schema:   "gom.externaudit.v1",
		Root:     filepath.ToSlash(filepath.Clean(root)),
		Registry: filepath.ToSlash(filepath.Clean(registryPath)),
		Targets:  []TargetRow{},
		Problems: []string{},
	}
	rep, err := scanWithOptions(root, relativeDirs)
	if err != nil {
		return doc, err
	}
	regs, err := loadRegistry(registryPath)
	if err != nil {
		if os.IsNotExist(err) {
			if len(rep.Targets) != 0 {
				rep.Problems = append(rep.Problems, fmt.Sprintf("%s: registry not found; create it with target entries for reviewed noescape externs", registryPath))
			}
		} else {
			rep.Problems = append(rep.Problems, fmt.Sprintf("load extern callback audit registry: %v", err))
		}
	}
	validation := registryValidation{
		problems:      append([]string{}, rep.Problems...),
		allowed:       map[int]registration{},
		targetReasons: map[string]string{},
	}
	if err == nil {
		validation = validateRegistry(rep, regs, registryPath)
	}
	doc.Problems = append(doc.Problems, validation.problems...)

	signalRows := map[target][]SignalRow{}
	for i, sig := range rep.Signals {
		row := SignalRow{
			Kind:   sig.Kind,
			Detail: sig.Detail,
			File:   sig.File,
			Line:   sig.Line,
			Status: "unregistered",
		}
		if allow, ok := validation.allowed[i]; ok {
			row.Status = "allowed"
			row.Reason = allow.reason
		} else if compilerHelperAllow(sig) {
			row.Status = "compiler-allowed"
			row.Reason = "compiler-reviewed non-retaining helper slices.SortFunc"
		}
		signalRows[sig.Target] = append(signalRows[sig.Target], row)
		if row.Status == "unregistered" {
			doc.Summary.UnregisteredSignals++
		} else {
			doc.Summary.AllowedSignals++
		}
	}
	for _, tg := range rep.Targets {
		rows := signalRows[tg]
		if rows == nil {
			rows = []SignalRow{}
		}
		doc.Targets = append(doc.Targets, TargetRow{
			Dir:          tg.Dir,
			Name:         tg.Name,
			Index:        tg.Index,
			Backing:      tg.Backing,
			TargetReason: validation.targetReasons[targetKey(tg.Dir, tg.Name, tg.Index)],
			Signals:      rows,
		})
	}
	doc.Summary.Targets = len(doc.Targets)
	doc.Summary.Signals = len(rep.Signals)
	doc.Summary.Problems = len(doc.Problems)
	doc.OK = len(doc.Problems) == 0
	return doc, nil
}

func compilerHelperAllow(sig signal) bool {
	return sig.Detail == "slices.SortFunc" && (sig.Kind == "closure-pass" || sig.Kind == "callback-pass")
}
