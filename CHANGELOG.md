# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.7.2] - 2026-12-24

### Changed
- **Upgraded SVG Rasterization Engine (`oksvg` & `rasterx`)**: Upgraded `github.com/srwiley/oksvg` (`be6e8873101c` → `de4b483dcb48`) and `github.com/srwiley/rasterx` (`2ab79fcdd4ef` → `78f2104be592`) for faster bounding-box rasterization in `ScannerGV`, native anisotropic stroke transforms, repeated/compact arc parsing, SVG-spec stroke defaults (`stroke-linejoin="miter"`, `stroke-width=1`, `stroke-miterlimit=4`), and inline `<stop style="...">` support, removing redundant `pkg/inksvg` workarounds ([#154](https://github.com/mrpoundsign/InkAnim/issues/154)).

### Fixed
- **Anisotropic Stroke & Drop Shadow Width Scaling**: Prevented double-scaling of stroke widths on anisotropic transformed paths (including `<filter>` drop shadows) when rendering at non-1× viewBox scales ([#154](https://github.com/mrpoundsign/InkAnim/issues/154)).

## [0.7.1] - 2026-11-24

### Added
- **Timeline Action Drag Reordering & Cross-Object Transfer**:
  - Dragging an action clip vertically within a multi-action track reorders it live across sub-rows while preserving horizontal time adjustments (`StartSec`/`EndSec`) and Undo/Redo support.
  - Dragging an action clip vertically onto another Stage Object's track displays a live drop-target highlight, ghost clip preview, and insertion line, transferring the action on drop and re-anchoring any `Move`/`Push` path coordinates to the target object's center.
- **Scrollable & Zoomable Main Canvas with Inkscape Controls**:
  - Wrapped the Studio preview stage in a scrollable viewport with zoom presets (`Fit`, `50%`–`300%`, `-`/`+` buttons) and automatic stage expansion when splines or object bounds extend outside the viewable area.
  - Added Inkscape-style **`Ctrl + Mouse Wheel`** cursor-anchored custom zooming (`25%`–`800%`) and **`Middle Mouse Drag`** canvas panning.

## [0.7.0] - 2026-11-15

### Added
- **2D Arcade Physics Engine (`Push`, `Gravity`, and `Solid` Surface Colliders)**:
  - Added a deterministic **120 Hz fixed-timestep pre-baked physics solver** (`PrecomputePhysics`) in `pkg/inksvg` that integrates trajectories in continuous seconds (`0.0s .. TotalDurationSec`), keeping bounce heights and collision timing 100% FPS-independent across 10 FPS to 60 FPS presets ([#150](https://github.com/mrpoundsign/InkAnim/issues/150)).
  - Added `Push` (impulse kick or continuous thruster force vector), `Gravity` (scaled downward or custom-angled pull), and `Preset: Drop & Bounce` timeline actions, complete with interactive on-canvas force vector gizmos with directional arrowheads ([#150](https://github.com/mrpoundsign/InkAnim/issues/150)).
  - Added **Solid Surface Colliders** (`IsSolid`, `Bounce`, `Friction`, `Global / All Layers`, `Invisible Collider / Hide in Render`) in Track Properties, supporting swept segment collision detection against SVG shapes (`<line>`, `<rect>`, `<circle>`, `<ellipse>`, `<polygon>`, `<polyline>`, `<path>`), moving kinematic platforms, and slope rolling (`Roll: true`) ([#150](https://github.com/mrpoundsign/InkAnim/issues/150)).

### Changed
- **Desktop Studio Layout & Viewport Defaults**:
  - Compacted Studio typography, padding, timeline track heights, transport bar, and Export Settings controls for cleaner `1200×800` and `1080p` layouts, and persisted window size and maximized state across sessions.
  - Disabled auto-play on project load and live preview re-renders, and defaulted `Scales` (`Chat Scale`) sidebar visibility to off until toggled.
- **Website, Docs & `.inka` Sample Bundles**:
  - Rewrote landing page and [documentation](https://mrpoundsign.com/InkAnim/docs/) around the v0.6.x `.inka` project-first Desktop Studio workflow, seconds-first timeline, and on-canvas gizmos.
  - Migrated `complex_motion`, `star_swirl`, and `pendulum` samples to downloadable `.zip` project bundles (`.inka` + clean `.svg`).
  - Added a Studio walkthrough video (`studio_walkthrough.mp4`) with branded intro card and CC0 background music, plus an updated `1920×1080` Studio screenshot (`inkanim_studio_preview.png`).

### Fixed
- **`.inka` Camera & Parallax Migration**: Fixed `MigrateDocumentIAMSToControlFile` and `ApplyControlFile` so root-level `CameraPath` / `camera` actions are preserved and applied when loading `.inka` projects.
- **Small-Viewport Motion Guide Scaling**: Scaled `inkanim_motion_guides` stroke widths, dash patterns, and endpoint dots proportionally for small SVG viewports (`maxDim < 180`).
- **Clean Chat Scale Thumbnails**: Stripped `Paths` motion-guide overlays from `Chat Scale` (`112`/`56`/`28px`) previews so they match exported GIFs.
- **New Project Gizmo Cleanup**: Cleared active canvas gizmos and motion paths when starting a `New Project`.

## [0.6.1] - 2026-11-13

### Added
- **Windows Guided Setup Installer** (`InkAnim_v0.6.1_windows_amd64_setup.exe`): Native setup wizard with custom install path, Start Menu/Desktop shortcuts, Windows Add/Remove Programs uninstaller, and an optional Starter Sample SVG (`pendulum.svg`) (#11).
- **SHA-256 Verified In-App Self-Updater**: Startup and Help → About update checks powered by `appinstaller` with cryptographic SHA-256 verification and one-click updates for both installed and portable builds.
- **Windows Executable Icons & Metadata**: Embedded InkAnim icon, GUI manifest, and version metadata on both `inkanim.exe` and `InkAnim-Setup.exe`.

### Packaging
- **macOS App Bundle**: `InkAnim.app` packaged cleanly inside `InkAnim_v0.6.1_darwin_all.zip`.

## [0.6.0] - 2026-11-13

### Added
- **Interactive Seconds & Frames Studio Timeline**:
  - Added a dedicated seconds-first animation timeline with optional frame readouts, interactive ruler scrubbing, hover timestamp indicators, and a 1:1 Inkscape Layer & Group track hierarchy ([#143](https://github.com/mrpoundsign/InkAnim/issues/143), [#144](https://github.com/mrpoundsign/InkAnim/issues/144)).
  - Added vertically stacked, draggable, and edge-resizable timeline bars for object display windows (`Start`/`End`) and simultaneous motion actions (`Move`, `Rot`, `Scale`, `Fade`, `Color`), with live-updating action editor modals and full Undo/Redo support for deleting Layers, Groups, and actions ([#143](https://github.com/mrpoundsign/InkAnim/issues/143), [#144](https://github.com/mrpoundsign/InkAnim/issues/144)).
- **On-Canvas Motion Spline, Placement & Pivot Gizmos**:
  - Added interactive canvas gizmos directly over the Studio preview viewport for dragging initial object stage placement, positioning custom rotation/scale pivot crosshairs, and bending `Move` trajectories into cubic Bézier curves via `Ctrl1`/`Ctrl2` tangent handles ([#144](https://github.com/mrpoundsign/InkAnim/issues/144)).
  - Added live **15-degree `Ctrl` angle snapping** when dragging motion path start, end, or intermediate waypoint anchors (supporting mid-drag `Ctrl` press/release toggling without curve-handle drift while keeping Bézier tangent handles freeform) ([#147](https://github.com/mrpoundsign/InkAnim/issues/147)).
- **Project-First `.inka` Workflow & Co-Located Linked SVGs**:
  - Promoted `.inka` files to first-class Studio projects (`New Project`, `Open Project...`, `Save Project`, `Add / Import SVG...`) capable of linking and compositing multiple external Inkscape SVGs co-located in the project directory with live multi-file watching and reload ([#142](https://github.com/mrpoundsign/InkAnim/issues/142), [#145](https://github.com/mrpoundsign/InkAnim/issues/145)).
  - Added automatic migration of legacy IAMS SVG motion directives into `.inka` timeline actions on import, with an optional prompt to keep or strip legacy IAMS labels/paths from the source SVG ([#145](https://github.com/mrpoundsign/InkAnim/issues/145)).

### Changed
- **Consolidated onto Native Desktop Studio & Static GitHub Pages**:
  - Streamlined InkAnim exclusively around the native cross-platform Desktop Studio (`Windows`, `macOS`, `Linux`) and the static documentation and sample showcase site hosted at `https://mrpoundsign.com/InkAnim/` ([#146](https://github.com/mrpoundsign/InkAnim/issues/146)).

### Removed
- **Legacy WebAssembly Demo, Headless CLI & Inkscape Extension**:
  - Removed the in-browser WebAssembly target, `inkanim-cli`, and the `inkanim-ext` Inkscape extension in favor of the standalone `.inka` Desktop Studio workflow ([#146](https://github.com/mrpoundsign/InkAnim/issues/146)).

---

## [0.5.0] - 2026-10-28

### Added
- **Manual GIF Duration & Continuous Keyframe Interpolation**:
  - IAMS frame directives (`f: 1-K`) now act as continuous keyframes (`KeyframePosition`, `BuildTimelineFrameSVGAt`), allowing authors to freely adjust total GIF duration (`Duration (s)`) and frame rate (`FPS`) while smoothly interpolating transforms, motion paths, opacity, colors, and gradient sweeps across the exact target frame count ([#138](https://github.com/mrpoundsign/InkAnim/issues/138)).
  - Added `-duration` flag to `inkanim-cli` for headless manual duration exports ([#138](https://github.com/mrpoundsign/InkAnim/issues/138)).
- **`.inka` Sidecar Project Control Files**:
  - Introduced human-readable JSON sidecar files (`<basename>.inka`) saved automatically alongside `<basename>.svg` on Save (`Ctrl+S` / `Save As...`) and GIF Export (`Ctrl+E`) to persist animation timing (`duration_sec`, `fps`, `ping_pong`, `loop`), crop boundary settings (`boundary_mode`, `page_index`), export presets/palette options, and viewport preferences across sessions ([#139](https://github.com/mrpoundsign/InkAnim/issues/139)).
  - Added bidirectional support for opening both `*.svg` and `*.inka` files via `File -> Open` (`Ctrl+O`), CLI arguments, and drag-and-drop, automatically restoring saved project settings ([#139](https://github.com/mrpoundsign/InkAnim/issues/139)).
- **Expanded Unit Test Coverage**:
  - Added comprehensive unit test suites across `pkg/inksvg`, `internal/app`, `internal/ui`, and `cmd/inkanim-cli` ([#137](https://github.com/mrpoundsign/InkAnim/issues/137)).

### Changed
- **Streamlined 2-Tab Sidebar & Redesigned Center Preview**:
  - Consolidated the left sidebar into 2 tabs (**Layers & Motion** and **Export**) by moving **Crop Boundary** (`Drawing` / `Page`) controls into the **Export** tab and removing the redundant **Frames** tab ([#138](https://github.com/mrpoundsign/InkAnim/issues/138)).
  - Redesigned the **Center Preview** panel with a compact top viewport bar (`BG`, `Guides`, `Paths`, `Scales`), always-on WYSIWYG color quantization preview, a zero-wiggle frame/keyframe readout directly beneath the canvas, and stacked transport + Duration/FPS controls ([#138](https://github.com/mrpoundsign/InkAnim/issues/138)).
- **Performance & Memory Optimizations**:
  - Eliminated regex compilation inside hot loops, redundant XML re-parsing passes, and `float64` per-pixel alpha blending overhead across the rendering pipeline ([#135](https://github.com/mrpoundsign/InkAnim/issues/135)).
  - Removed obsolete and dead code paths across `pkg/inksvg` and `internal/app` ([#134](https://github.com/mrpoundsign/InkAnim/issues/134)).

### Fixed
- **Concurrency, Security & Resource Hardening**:
  - Resolved concurrency data races, XML attribute escaping/injection edge cases, image dimension bounds checks, and resource leaks ([#136](https://github.com/mrpoundsign/InkAnim/issues/136)).

---

## [0.5.0-beta4] - 2026-10-21

### Added
- **Smooth Quadratic Bézier Motion Path Trajectories**:
  - Added full support for SVG `T` and `t` (smooth quadratic Bézier curve) commands along animated guide motion paths ([#129](https://github.com/mrpoundsign/InkAnim/issues/129)).
- **Windows GUI Subsystem Integration**:
  - Configured native Windows desktop builds with the GUI subsystem (`-H=windowsgui -extldflags=-Wl,--subsystem,windows`), eliminating the console/PowerShell window popup when launching `inkanim.exe` directly from File Explorer or desktop shortcuts ([#130](https://github.com/mrpoundsign/InkAnim/issues/130)).

### Changed
- **Non-Blocking Live Motion Parameter Editing**:
  - Offloaded SVG document parsing, frame generation, and timeline rasterization to a debounced background worker during live motion parameter edits, eliminating UI thread freezes and hitching when dragging sliders or typing in the inspector panel ([#126](https://github.com/mrpoundsign/InkAnim/issues/126)).
  - Instantaneous element selection in the *Layers & Motion* object tree by reusing pre-parsed document frame counts rather than synchronously reparsing the SVG on the UI thread ([#126](https://github.com/mrpoundsign/InkAnim/issues/126)).
- **Unified Export Dimension Resolution**:
  - Centralized export dimension and boundary calculation between the desktop Studio, WebAssembly demo, and headless CLI (`inkanim-cli`) ([#130](https://github.com/mrpoundsign/InkAnim/issues/130)).

### Fixed
- **Motion Directive Parameter Defaults**:
  - Corrected invalid default parameter strings for newly added `Color` directives in the motion editor, defaulting to target `fill` with valid color definitions ([#132](https://github.com/mrpoundsign/InkAnim/issues/132)).
- **Smooth Cubic Bézier Reflection Trajectories**:
  - Fixed a motion path parsing bug where consecutive `S` and `s` (smooth cubic Bézier) commands treated preceding smooth curves as non-Bézier, preventing trajectory distortion along complex motion paths ([#129](https://github.com/mrpoundsign/InkAnim/issues/129)).
- **CLI Twitch Compatibility Auto-Upscale**:
  - Fixed headless CLI (`inkanim-cli`) `--check-twitch` validation to evaluate against final resolved export dimensions (including automatic square padding and Twitch upscaling), ensuring consistent validation between CLI and GUI ([#130](https://github.com/mrpoundsign/InkAnim/issues/130)).
- **High-Performance SVG Rasterization & Fast-Path Passes**:
  - Eliminated redundant XML decoding passes across every frame during rendering for documents without `<image>`, `<clipPath>`, or `<filter>` definitions ([#124](https://github.com/mrpoundsign/InkAnim/issues/124)).
  - Removed full SVG document re-parsing when generating clip-path masks, reusing existing viewBox dimensions directly ([#124](https://github.com/mrpoundsign/InkAnim/issues/124)).
  - Optimized drop shadow rasterization using direct pixel slice operations and integer alpha arithmetic, eliminating per-pixel interface boxing allocations ([#127](https://github.com/mrpoundsign/InkAnim/issues/127)).
  - Accelerated IAMS directive parsing and legacy migration with precompiled static regular expressions and fast string guards ([#128](https://github.com/mrpoundsign/InkAnim/issues/128)).
  - Guarded `<use>` element resolution and `userSpaceOnUse` gradient scaling with fast byte checks ([#125](https://github.com/mrpoundsign/InkAnim/issues/125)).
- **Resource Cleanup & Concurrency**:
  - Fixed filesystem watcher lifecycle management on window exit and released WebAssembly `FileReader` callback closures on file uploads ([#131](https://github.com/mrpoundsign/InkAnim/issues/131)).
  - Eliminated shared state data races during parallel frame rendering via isolated document cloning ([#131](https://github.com/mrpoundsign/InkAnim/issues/131)).

---

## [0.5.0-beta3] - 2026-10-13

### Added
- **Unified Studio & Extension Motion Editor**:
  - Full feature parity across the standalone desktop Studio, in-browser WebAssembly demo, and the native Inkscape Extension with a shared 3-tab sidebar: *Layers & Motion*, *Frames*, and *Export* ([#120](https://github.com/mrpoundsign/InkAnim/issues/120)).
  - Authors can now inspect layer hierarchies, add and edit motion directives, apply one-click motion presets, and delete elements directly within the standalone Studio without opening the Inkscape extension modal ([#120](https://github.com/mrpoundsign/InkAnim/issues/120)).
  - Direct SVG saving (`Ctrl+S`) and *Save SVG As...* (`Ctrl+Shift+S`) in the desktop Studio, saving motion edits directly to disk; WebAssembly builds trigger instant browser file downloads via Blob bridges ([#120](https://github.com/mrpoundsign/InkAnim/issues/120)).
- **Desktop Application Menus & Keyboard Shortcuts**:
  - Dedicated desktop `File` menu: *Open SVG...* (`Ctrl+O`), *Reload SVG* (`Ctrl+R`), *Save SVG* (`Ctrl+S`), *Save SVG As...* (`Ctrl+Shift+S`), and *Export GIF...* (`Ctrl+E`) ([#120](https://github.com/mrpoundsign/InkAnim/issues/120)).
  - Dedicated desktop `Edit` menu: *Undo* (`Ctrl+Z`), *Redo* (`Ctrl+Y`), *Copy Directive* (`Ctrl+C`), *Paste Directive* (`Ctrl+V`), and *Delete Directive* (`Del`) ([#120](https://github.com/mrpoundsign/InkAnim/issues/120)).
  - Streamlined top toolbar replacing the redundant "Open SVG" button with an active file label and application version badge ([#120](https://github.com/mrpoundsign/InkAnim/issues/120)).
- **True-Speed Playback & Wall-Clock Synchronization**:
  - Re-engineered animation playback engine driven by real-world wall-clock timestamps rather than fixed frame sleep intervals, ensuring animations play at their true intended tempo even during complex scenes ([#119](https://github.com/mrpoundsign/InkAnim/issues/119)).
  - Intelligent real-time frame skipping maintains animation synchronization under heavy system load, guaranteeing preview timing matches final exported GIFs ([#119](https://github.com/mrpoundsign/InkAnim/issues/119)).
  - Non-looping animations now stop at the exact SVG timeline duration on the final frame ([#119](https://github.com/mrpoundsign/InkAnim/issues/119)).
  - Non-intrusive Low FPS warning indicator alerts users whenever display hardware cannot keep up with target playback speeds ([#118](https://github.com/mrpoundsign/InkAnim/issues/118)).
- **Responsive In-Browser GIF Export**:
  - Dedicated Web Worker pool offloads GIF color quantization and Bayer dithering to background threads in WebAssembly, preventing UI freezes and browser tab hitching during export.

### Changed
- **Layers & Motion Tree Visual Highlights**:
  - Highlights elements with active motion directives in bold **Electric Sky Blue** for rapid scanning in complex document trees.
  - Displays elements with unsaved edits in italic **Amber** so modified nodes are immediately identifiable before saving.
- **Streamlined Playback Speed Controls**:
  - Standardized speed multiplier presets to 0.25x, 0.5x, 1x (normal speed), 2x, and 4x for rapid slow-motion inspection and quick previewing ([#118](https://github.com/mrpoundsign/InkAnim/issues/118)).
- **Ordered Bayer 8×8 Dithering Clarity**:
  - Updated user interface references and documentation to accurately describe the deterministic Bayer 8×8 ordered dithering pipeline used during GIF export ([#117](https://github.com/mrpoundsign/InkAnim/issues/117)).

### Fixed
- **Accurate Document Change Tracking**:
  - Fixed an issue where selecting or inspecting an element with motion directives in the document tree falsely marked the file as modified and triggered unnecessary canvas re-renders ([#121](https://github.com/mrpoundsign/InkAnim/issues/121)).
- **Clean Object Tree Identification for Unnamed Shapes**:
  - Resolved colliding and duplicate tree entries for SVGs containing shapes or elements without explicit `id` attributes by assigning unique, readable identifiers ([#120](https://github.com/mrpoundsign/InkAnim/issues/120)).
- **Faster GIF Compilation & Color Quantization**:
  - Substantially reduced GIF export wait times by optimizing color table generation and histogram construction, speeding up compilation across large animations with many frames ([#116](https://github.com/mrpoundsign/InkAnim/issues/116)).
- **Smooth GPU-Accelerated Animation Preview**:
  - Asynchronously generates preview frames with a smooth visual progress overlay, eliminating startup UI freezes when loading complex animations ([#113](https://github.com/mrpoundsign/InkAnim/issues/113)).
  - Decoded animation frames remain resident on the GPU to eliminate per-tick texture upload overhead, delivering smooth, stutter-free playback ([#114](https://github.com/mrpoundsign/InkAnim/issues/114)).
- **Chat Scale Preview Layout**:
  - Fixed an issue where long Twitch status labels caused the right export panel to expand horizontally and crowd the animation canvas.
- **WebAssembly Frame Loading & Native Browser Acceleration**:
  - Resolved an XML serialization issue in generated timeline frames that previously caused web browser rasterization failures and triggered slow fallback rendering in WebAssembly ([#112](https://github.com/mrpoundsign/InkAnim/issues/112)).

---

## [0.5.0-beta2] - 2026-10-08

### Added
- **Startup Version Checking**:
  - Automatically queries the GitHub Releases API on startup to notify users when a new version of InkAnim is available ([#109](https://github.com/mrpoundsign/InkAnim/issues/109)).
  - Includes a "Remind Me Later" (24-hour snooze) and "Skip This Version" functionality directly in the update modal ([#109](https://github.com/mrpoundsign/InkAnim/issues/109)).
  - Seamlessly integrated into both the native desktop Studio and the Inkscape Extension UI ([#109](https://github.com/mrpoundsign/InkAnim/issues/109)).
- **Undo and Redo in Motion Editor**:
  - Full bidirectional undo and redo history for all motion edits, including adding and deleting motion directives, adjusting timing and playback properties, applying motion presets, and renaming object label prefixes ([#103](https://github.com/mrpoundsign/InkAnim/issues/103)).
  - Dedicated Undo and Redo toolbar icon buttons placed directly above the document object tree in the Layers & Motion panel ([#103](https://github.com/mrpoundsign/InkAnim/issues/103)).
  - Standard keyboard shortcuts (`Ctrl+Z` for undo, `Ctrl+Shift+Z` or `Ctrl+Y` for redo) ([#103](https://github.com/mrpoundsign/InkAnim/issues/103)).
  - Smooth text and numeric editing with real-time live preview updates, coalescing input sequences into clean single undo steps upon pressing Enter or changing field focus ([#103](https://github.com/mrpoundsign/InkAnim/issues/103)).
  - Status bar feedback displaying the specific action that was undone or redone, and automatic clean state restoration when all changes are undone back to the initial document ([#103](https://github.com/mrpoundsign/InkAnim/issues/103)).
- **Element Deletion in Motion Editor**:
  - Ability to delete drawing elements, shapes, and motion anchors directly from the Motion Editor inspector or by pressing the `Delete` key ([#102](https://github.com/mrpoundsign/InkAnim/issues/102)).
  - Groups and layers can be safely deleted once emptied, with protective validation preventing accidental deletion of non-empty groups or elements containing definitions ([#102](https://github.com/mrpoundsign/InkAnim/issues/102)).
  - Clean XML byte-splicing that preserves surrounding SVG formatting, line endings, and comments without re-serializing untouched document content ([#102](https://github.com/mrpoundsign/InkAnim/issues/102)).
  - Fully integrated with Undo and Redo (`Ctrl+Z` / `Ctrl+Y`), instantly restoring deleted elements and their animations ([#102](https://github.com/mrpoundsign/InkAnim/issues/102)).
- **Copy and Paste Motion Directives in Motion Editor**:
  - Copy all motion directives from the selected element or copy individual directive cards directly to the system clipboard ([#104](https://github.com/mrpoundsign/InkAnim/issues/104)).
  - Paste motion directives onto another element, appending directives to animated shapes or automatically generating centered motion anchors for groups and un-animated drawing elements ([#104](https://github.com/mrpoundsign/InkAnim/issues/104)).
  - Intelligent object pivot recreation: when copying directives referencing an object pivot, a matching pivot object is automatically created at the measured location within the target's group, keeping motion decoupled across layers ([#104](https://github.com/mrpoundsign/InkAnim/issues/104)).
  - Standard plaintext IAMS clipboard format allowing easy sharing and manual editing outside the application ([#104](https://github.com/mrpoundsign/InkAnim/issues/104)).
  - Edit menu items and standard keyboard shortcuts (`Ctrl+C` / `Ctrl+V`), respecting focused text fields without interfering with text input ([#104](https://github.com/mrpoundsign/InkAnim/issues/104)).
  - Fully integrated with Undo and Redo (`Ctrl+Z` / `Ctrl+Y`), rolling back pasted directives and auto-created pivots in a single step ([#104](https://github.com/mrpoundsign/InkAnim/issues/104)).

### Changed
- **Animation Frame Model Nomenclature**:
  - Renamed `pkg/inksvg.Layer` to `pkg/inksvg.Frame` and `SVGDocument.Layers` to `SVGDocument.Frames` to clearly distinguish synthetic animation timeline frames from Inkscape SVG layers ([#105](https://github.com/mrpoundsign/InkAnim/issues/105)).
  - Added `SVGDocument.FrameCount()` helper method for clean, direct frame count reads ([#105](https://github.com/mrpoundsign/InkAnim/issues/105)).
  - Renamed `Session.Layers` to `Session.Frames`, `ToggleLayerActive` to `ToggleFrameActive`, and `MoveLayer` to `MoveFrame` in `internal/app` ([#105](https://github.com/mrpoundsign/InkAnim/issues/105)).
  - Updated user-facing UI messages in native GUI and WebAssembly builds to report frame counts rather than layers ([#105](https://github.com/mrpoundsign/InkAnim/issues/105)).

### Fixed
- **Motion Editor Close Confirmation & Change Tracking**:
  - Fixed an issue where closing the Motion Editor after applying presets (such as auto-generated group anchors) closed without prompting, losing changes in Inkscape ([#101](https://github.com/mrpoundsign/InkAnim/issues/101)).
  - Ensured documents open in a clean state on launch without false-positive change prompts when closing unedited files ([#101](https://github.com/mrpoundsign/InkAnim/issues/101)).
  - Added change history tracking to document inspector actions in the status bar ([#101](https://github.com/mrpoundsign/InkAnim/issues/101), [#103](https://github.com/mrpoundsign/InkAnim/issues/103)).
- **Windows System Fonts with 8.3 Short Filenames**:
  - Resolved an issue where standard Windows fonts using historical 8.3 short filenames (e.g. `FRAHV.TTF` for Franklin Gothic Heavy, `GOTHIC.TTF` for Century Gothic, `GARA.TTF` for Garamond) failed to resolve and silently fell back to DejaVu Sans ([#78](https://github.com/mrpoundsign/InkAnim/issues/78)).
  - Implemented fast native Windows font registry scanning to map typographic names to disk files without disk I/O overhead ([#78](https://github.com/mrpoundsign/InkAnim/issues/78)).
  - Added cross-platform SFNT name table extraction fallback discovering `NameIDFamily`, `NameIDTypographicFamily`, and `NameIDFull` from binary font headers for non-registry and custom font locations ([#78](https://github.com/mrpoundsign/InkAnim/issues/78)).
- **Scaled and Transformed Motion Paths**:
  - Fixed an issue where motion paths (such as spirals or splines) scaled, rotated, or transformed in Inkscape caused animated objects to follow the original unscaled trajectory instead of the visible shape ([#106](https://github.com/mrpoundsign/InkAnim/issues/106)).
  - Motion trajectory preview guides and travel distances now accurately reflect scaled and transformed guide paths ([#106](https://github.com/mrpoundsign/InkAnim/issues/106)).
- **Clean Document Preservation on Extension Exit**:
  - Ensured that opening the Motion Editor and clicking "Apply Changes" or closing without making modifications does not falsely mark the Inkscape document as modified ([#107](https://github.com/mrpoundsign/InkAnim/issues/107)).
- **Motion Editor Split Pane Stability & Inspector Layout**:
  - Fixed an issue where adding or pasting multiple motion directives onto an element caused the inspector pane to expand horizontally and collapse the Objects tree into a narrow sliver ([#108](https://github.com/mrpoundsign/InkAnim/issues/108)).
  - Removed redundant unwrapped debug label at the bottom of the inspector in favor of the per-card IAMS previews, tree hierarchy, and status bar ([#108](https://github.com/mrpoundsign/InkAnim/issues/108)).
  - Flattened redundant nested scroll containers in the sidebar for smoother, more stable pane navigation ([#108](https://github.com/mrpoundsign/InkAnim/issues/108)).

## [0.5.0-beta] - 2026-10-07

### Added
- **Inkscape Motion Studio Extension (`inkanim-ext`)**:
  - Native Inkscape extension launching an interactive desktop Motion Studio directly from Inkscape menus (`Extensions -> InkAnim -> Motion Editor`) ([#98](https://github.com/mrpoundsign/InkAnim/issues/98)).
  - Full-height tabbed studio layout on the left featuring dedicated **Layers & Motion**, **Frames**, and **Export** tabs alongside uninterrupted live animation preview.
  - Interactive SVG document tree inspecting layers, groups, paths, and shapes with real-time IAMS directive badges (`✦`) and instant node selection.
  - Dedicated parameter inspector widgets for timing (start/end frame ranges, "All Frames" toggle), playback (easing curves, repeat, ping-pong, reverse), and type-specific motion parameters (Rot degrees/direction/pivot, Scale, Move orient/pivot, Fade, Color, Dist, Depth).
  - Built-in Motion Preset Library offering one-click animation templates (Spin 360°, Gentle Bob, Pulse/Throb, Pop-In, Slide In/Out, Fade In/Out, Camera Push/Pull, Color Cycle).
  - Spatial ping-pong for translation trajectories, automatic anchor detection for grouped paths (`d=""`), and tangent calculation fallback at spline endpoints.
  - Integrated animated GIF export and frame duration overrides directly within Inkscape without external tools.
- **Clamp-and-Hold Pose Preservation**: Objects automatically hold their final evaluated transform state after a motion sequence concludes instead of snapping back to their base document pose ([#98](https://github.com/mrpoundsign/InkAnim/issues/98)).

### Changed
- **IAMS Motion Syntax Modernization**:
  - Standardized rotation directives on `deg` syntax, introducing automated migration on SVG load for legacy `angle` and `from/to` parameters ([#98](https://github.com/mrpoundsign/InkAnim/issues/98)).
  - Added automated migration of legacy `Motion` syntax to `Move` ([#98](https://github.com/mrpoundsign/InkAnim/issues/98)).
- **UI Typography & Playback Control Polish**:
  - Proportional typography scaling across the Studio theme (75% text, headings, captions, and inline icons) for a compact desktop layout.
  - Elevated button background contrast to Slate-800 (`#1E293B`) for crisp definition against Obsidian Slate (`#0A0A0C`).
  - Added vector media icons and explicit labels across playback controls (`Step Back`, `Step Forward`, `Play`, `Pause`).

## [0.4.0] - 2026-10-06

### Added
- **New Vector Studio Icon**: Updated `assets/icon.svg`, high-resolution raster `assets/icon.png`, and web landing icons with a modern, production-grade vector glyph.
- **Obsidian Slate & Electric Sky Blue Theme**: Replaced purple accents across the native Fyne GUI and web demo with the Obsidian Slate and Electric Sky Blue (`#38BDF8`) studio palette.
- **Right-Docked Chat-Scale Inspector**: Re-architected the Twitch & Discord scale preview dock to dock cleanly on the right of the animation canvas with square preview swatches across 112px, 56px, and 28px on Twitch Dark and Twitch Light cards, expanding vertical canvas space.
- **Cache-Control for Local Development**: Configured `Cache-Control: must-revalidate, max-age=0` in `cmd/wasm-serve` to ensure reliable `If-Modified-Since` revalidation without stale WebAssembly caching.

### Changed
- **Streamlined Timeline Motion Architecture**: Purged legacy layer cycling logic (`ModeLayers`, `ModePages`, pinned background), standardizing exclusively on declarative IAMS timeline motion.
- **Interactive Web Demo Positioning**: Repositioned the in-browser WebAssembly edition as an interactive demo rather than a "studio", clarifying the desktop native application as the primary production tool.
- **Replaced Legacy Samples**: Replaced `character_walk` assets across test suites and web samples with `pendulum` and `complex_motion`.

### Fixed
- **Thread-Safe Timeline Frame Rendering**: Added read-write mutex synchronization to `SVGDocument` caching (`ElementRects` and `timelineTpl`), pre-populating templates during `ParseSVG` and cloning XML attributes in `serializeNodeTokens` to eliminate concurrent map write panics during parallel frame generation.

## [0.3.0] - 2026-10-05

### Added
- **Cross-Platform Native Desktop & Web Release Builds**: Added native macOS, Linux, and Windows desktop GUI packaging to the automated release workflow using pure MinGW and macOS runners without container overhead. Added offline self-contained WebAssembly Studio archives (`InkAnim_*_web.zip`) to release artifacts alongside desktop binaries.
- **InkAnim Motion Syntax (IAMS) Color Shifting**: Introduced `Color` (and `Col`) layer modifiers for dynamic solid color shifting, gradient sweep angle rotation (`Mode 2`), and multi-stop gradient color transitions across animation frames ([#92](https://github.com/mrpoundsign/InkAnim/issues/92)).
- **InkAnim Motion Syntax (IAMS) Camera & Parallax**: Introduced `Camera` and `Dist` syntax for multi-plane parallax depth simulation, allowing layers to move with natural perspective scaling and depth offsetting ([#86](https://github.com/mrpoundsign/InkAnim/issues/86)).
- **Dynamic Layer Depth Ordering (IAMS)**: Introduced `Depth` syntax for shifting visual Z-index and layer compositing order dynamically across frame ranges ([#85](https://github.com/mrpoundsign/InkAnim/issues/85)).
- **Layer Visibility & Fade Transitions (IAMS)**: Added `Fade`, `Show`, and `Hide` modifiers for smooth opacity interpolation and discrete frame visibility toggling ([#84](https://github.com/mrpoundsign/InkAnim/issues/84)).
- **Scale Animations & Scale Syntax (IAMS)**: Introduced `Scale` (and `Scal`) syntax into the InkAnim Motion Syntax (IAMS) system. Parent groups (`<g>`) can scale dynamically over configured frame ranges with uniform scaling (`scale: <multiplier>`), independent horizontal/vertical multipliers (`scale-x: <val>`, `scale-y: <val>`), and range interpolation (`from: <val>`, `to: <val>`). Scaling operations anchor to visual center, clock edge angles (`pivot: 0|90|180|270`), node targets (`pivot: #<id>`), or trajectory start (`pivot: path-start`) via conjugated affine matrices, compositing seamlessly alongside active `Move` and `Rot` directives ([#83](https://github.com/mrpoundsign/InkAnim/issues/83)).
- **Rotation Animations & V2 Move/Rot Syntax (IAMS)**: Introduced dedicated `Rot` and `Move` syntax into the InkAnim Motion Syntax (IAMS) system. Groups can now rotate across specified frame ranges with explicit degrees (`angle: <deg>`), direction (`dir: cw|ccw`), and flexible pivot point anchors (`pivot: center`, clock edge degrees `0|90|180|270`, element ID `#<id>`, and `path-start`). Added `orient: true` for automatic tangent curve orientation along spline trajectories, and support for multiple simultaneous/overlapping translations and rotations evaluated independently and summed additively per frame ([#82](https://github.com/mrpoundsign/InkAnim/issues/82)).

### Fixed
- **Multi-Page Crop Resolution & Page Pre-Rendering**: Re-renders preview animation frames directly to the selected page/crop region rather than the uncropped document drawing bounds, ensuring small artboards scale to the full 512px preview texture with pristine vector sharpness. Added thread-safe page frame caching and background pre-rendering for instantaneous, zero-latency switching between pages in multi-page documents ([#74](https://github.com/mrpoundsign/InkAnim/issues/74)).

## [0.1.6-pre5] - 2026-09-08

### Added
- **Embedded Cross-Platform DejaVu Sans Fonts**: Embedded official open-source DejaVu Sans (Regular & Bold) TrueType fonts into `internal/svg` to guarantee deterministic, pixel-perfect text rendering across Windows, macOS, Linux, and WebAssembly, resolving OS-level font metric discrepancies against canonical Linux/Inkscape golden references ([#69](https://github.com/mrpoundsign/InkAnim/issues/69)).
- **Preview Canvas Background Switcher**: Added a background preset dropdown to the center playback toolbar supporting 5 preview backgrounds matching test environments: Checkerboard (transparency grid), Twitch Dark (#18181b), Twitch Light (#ffffff), Discord Dark (#313338), and Vibrant Gradient (135° diagonal pink-purple-blue). Transparent SVGs now render against realistic streaming and chat backdrops without affecting output GIF encoding ([#67](https://github.com/mrpoundsign/InkAnim/issues/67)).
- **"Ping-Pong" (Bounce / Reverse) Loop Playback & GIF Export**: Added support for Ping-Pong looping across both the live preview playback engine and the exported GIF encoding pipeline. When enabled on animations with 3 or more frames, playback cycles from the first to last frame and reverses back down without repeating turnaround frames ($2N-2$ total sequence), ensuring seamless bouncing loops in external players like Twitch, Discord, and browsers. Automatically disabled for documents with fewer than 3 frames ([#2](https://github.com/mrpoundsign/InkAnim/issues/2)).
- **CLI Ping-Pong Flag**: Added `-pingpong` command-line flag to `inkanim-cli` for batch exporting bounced loop animations ([#2](https://github.com/mrpoundsign/InkAnim/issues/2)).
- **WYSIWYG Palette Quantization & Dithering Preview**: Live animation preview canvas and Twitch scale thumbnails reflect the active color palette quantization (2–256 colors) and Floyd-Steinberg dithering in real time. Added a "WYSIWYG" toggle in playback controls to effortlessly compare color-quantized GIF frames against the unquantized 32-bit true-color rasterization ([#34](https://github.com/mrpoundsign/InkAnim/issues/34)).
- **Reusable NumericCommitInput Component**: Created a numeric-only input component with bounds checking and commit via an "OK" button or Enter key ([#33](https://github.com/mrpoundsign/InkAnim/issues/33)).
- **Custom Palette Color Limit**: Added a "Custom" option to the palette dropdown supporting any color count between 2 and 256.
- **Bulk Differential Testing Scanner (`cmd/dev scan`)**: Added a dedicated `scan` subcommand to `cmd/dev` that recursively scans directories of SVGs, computes perceptual pixel differences against headless Inkscape ground truth, generates visual diff PNGs with neon magenta highlights on failures, and prints a comprehensive summary table with per-feature breakdown metrics ([#59](https://github.com/mrpoundsign/InkAnim/issues/59)).
- **Automated Golden Test Suite & GitHub Actions CI Gate**: Added an integration test suite validating pixel-level rendering accuracy against headless Inkscape goldens, enforced automatically via GitHub Actions on all PRs and pushes ([#40](https://github.com/mrpoundsign/InkAnim/issues/40)).
- **Developer Golden & Diff CLI (`cmd/dev`)**: Added developer CLI tool with subcommands `golden --generate` and `diff` for canonical headless Inkscape golden generation and visual diff inspection ([#51](https://github.com/mrpoundsign/InkAnim/issues/51)).

### Changed
- **Modularized SVG Engine (`pkg/inksvg`)**: Extracted the in-memory SVG preprocessor, parser, and rasterizer from `internal/svg` into a public, decoupled package `pkg/inksvg` with zero GUI/Fyne or internal dependencies, preparing for future standalone library extraction and multi-project reuse ([#50](https://github.com/mrpoundsign/InkAnim/issues/50)).
- **Updated Go Dependencies & Security Patches**: Updated indirect and direct Go module dependencies to resolve security advisories in `golang.org/x/net`, upgraded `golang.org/x/image`, `golang.org/x/sys`, `golang.org/x/text`, and tidied unused module definitions ([#71](https://github.com/mrpoundsign/InkAnim/issues/71)).
- **Streamlined Animation to Layers-Only**: Simplified frame extraction exclusively to Inkscape layers (`inkscape:groupmode="layer"`), eliminating confusing dual-rendering modes while retaining full support for multi-page SVGs (`<inkscape:page>`) as artboard and camera crop boundaries ([#39](https://github.com/mrpoundsign/InkAnim/issues/39)).
- **Unified Right-Side Tabbed Sidebar**: Consolidated Left Frames panel and Right Export panel into a single tabbed sidebar ("Frames" and "Export" tabs) on the right side of the window, freeing up ~240px of horizontal space for a much larger, more immersive animation preview canvas ([#35](https://github.com/mrpoundsign/InkAnim/issues/35)).
- **Collapsible Bottom Scale Inspector**: Added a "Scale Inspector" checkbox toggle in playback controls to hide/show the bottom Twitch chat-scale preview dock, allowing the main animation canvas to expand to full window height ([#35](https://github.com/mrpoundsign/InkAnim/issues/35)).
- **Clean Export & Speed Preset Visibility**: Resolution, Dimensions, and Global Speed text inputs are hidden by default and only revealed when choosing "Custom", preventing UI clutter and partial-keystroke re-calculations ([#33](https://github.com/mrpoundsign/InkAnim/issues/33)).
- **Updated Landing Page Copy & Simplified Downloads**: Clarified animation capabilities, added Discord emote support, and consolidated desktop downloads to direct GitHub Releases links.
- **Web Studio & WebAssembly Edition**: Positioned the WebAssembly edition as a complete in-browser studio, adding a collapsible "Sample Animations" toolbar with one-click preview loading of bundled sample SVGs.

### Fixed
- **WebAssembly Numeric Input Deadlock & Crash**: Added `[Migrations] fyneDo = true` to `FyneApp.toml` (and linked to `cmd/inkanim/FyneApp.toml`) with `--tags migrated_fynedo` to bypass upstream Fyne v2.8 `EnsureMain() -> DoAndWait()` channel deadlocks during `glfw-js` DOM keystrokes. Wrapped `NumericCommitInput` commits in `fyne.Do`, removed redundant layer list refreshes from global speed changes, and converted the per-frame duration override into a non-blocking `commitEntry` ([#66](https://github.com/mrpoundsign/InkAnim/issues/66)).
- **WebAssembly Text Entry Deadlock**: Intercepted canvas blur event when Fyne focuses hidden `#dummyEntry` element, preventing upstream `glfw-js` focus lost callback from deadlocking the WebAssembly runtime ([#33](https://github.com/mrpoundsign/InkAnim/issues/33)).
- **SVG Drop Shadow Filter Compositing (`<filter>` / `<feGaussianBlur>` / `<feOffset>` / `<feFlood>`)**: Added dynamic raster extraction, Gaussian blur, and Porter-Duff compositing for Inkscape and SVG drop shadow filter chains in `RenderSVGToRGBA`, resolving upstream `oksvg` filter omissions and rendering blurred drop shadows underneath shapes with 99.98% Inkscape pixel fidelity ([#60](https://github.com/mrpoundsign/InkAnim/issues/60)).
- **SVG Standard `stroke-linejoin="miter"` Defaulting**: Injected default `stroke-linejoin="miter"` on stroked shapes and groups in `PreprocessSVG` per W3C SVG specification, overcoming upstream `oksvg` defaulting to `rasterx.Bevel` and restoring sharp 90° miter joins across drawings ([#64](https://github.com/mrpoundsign/InkAnim/issues/64)).
- **SVG `<clipPath>` and `clip-path` Masking**: Implemented dynamic alpha-mask extraction and layered raster compositing for arbitrary clipping paths defined in `<defs>` and referenced via `clip-path="url(#...)"`, resolving upstream `rasterx`/`oksvg` lack of path clipping and correctly restricting shapes to clipping boundaries ([#63](https://github.com/mrpoundsign/InkAnim/issues/63)).
- **Vector Subpath Normalization for `fill-rule="evenodd"`**: Evaluated subpath nesting hierarchies and signed polygon area (Shoelace formula) in `PreprocessSVG` to invert the contour winding of inner cutouts for paths specifying `fill-rule="evenodd"`, resolving upstream `rasterx`/`oksvg` NonZero limitations and rendering interior cutouts and holes cleanly ([#62](https://github.com/mrpoundsign/InkAnim/issues/62)).
- **Hidden Element & Group Pruning (`display="none"` / `style="display:none"`)**: Intercepted and pruned non-rendering shapes and container groups with `display="none"` or `style="display:none"` during `PreprocessSVG` while preserving Inkscape animation layers (`inkscape:groupmode="layer"`), preventing hidden elements, editor guides, and draft artwork from appearing in rendered frames and output GIFs ([#61](https://github.com/mrpoundsign/InkAnim/issues/61)).
- **Root Viewport Transform Composition on `userSpaceOnUse` Gradients**: Pre-composed the root viewport scaling and translation matrix onto `gradientTransform` attributes for `userSpaceOnUse` linear and radial gradients in `RenderSVGToRGBA`, fixing severe color shifts, misalignment, and clamped rendering when SVGs are scaled to non-native preview and export dimensions ([#58](https://github.com/mrpoundsign/InkAnim/issues/58)).
- **Implicit Repeated Arc Command Desugaring in Path `d` Data**: Desugared implicit repeated `a` and `A` commands into explicit consecutive arc commands during `PreprocessSVG`, circumventing upstream `oksvg` multi-arc indexing bugs and restoring missing/corrupted arc curves across drawings ([#57](https://github.com/mrpoundsign/InkAnim/issues/57)).
- **Group-Transformed `userSpaceOnUse` Gradient Alignment**: Composed ancestor group transformation matrices onto `gradientTransform` for `userSpaceOnUse` linear and radial gradients during `PreprocessSVG`, and normalized group `scale(s)` transforms into canonical `matrix(...)` syntax, fixing misaligned and zero-height clamped gradient fills across drawings authored with transformed groups ([#56](https://github.com/mrpoundsign/InkAnim/issues/56)).
- **Gradient Stop Style Normalization (`stop-color` / `stop-opacity`)**: Extracted `stop-color` and `stop-opacity` properties from inline CSS `style="..."` attributes on `<stop>` elements and promoted them to explicit XML attributes in `PreprocessSVG`, preventing upstream `oksvg` from silently dropping stop colors and defaulting to solid black fills on Inkscape-authored gradients ([#55](https://github.com/mrpoundsign/InkAnim/issues/55)).
- **Uninstalled Font Family Fallback to System Sans-Serif**: Updated `FontManager.ResolveFont` to fall back to the system's standard `sans-serif` font (`DejaVu Sans` on Linux, `Segoe UI` on Windows) when custom or uninstalled font families are requested, ensuring consistent glyph metrics and text layout matching standard desktop SVG user agents ([#54](https://github.com/mrpoundsign/InkAnim/issues/54)).
- **Rect Corner Radius Zero Normalization (`rx="0"` / `ry="0"`)**: Mirrored non-zero corner radii when either `rx` or `ry` is explicitly set to zero on `<rect>` elements in `PreprocessSVG`, preventing upstream `oksvg` from incorrectly rasterizing sharp 90° corners on Inkscape-authored rounded rectangles ([#53](https://github.com/mrpoundsign/InkAnim/issues/53)).
- **Shape-Level Transform Stroke Scaling**: Multiplied ancestor group scale factors by shape-level `transform` attributes (`matrix`, `scale`) in `PreprocessSVG` so that paths, rects, and polygons with direct affine transformations render strokes at true visual thickness without ballooning or obscuring fill content ([#52](https://github.com/mrpoundsign/InkAnim/issues/52)).
- **ViewBox Aspect Preservation & Letterbox Scaling (`preserveAspectRatio`)**: Supported standard SVG `preserveAspectRatio` (defaulting to `xMidYMid meet`) in `RenderSVGToRGBA`, applying uniform scaling and centered letterboxing/pillarboxing to prevent distortion when rendering non-square SVGs into square or custom export dimensions ([#48](https://github.com/mrpoundsign/InkAnim/issues/48)).
- **SVG Gradient Stop Inheritance & Transform Normalization**: Resolved multi-level color stop inheritance across `<linearGradient>` and `<radialGradient>` templates referencing color palettes via `xlink:href` / `href`, and normalized 2D affine `gradientTransform` attributes to canonical `matrix(...)` syntax so linear and radial gradients render with full color fidelity and proper positioning under upstream rasterizers ([#49](https://github.com/mrpoundsign/InkAnim/issues/49)).
- **Embedded Base64 Raster Images (`<image>` tags)**: Added decoding and layered compositing for embedded PNG, JPEG, and WebP raster graphics (`<image href="data:image/png;base64,...">`), interleaving raster drawings with vector paths to guarantee pixel-accurate z-ordering, affine transforms, and opacity ([#47](https://github.com/mrpoundsign/InkAnim/issues/47)).
- **Expanded and Inlined SVG `<use>` Element Clones**: Resolved reusable element definitions (`<use href="#id">` and `<use xlink:href="#id">`) during in-memory pre-processing, synthesizing `<g>` groups with full transform matrices and translations so cloned shapes and symbols render accurately and inherit downstream stroke scaling and styling ([#46](https://github.com/mrpoundsign/InkAnim/issues/46)).
- **Physical Dimension Unit Conversion**: Converted CSS/SVG physical length units (`"in"`, `"mm"`, `"cm"`, `"pt"`, `"pc"`) to standard 96 DPI pixels during SVG parsing and root preprocessing, eliminating distorted or squished viewports on SVGs authored with physical dimensions ([#45](https://github.com/mrpoundsign/InkAnim/issues/45)).
- **Inkscape Document Background Page Color & Opacity**: Extracted `sodipodi:namedview pagecolor` and `inkscape:pageopacity` during SVG pre-processing to accurately render document canvas background colors ([#43](https://github.com/mrpoundsign/InkAnim/issues/43)).
- **LPE `fillet_chamfer` Vertex Wrapping & Closing Arc**: Fixed closed polygon handling in `internal/svg/lpe.go#filletSegments` to round all vertices including vertex 0 across `Z` subpaths and correctly calculate non-inverted closing tangent arcs ([#41](https://github.com/mrpoundsign/InkAnim/issues/41)).
- **Cross-Platform Font Resolution for SVG Text Rendering**: Enhanced font manager with standard system font aliases (`DejaVu Sans`, `Liberation Sans`, `Segoe UI`, `Arial`) and embedded fallbacks for consistent text rendering across native desktop and WASM ([#42](https://github.com/mrpoundsign/InkAnim/issues/42)).

### Performance & Tooling
- **Optimized GIF Color Quantization & Hot Path Lookups**: Overhauled color quantization and palette generation in `internal/gif/quantizer.go` with flat pre-unpacked palette entries, scaled integer squared Euclidean distance math, a 4096-entry direct-mapped L1 CPU color cache (32 KB), Go `slices.SortFunc` (pdqsort), and direct linear byte slice scanning (`Pix`). ([#26](https://github.com/mrpoundsign/InkAnim/issues/26))
  - `QuantizeFrame (No Dither)`: **134.6 ms -> 8.63 ms** (**15.6x faster**, -93.6% latency).
  - `GeneratePalette`: **47.2 ms -> 38.4 ms** (**1.23x faster**, -18.6% latency).
  - `EncodeAnimatedGIF (No Dither)`: **245.7 ms -> 195.4 ms** (**1.26x faster**, -20.4% latency).
- **Eliminated Redundant In-Memory GIF Buffering**: Replaced `bytes.Buffer` and `io.MultiWriter` with a zero-allocation `countingWriter` in `WriteGIFToWriter`, eliminating duplicated in-memory payload buffering during GIF export ([#28](https://github.com/mrpoundsign/InkAnim/issues/28)).
- **Performance Linters & Go Modernization**: Enabled `prealloc`, `perfsprint`, `gocritic`, and `makezero` in `golangci-lint-v2`. Modernized codebase with Go sequence iterators (`strings.SplitSeq`), integer range loops (`for range n`), built-in `min`/`max`, preallocated slice capacities, and optimized string/error formatting ([#29](https://github.com/mrpoundsign/InkAnim/issues/29)).

---

## [0.1.5] - 2026-09-07

### Added
- **Dynamic Estimated GIF Size on Export Button**: Display real-time estimated GIF export size directly on the primary export button (e.g. `Export Animated GIF (~23 KB)...`). Uses an active-pixel compression model that factors in resolution, transparent padding, frame count, and color palette tiers ([#32](https://github.com/mrpoundsign/InkAnim/issues/32)).
- **Integrated Profiling Flags**: Added `-cpuprofile`, `-memprofile`, and `-pprof` command-line flags across desktop GUI and CLI for in-depth profiling and diagnostics.

### Changed
- **Responsive Playback Controls Layout**: Restructured playback controls into a centered transport row and a dedicated frame label row with ellipsis truncation, preventing right export sidebar clipping on smaller displays and browser viewports ([#30](https://github.com/mrpoundsign/InkAnim/issues/30)).

### Performance
- **Parallelized Rasterization & Quantization Across CPU Cores**: Multi-threaded preview frame rasterization, export vector rasterization, and GIF color quantization via a lightweight worker pool bounded by `runtime.GOMAXPROCS(0)`. Reduces export times by over 60% on multi-core CPUs ([#27](https://github.com/mrpoundsign/InkAnim/issues/27)).
- **Preview Playback Optimization & Event-Driven Timing**: Eliminated redundant software bilinear downscaling during live playback by pre-rendering scaled thumbnail caches, switched main canvas to `ImageScaleFastest`, and replaced polling tickers with event-driven `time.AfterFunc` timers ([#25](https://github.com/mrpoundsign/InkAnim/issues/25)).
- **Pause Playback on Modal Dialogs & Export**: Automatically suspend preview playback during export generation and when modal dialogs are open, eliminating unnecessary thread contention and rendering load ([#25](https://github.com/mrpoundsign/InkAnim/issues/25)).
- **Eliminated Infinite Progress Bar Animation Leak**: Removed `widget.ProgressBarInfinite` from the export flow to resolve an upstream Fyne animation leak that continuously marked the canvas dirty at 60Hz+ and pegged CPU during and after modal dialogs ([#27](https://github.com/mrpoundsign/InkAnim/issues/27)).

---

## [0.1.4] - 2026-09-07

> [!NOTE]
> **Major Rendering Milestone**: Version 0.1.4 introduces an advanced in-memory SVG pre-processing pipeline and vector font engine that fixes many rendering issues across complex Inkscape SVGs. This release represents a significant improvement in rendering accuracy and visual fidelity—supporting text glyphs, unbaked Live Path Effects (fillets/chamfers), paint-order desugaring, transform stroke scaling, and resolution scaling without destructively modifying or flattening original SVG files on disk.

### Added
- **In-Memory SVG Text-to-Path Vector Converter**: Automatically converts SVG `<text>` and `<tspan>` elements (including CSS SVG 2 flowed text `shape-inside`) into standard `<path>` vector glyph contours before rasterization. Resolves system TrueType/OpenType fonts, provides cross-platform embedded font fallbacks for WebAssembly, applies kerning and uniform letter-spacing, and inherits ancestor group transform scaling and paint-order desugaring ([#21](https://github.com/mrpoundsign/InkAnim/issues/21)).
- **In-Memory SVG Pre-Processor for Inkscape Live Path Effects (LPE) & Paint-Order**: Seamlessly evaluates Inkscape `fillet_chamfer` LPEs on paths, desugars SVG `paint-order: stroke fill` across shapes, normalizes omitted `rect` `rx`/`ry` attributes, and scales stroke widths across nested `<g transform="...">` hierarchies ([#20](https://github.com/mrpoundsign/InkAnim/issues/20)).
- **Automated Golden Image Regression Test Harness**: Comprehensive perceptual image comparison harness (`golden_test.go`) validating rendered SVG frames against reference golden images with antialiasing tolerance, automated diff artifact generation, and `-update-golden` workflow tooling ([#23](https://github.com/mrpoundsign/InkAnim/issues/23)).
- **Version Number in About Button**: Display current application version directly on the top-right header button (e.g. `About (v0.1.4)`) for immediate version visibility.
- **CLI File Argument Loading**: Automatically opens SVG files supplied as first command-line arguments on application launch (e.g. `inkanim.exe ./testdata/hydrate.svg`).
- **GitHub Pages WebAssembly Demo & Landing Page**: Deployed an in-browser WebAssembly studio demo (`/demo`) and project landing page (`/`) via automated GitHub Actions artifact deployment. Features Twitch chat scale preview, direct desktop downloads, CLI installation instructions, and instant sample animation loading ([#16](https://github.com/mrpoundsign/InkAnim/issues/16)).
- **WebAssembly Build & Dev Server Tooling**: Added `wasm` and `serve` targets to `build.sh` and `build.ps1`, and created `cmd/wasm-serve` to serve the web application locally on `http://localhost:8080` with proper `application/wasm` MIME types ([#16](https://github.com/mrpoundsign/InkAnim/issues/16)).
- **Programmatic Sample SVG Loader**: Added `window.inkanimLoadBytes` bridge in WebAssembly platform driver to enable 1-click sample animation loading in web browsers ([#16](https://github.com/mrpoundsign/InkAnim/issues/16)).

### Fixed
- **ViewBox Offset Translation in Rasterization**: Fixed upstream `oksvg` matrix multiplication bug where `icon.SetTarget` applied unscaled viewBox translation offsets, causing SVGs with non-zero viewBox origins (Drawing bounds and multi-page layouts) to drift down/right and clip against canvas edges.
- **Stroke-Width in Drawing Crop Boundary**: Factored `stroke-width` (`LineWidth / 2` + join/miter allowance) into `ComputeDrawingRect` so outer strokes on all four edges are completely preserved without flat clipping in Drawing mode ([#17](https://github.com/mrpoundsign/InkAnim/issues/17)).

---

## [0.1.3] - 2026-09-06

### Added
- **About InkAnim Modal Dialog**: Added an "About InkAnim" modal dialog featuring the embedded app icon, version metadata, interactive GitHub Releases update checker with live status, project hyperlinks, and license credits ([#12](https://github.com/mrpoundsign/InkAnim/issues/12)).
- **GitHub Releases Update Checker**: Added asynchronous version update checker querying GitHub Releases API with Semantic Version parsing, comparison, and rate-limit error handling ([#10](https://github.com/mrpoundsign/InkAnim/issues/10)).
- **Vector Export Scaling**: Rasterize export frames directly from vector SVG at target export resolution (up to 4096px) to eliminate upscaling blurriness, while capping interactive preview rasterization to 512px max dimension for smooth playback ([#13](https://github.com/mrpoundsign/InkAnim/issues/13)).
- **Drawing Crop Boundary Mode**: Added unclipped "Drawing" crop boundary mode computing the bounding box of all SVG vector paths/elements (matching Inkscape's verbage), and included "Document" (root viewBox) as the primary option in the Page selection dropdown ([#15](https://github.com/mrpoundsign/InkAnim/issues/15)).
- **Boundary Crop Mode**: Added boundary crop mode toggle with interactive dotted cyan preview crop guides and auto-squaring support ([#14](https://github.com/mrpoundsign/InkAnim/issues/14)).
- **Developer Tooling & Scripts**: Added `build.sh` script, updated `build.ps1`, and integrated `golangci-lint-v2` into `.golangci.yml` and `.git/hooks/pre-push`.

### Changed
- **CLI Release Archive Naming**: Prefixed GoReleaser CLI release archives with `inkanim-cli_` (`inkanim-cli_<version>_<os>_<arch>.tar.gz` and `.zip`) to clearly distinguish CLI releases from desktop GUI releases ([#7](https://github.com/mrpoundsign/InkAnim/issues/7)).

---

## [0.1.2] - 2026-09-06

### Added
- **WebAssembly (WASM) Browser Support**:
  - In-browser file picker (`<input type="file" accept=".svg">`) with automatic asynchronous `FileReader` decoding.
  - Full-window drag-and-drop file loading directly onto the WebGL canvas.
  - Browser export download bridge streaming encoded animated GIFs directly as downloaded file blobs via temporary link triggers.
- **Platform-Agnostic File Dialog Abstraction**:
  - Separated desktop native modal dialogs from WebAssembly web browser APIs with build tags (`!wasm` vs `wasm`).

### Changed
- **Native OS File Dialogs**: Replaced small embedded canvas file dialogs with full-sized, resizable native OS modal file dialogs (`zenity` on Linux, File Explorer on Windows) for opening SVGs and saving GIFs ([#1](https://github.com/mrpoundsign/InkAnim/issues/1)).
- **Play/Pause Button States & Feedback**:
  - Play button displays a high-contrast red "Play" state when stopped and a green "Pause" state when running.
  - When loop is unchecked, playback stops automatically upon reaching the final frame; pressing Play again cleanly restarts playback from frame 0 ([#5](https://github.com/mrpoundsign/InkAnim/issues/5)).

### Fixed
- Fixed background animation ticker thread safety assertions by dispatching UI state changes on Fyne's main thread via `fyne.Do` ([#6](https://github.com/mrpoundsign/InkAnim/issues/6)).

---

## [0.1.1] - 2026-09-06

### Added
- Auto-play animation preview when loading multi-frame Inkscape SVGs.
- Cross-platform CI release workflows with GoReleaser and unified SHA256 checksums.

### Fixed
- Guaranteed pinned background layers render behind active animation frames ([#3](https://github.com/mrpoundsign/InkAnim/issues/3)).
- Animation ticker cancellation race condition during test executions and rapid document switches.
- UI text layout race condition by preserving pause state across refresh calls.

---

## [0.1.0] - 2026-09-05

### Added
- Initial release of InkAnim Studio.
- Multi-layer and multi-page Inkscape SVG animation parsing and preview.
- Twitch emote export profiles (28x28, 56x56, 112x112) with auto-squaring, frame duration overrides, and color quantization.
- Desktop GUI (Windows & Linux) and headless CLI (`inkanim-cli`).
