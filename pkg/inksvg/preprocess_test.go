package inksvg

import (
	"strings"
	"testing"
)

func TestPreprocess_DisplayNonePruning(t *testing.T) {
	rawSVG := `<svg width="100" height="100">
  <rect id="visible" x="0" y="0" width="100" height="100" fill="blue" />
  <circle id="hidden-attr" cx="50" cy="50" r="20" fill="red" display="none" />
  <rect id="hidden-style" x="10" y="10" width="20" height="20" fill="green" style="display:none" />
  <g id="hidden-group" style="display: none">
    <path id="child-in-hidden-group" d="M 0 0 L 10 10" stroke="yellow" />
  </g>
</svg>`

	preprocessed, err := PreprocessSVG([]byte(rawSVG))
	if err != nil {
		t.Fatalf("PreprocessSVG failed: %v", err)
	}

	res := string(preprocessed)
	if !strings.Contains(res, `id="visible"`) {
		t.Errorf("expected visible element to remain in SVG")
	}
	if strings.Contains(res, "hidden-attr") || strings.Contains(res, "hidden-style") ||
		strings.Contains(res, "hidden-group") || strings.Contains(res, "child-in-hidden-group") {
		t.Errorf("expected all display=none elements and children to be pruned, got:\n%s", res)
	}
}

func TestExpandUseElements_BasicAndChained(t *testing.T) {
	rawSVG := `<svg width="100" height="100">
  <defs>
    <circle id="dot" cx="10" cy="10" r="5" fill="red" />
    <g id="two_dots">
      <use href="#dot" x="5" y="5" />
      <use href="#dot" x="20" y="20" />
    </g>
  </defs>
  <use href="#two_dots" transform="scale(2)" />
</svg>`

	preprocessed, err := PreprocessSVG([]byte(rawSVG))
	if err != nil {
		t.Fatalf("PreprocessSVG failed: %v", err)
	}

	result := string(preprocessed)

	// No <use> elements should remain in the rendered tree
	if strings.Contains(result, "<use") {
		t.Errorf("expected all <use> tags to be expanded, found in result:\n%s", result)
	}

	// Should contain the cloned circles
	if !strings.Contains(result, `cx="10"`) || !strings.Contains(result, `fill="red"`) {
		t.Errorf("expected cloned circle attributes in result:\n%s", result)
	}

	// Should contain matrix transformation from scale(2)
	if !strings.Contains(result, `matrix(2.000000 0.000000 0.000000 2.000000`) {
		t.Errorf("expected scale(2) matrix in result:\n%s", result)
	}
}

func TestExpandUseElements_MissingReference(t *testing.T) {
	rawSVG := `<svg width="100" height="100">
  <use href="#nonexistent" x="10" y="10" />
</svg>`

	preprocessed, err := PreprocessSVG([]byte(rawSVG))
	if err != nil {
		t.Fatalf("PreprocessSVG failed: %v", err)
	}

	result := string(preprocessed)
	// Missing references should safely fall through without crashing
	if !strings.Contains(result, "nonexistent") {
		t.Errorf("expected non-existent reference to be preserved gracefully:\n%s", result)
	}
}

