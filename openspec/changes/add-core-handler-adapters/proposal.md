# Change: Add core handler and router adapters

## Why
The library needs a stable, testable core handler and thin Gin/Fiber adapters to serve embedded Qoder RepoWiki content as specified by the PRD/MVP/TDD.

## What Changes
- Add a core `repowiki` package with `Config`, `New(cfg)` and routing behavior.
- Add link rewriting for `file://...#Lx-Ly` to GitHub `blob/{ref}` URLs.
- Embed built-in assets and Mermaid initialization support.
- Add Gin/Fiber adapters that only strip mount prefixes and delegate to the core handler.
- Add tests covering path security, routing, rendering, assets, and adapters.

## Impact
- Affected specs: `repowiki-handler`
- Affected code: new core package, adapter packages, tests, embedded assets
