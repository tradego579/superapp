# ZJZ capture flow design QA

Reference inputs:
- User-provided specification detail and editor screenshots.
- User-provided camera reference with a full head-and-shoulders silhouette, rule-of-thirds grid, and minimal shutter controls.

Prototype captures:
- `http://127.0.0.1:4173/#/pages/zjz/spec/detail` at 390×844.
- `http://127.0.0.1:4173/#/pages/zjz/make/camera` at 390×844.
- `http://127.0.0.1:4173/#/pages/zjz/make/edit` at 390×844.

## Comparison

- Specification detail: hierarchy is compact, all assets load at their native proportions, background choices remain tappable, and the compliant/non-compliant examples are real photos rather than UI screenshots.
- Camera: the live preview owns most of the viewport, the transparent head-and-shoulders guide aligns with the reference, the grid remains legible over dark and light video, and the bottom controls are reduced to album, shutter, and flip.
- Editor: the preview scales inside the available height, dimensions remain readable, the bottom sheet stays inside the viewport, all seven colors are reachable without clipping, and the save action clears the bottom safe area.

## Issues

- P0: none.
- P1: none.
- P2: none.
- P3: a future HTTPS deployment can remove the insecure-context explanatory state from production camera capture.

final result: passed
