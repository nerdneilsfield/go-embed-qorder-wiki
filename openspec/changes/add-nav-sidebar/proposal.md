# Change: Add navigation sidebar and stable anchors

## Why
The current layout is too minimal and lacks a navigation tree. Users need a collapsible sidebar derived from Qoder metadata, and in-page anchors must resolve correctly (e.g., `#项目结构`).

## What Changes
- Parse `meta/repowiki-metadata.json` to build a navigation tree.
- Render a two-column layout with a collapsible left sidebar and main content area.
- Ensure headings have stable IDs that match Qoder anchor links.
- Normalize internal wiki links to route correctly under the mount path.

## Impact
- Affected specs: `repowiki-navigation`
- Affected code: handler layout, markdown renderer, metadata parser, assets/styles
