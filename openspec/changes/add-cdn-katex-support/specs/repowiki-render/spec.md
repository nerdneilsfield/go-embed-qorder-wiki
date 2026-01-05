## ADDED Requirements

### Requirement: Optional Mermaid CDN
The system SHALL allow configuring Mermaid assets via CDN or local assets.

#### Scenario: CDN enabled
- **GIVEN** Mermaid CDN is enabled
- **WHEN** a page is rendered
- **THEN** the Mermaid script source uses the configured CDN URL

#### Scenario: CDN disabled
- **GIVEN** Mermaid CDN is disabled
- **WHEN** a page is rendered
- **THEN** the Mermaid script source uses `/_assets/mermaid.min.js`

### Requirement: KaTeX auto-render
The system SHALL support optional KaTeX rendering for math formulas.

#### Scenario: KaTeX enabled with CDN
- **GIVEN** KaTeX is enabled and CDN mode is selected
- **WHEN** a page is rendered
- **THEN** the page includes KaTeX CSS/JS and auto-render initialization using CDN URLs

#### Scenario: KaTeX enabled with local assets
- **GIVEN** KaTeX is enabled and CDN mode is disabled
- **WHEN** a page is rendered
- **THEN** the page includes local KaTeX CSS/JS asset paths

#### Scenario: KaTeX disabled
- **GIVEN** KaTeX is disabled
- **WHEN** a page is rendered
- **THEN** the page does not include KaTeX assets or initialization
