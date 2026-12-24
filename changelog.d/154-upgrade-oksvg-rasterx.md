### Changed
- Upgraded `github.com/srwiley/oksvg` (`be6e8873101c` → `de4b483dcb48`) and `github.com/srwiley/rasterx` (`2ab79fcdd4ef` → `78f2104be592`) for faster bounding-box rasterization in `ScannerGV`, native anisotropic stroke transforms, compact/repeated arc parsing, SVG spec stroke defaults, and `<stop style="...">` support, and removed the redundant `pkg/inksvg` workarounds (`transformScanner`/`drawPathTransformed`, `DesugarPathArcs`, `normalizeStopAttrs`, and default `stroke-linejoin="miter"` injection) (#154).

### Fixed
- Prevented double-scaling of stroke widths on anisotropic transformed paths (including `<filter>` drop shadows) when rendering at non-1× viewBox scales (#154).
