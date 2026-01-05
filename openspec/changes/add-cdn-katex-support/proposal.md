# Change: Add optional CDN assets and KaTeX support

## Why
Users need a way to render Mermaid and math formulas without bundling large assets in the binary. Optional CDN support and KaTeX auto-rendering provide flexible, lightweight rendering while keeping offline defaults intact.

## What Changes
- Add optional CDN configuration for Mermaid assets.
- Add optional KaTeX support for math rendering (client-side auto-render).
- Extend the page template to include KaTeX CSS/JS when enabled.
- Add tests to verify HTML output toggles for CDN/local assets.

## Impact
- Affected specs: `repowiki-render`
- Affected code: config types, page template, assets layout, tests