func TestGradientStopInliningAndTransform(t *testing.T) {
	rawSVG := `<svg width="128" height="128" viewBox="0 0 128 128" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
  <defs>
    <linearGradient id="palette">
      <stop offset="0%" stop-color="#3b82f6" />
      <stop offset="100%" stop-color="#ef4444" />
    </linearGradient>
    <linearGradient id="linGrad" xlink:href="#palette" x1="16" y1="36" x2="112" y2="36" gradientUnits="userSpaceOnUse" gradientTransform="rotate(15 64 36)" />
    <radialGradient id="radGrad" href="#palette" cx="64" cy="92" r="28" gradientUnits="userSpaceOnUse" />
  </defs>
  <rect x="16" y="16" width="96" height="40" fill="url(#linGrad)" />
  <circle cx="64" cy="92" r="28" fill="url(#radGrad)" />
</svg>`

	preprocessed, err := PreprocessSVG([]byte(rawSVG))
	if err != nil {
		t.Fatalf("PreprocessSVG failed: %v", err)
	}

	result := string(preprocessed)

	// linGrad should have stops inlined and href stripped
	if !strings.Contains(result, `id="linGrad"`) {
		t.Errorf("expected linGrad in result:\n%s", result)
	}
	if strings.Contains(result, `href="#palette"`) {
		t.Errorf("expected href to be stripped from inlined gradients:\n%s", result)
	}
	// Verify gradientTransform was normalized to matrix(...)
	if !strings.Contains(result, `gradientTransform="matrix(`) {
		t.Errorf("expected normalized matrix(...) gradientTransform in result:\n%s", result)
	}
	// Verify stop elements are present inside linGrad
	linGradPos := strings.Index(result, `id="linGrad"`)
	if linGradPos == -1 {
		t.Fatalf("linGrad not found in result")
	}
	subAfterLinGrad := result[linGradPos:]
	before, _, ok := strings.Cut(subAfterLinGrad, `</linearGradient>`)
	if !ok {
		t.Fatalf("end of linGrad not found in result")
	}
	linGradBody := before
	if !strings.Contains(linGradBody, `<stop`) || !strings.Contains(linGradBody, `#3b82f6`) {
		t.Errorf("expected inlined stops inside linGrad, got:\n%s", linGradBody)
	}
}

