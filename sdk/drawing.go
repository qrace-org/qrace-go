// This code is part of qrace.
//
// (C) Copyright Chalmers Next Labs AB 2026
//
// This code is licensed under the Apache License, Version 2.0. You may
// obtain a copy of this license in the LICENSE file in the root directory
// of this source tree or at http://www.apache.org/licenses/LICENSE-2.0.
//
// Any modifications or derivative works of this code must retain this
// copyright notice, and modified files need to carry a notice indicating
// that they have been altered from the originals.
//

package qrace

import (
	"errors"

	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// Theme is the page a drawing is made for.
type Theme int32

const (
	// ThemeLight is dark lines on white.
	ThemeLight Theme = 0
	// ThemeDark is light lines on near black.
	ThemeDark Theme = 1
)

// DrawOptions says how a circuit is drawn as text. Each option may be left out.
type DrawOptions struct {
	// Fold is the most characters a line has, 80 if it is 0, or -1 for lines as long as the circuit.
	Fold int
}

// SVGOptions says how a circuit is drawn as SVG. Each option may be left out.
type SVGOptions struct {
	// Fold is the most columns of the circuit a row has, 25 if it is 0, or -1 for one row.
	Fold int
	// Width is the most units a row is wide, before the drawing is scaled: as wide as its columns if it is 0.
	Width float64
	// Scale is how many times its own size the drawing is shown at: once if it is 0.
	Scale float64
	Theme Theme
}

// LaTeXOptions says how a circuit is drawn as LaTeX. Each option may be left out.
type LaTeXOptions struct {
	// Fold is the most columns of the circuit a row has, 25 if it is 0, or -1 for one row.
	Fold int
}

// HistogramOptions says how counts are drawn. Each option may be left out.
type HistogramOptions struct {
	// Scale is how many times its own size the chart is shown at: once if it is 0.
	Scale float64
	Theme Theme
	// ShouldShowProbabilities is whether a bar is as high as the part of the shots that had its key, and not as their
	// count.
	ShouldShowProbabilities bool
}

// NamedCounts is what a run counted, and the name the run has in a chart.
type NamedCounts struct {
	Name   string
	Counts map[string]int
}

// Draw draws the circuit as text, for a terminal. Options that are nil are none.
func (c *QuantumCircuit) Draw(options *DrawOptions) (string, error) {
	if c.err != nil {
		return "", c.err
	}
	handle, err := layer.DrawOptionsNew()
	if err != nil {
		return "", err
	}
	defer handle.Close()
	if options != nil {
		if err := setFold(handle, options.Fold, layer.DrawOptionsSetFold); err != nil {
			return "", err
		}
	}
	return layer.Draw(c.handle, handle)
}

// DrawSVG draws the circuit as the text of an SVG file, for a page. Options that are nil are none.
func (c *QuantumCircuit) DrawSVG(options *SVGOptions) (string, error) {
	if c.err != nil {
		return "", c.err
	}
	handle, err := layer.SvgOptionsNew()
	if err != nil {
		return "", err
	}
	defer handle.Close()
	if options != nil {
		if err := setFold(handle, options.Fold, layer.SvgOptionsSetFold); err != nil {
			return "", err
		}
		if err := setSize(handle, options.Width, layer.SvgOptionsSetWidth); err != nil {
			return "", err
		}
		if err := setSize(handle, options.Scale, layer.SvgOptionsSetScale); err != nil {
			return "", err
		}
		if err := layer.SvgOptionsSetTheme(handle, layer.Theme(options.Theme)); err != nil {
			return "", err
		}
	}
	return layer.DrawSvg(c.handle, handle)
}

// SimpleRender draws the circuit as SVG and as text, by the type of each. A Jupyter notebook of Go, whose kernel is
// gophernotes, calls it to show the circuit. A circuit with an error is shown as the text of the error.
func (c *QuantumCircuit) SimpleRender() map[string]any {
	svg, err := c.DrawSVG(nil)
	if err != nil {
		return map[string]any{"text/plain": err.Error()}
	}
	text, err := c.Draw(nil)
	if err != nil {
		return map[string]any{"text/plain": err.Error()}
	}
	return map[string]any{"image/svg+xml": svg, "text/plain": text}
}

// DrawLaTeX draws the circuit as the text of a LaTeX file, for a paper. It uses the package quantikz. Options that are
// nil are none.
func (c *QuantumCircuit) DrawLaTeX(options *LaTeXOptions) (string, error) {
	if c.err != nil {
		return "", c.err
	}
	handle, err := layer.LatexOptionsNew()
	if err != nil {
		return "", err
	}
	defer handle.Close()
	if options != nil {
		if err := setFold(handle, options.Fold, layer.LatexOptionsSetFold); err != nil {
			return "", err
		}
	}
	return layer.DrawLatex(c.handle, handle)
}

// DrawHistogramSVG draws counts as the text of an SVG chart: a bar for each key, as high as its count. Options that are
// nil are none.
func DrawHistogramSVG(counts map[string]int, options *HistogramOptions) (string, error) {
	handle, err := newHistogramOptions(options)
	if err != nil {
		return "", err
	}
	defer handle.Close()
	countsHandle, err := newCounts(counts)
	if err != nil {
		return "", err
	}
	defer countsHandle.Close()
	return layer.DrawHistogramSvg(countsHandle, handle)
}

// DrawHistogramOfRunsSVG draws the counts of 1 to 4 runs as one such chart, to compare them: each key has a bar of each
// run. Options that are nil are none.
func DrawHistogramOfRunsSVG(runs []NamedCounts, options *HistogramOptions) (string, error) {
	handle, err := newHistogramOptions(options)
	if err != nil {
		return "", err
	}
	defer handle.Close()
	runsHandle, err := layer.HistogramRunsNew()
	if err != nil {
		return "", err
	}
	defer runsHandle.Close()
	for _, run := range runs {
		if err := addRun(runsHandle, run); err != nil {
			return "", err
		}
	}
	return layer.DrawHistogramOfRunsSvg(runsHandle, handle)
}

func addRun(runs *layer.HistogramRuns, run NamedCounts) error {
	counts, err := newCounts(run.Counts)
	if err != nil {
		return err
	}
	defer counts.Close()
	return layer.HistogramRunsAdd(runs, &run.Name, counts)
}

// newHistogramOptions makes the options of a chart. The caller closes them.
func newHistogramOptions(options *HistogramOptions) (*layer.HistogramOptions, error) {
	handle, err := layer.HistogramOptionsNew()
	if err != nil || options == nil {
		return handle, err
	}
	err = errors.Join(
		setSize(handle, options.Scale, layer.HistogramOptionsSetScale),
		layer.HistogramOptionsSetTheme(handle, layer.Theme(options.Theme)),
		layer.HistogramOptionsSetShouldShowProbabilities(handle, options.ShouldShowProbabilities),
	)
	if err != nil {
		handle.Close()
		return nil, err
	}
	return handle, nil
}

// setFold sets the fold of the options of any drawing, unless it is left out.
func setFold[Options any](handle Options, fold int, set func(Options, int32) error) error {
	if fold == 0 {
		return nil
	}
	checked, err := convert[int32]("Fold", fold)
	if err != nil {
		return err
	}
	return set(handle, checked)
}

// setSize sets the width or the scale of the options of any drawing, unless it is left out.
func setSize[Options any](handle Options, size float64, set func(Options, float64) error) error {
	if size == 0 {
		return nil
	}
	return set(handle, size)
}