func TestRenderRepeatedAndCompactArcs(t *testing.T) {
	tests := []struct {
		name string
		d    string
	}{
		{
			name: "implicit repeated relative arcs",
			d:    "M 10 50 a 20 20 0 0 1 40 0 20 20 0 0 1 40 0",
		},
		{
			name: "implicit repeated absolute arcs",
			d:    "M 10 50 A 20 20 0 0 1 50 50 20 20 0 0 1 90 50",
		},
		{
			name: "compact arc flags without spaces",
			d:    "M 10 50 a 20 20 0 01 40 0 20 20 0 01 40 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rawSVG := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">
  <path d="` + tt.d + `" fill="none" stroke="#000000" stroke-width="6"/>
</svg>`
			preprocessed, err := PreprocessSVG([]byte(rawSVG))
			if err != nil {
				t.Fatalf("PreprocessSVG failed: %v", err)
			}
			img, err := RenderSVGToRGBA(preprocessed, 100, 100)
			if err != nil {
				t.Fatalf("RenderSVGToRGBA failed: %v", err)
			}
			// First arc peaks at (30, 30); second arc peaks at (70, 30).
			if _, _, _, a1 := img.At(30, 30).RGBA(); a1 == 0 {
				t.Errorf("expected first arc peak (30,30) to be inked for %q", tt.d)
			}
			if _, _, _, a2 := img.At(70, 30).RGBA(); a2 == 0 {
				t.Errorf("expected second arc peak (70,30) to be inked for %q", tt.d)
			}
		})
	}
}

func TestRenderDefaultStrokeLinejoinMiter(t *testing.T) {
	svgDefault := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">
  <path d="M 20,80 L 20,20 L 80,20" fill="none" stroke="#000000" stroke-width="20"/>
</svg>`
	svgBevel := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">
  <path d="M 20,80 L 20,20 L 80,20" fill="none" stroke="#000000" stroke-width="20" stroke-linejoin="bevel"/>
</svg>`

	prepDefault, err := PreprocessSVG([]byte(svgDefault))
	if err != nil {
		t.Fatalf("PreprocessSVG default failed: %v", err)
	}
	imgDefault, err := RenderSVGToRGBA(prepDefault, 100, 100)
	if err != nil {
		t.Fatalf("RenderSVGToRGBA default failed: %v", err)
	}
	if _, _, _, a := imgDefault.At(12, 12).RGBA(); a == 0 {
		t.Errorf("expected default stroke-linejoin to render miter corner at (12,12), got alpha=0")
	}

	prepBevel, err := PreprocessSVG([]byte(svgBevel))
	if err != nil {
		t.Fatalf("PreprocessSVG bevel failed: %v", err)
	}
	imgBevel, err := RenderSVGToRGBA(prepBevel, 100, 100)
	if err != nil {
		t.Fatalf("RenderSVGToRGBA bevel failed: %v", err)
	}
	if _, _, _, a := imgBevel.At(12, 12).RGBA(); a != 0 {
		t.Errorf("expected bevel stroke-linejoin to leave (12,12) transparent, got alpha=%d", a)
	}
}

func TestRenderGradientStopInlineStyle(t *testing.T) {
	rawSVG := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">
  <defs>
    <linearGradient id="g" x1="0%" y1="0%" x2="100%" y2="0%">
      <stop offset="0%" style="stop-color:#ff0000;stop-opacity:1"/>
      <stop offset="100%" style="stop-color:#0000ff;stop-opacity:1"/>
    </linearGradient>
  </defs>
  <rect x="0" y="0" width="100" height="100" fill="url(#g)"/>
</svg>`

	preprocessed, err := PreprocessSVG([]byte(rawSVG))
	if err != nil {
		t.Fatalf("PreprocessSVG failed: %v", err)
	}
	img, err := RenderSVGToRGBA(preprocessed, 100, 100)
	if err != nil {
		t.Fatalf("RenderSVGToRGBA failed: %v", err)
	}

	lr, _, lb, la := img.At(5, 50).RGBA()
	if la == 0 || lr>>8 <= 200 || lb>>8 >= 50 {
		t.Errorf("expected red on left side (5,50), got RGBA=(%d, _, %d, %d)", lr>>8, lb>>8, la>>8)
	}
	rr, _, rb, ra := img.At(95, 50).RGBA()
	if ra == 0 || rb>>8 <= 200 || rr>>8 >= 50 {
		t.Errorf("expected blue on right side (95,50), got RGBA=(%d, _, %d, %d)", rr>>8, rb>>8, ra>>8)
	}
}

func TestPreprocess_GroupPaintOrderInheritance(t *testing.T) {
	rawSVG := `<svg width="128" height="128">
  <g id="parent" style="paint-order: stroke fill markers; fill: #22c55e; stroke: #0f172a; stroke-width: 16; stroke-linecap: round; stroke-linejoin: round">
    <path id="child1" style="stroke: #3b82f6" d="M 24 24 H 104 V 104 H 24 Z" />
  </g>
</svg>`

	preprocessed, err := PreprocessSVG([]byte(rawSVG))
	if err != nil {
		t.Fatalf("PreprocessSVG failed: %v", err)
	}

	res := string(preprocessed)
	if !strings.Contains(res, `id="child1_stroke"`) {
		t.Fatalf("expected child1 to be desugared with child1_stroke, got:\n%s", res)
	}
	if !strings.Contains(res, `id="child1"`) {
		t.Fatalf("expected child1 fill element, got:\n%s", res)
	}
	if !strings.Contains(res, "stroke:#3b82f6") {
		t.Errorf("expected child stroke override #3b82f6 on stroke element")
	}
	if !strings.Contains(res, "fill:#22c55e") {
		t.Errorf("expected inherited fill #22c55e on fill element")
	}
	if !strings.Contains(res, "stroke-width:16") {
		t.Errorf("expected inherited stroke-width 16 on stroke element")
	}
}

func TestExtractDocumentMetadata_Guards(t *testing.T) {
	// SVG without <use> and without userSpaceOnUse gradients
	plainSVG := []byte(`<svg width="100" height="100">
		<g id="g1"><rect id="r1" x="10" y="10" width="80" height="80" fill="red" /></g>
	</svg>`)

	meta := extractDocumentMetadata(plainSVG)
	if len(meta.ElementsByID) != 0 {
		t.Errorf("expected 0 ElementsByID recorded when SVG contains no <use>, got %d", len(meta.ElementsByID))
	}
	if len(meta.SpecializedLookup) != 0 {
		t.Errorf("expected 0 SpecializedLookup entries when SVG contains no userSpaceOnUse gradients, got %d", len(meta.SpecializedLookup))
	}

	// SVG with <use>
	useSVG := []byte(`<svg width="100" height="100">
		<defs><rect id="r1" width="10" height="10" /></defs>
		<use href="#r1" />
	</svg>`)
	metaUse := extractDocumentMetadata(useSVG)
	if len(metaUse.ElementsByID) == 0 {
		t.Errorf("expected ElementsByID to record elements when <use> is present")
	}
}

