## ADDED Requirements

### Requirement: Metadata-driven navigation
The system SHALL build the navigation tree from `meta/repowiki-metadata.json`.

#### Scenario: Metadata available
- **GIVEN** `meta/repowiki-metadata.json` exists under the configured root
- **WHEN** a page is rendered
- **THEN** the sidebar navigation is derived from the metadata structure

### Requirement: Collapsible sidebar layout
The system SHALL render a two-column layout with a collapsible sidebar.

#### Scenario: Default collapse
- **WHEN** a page is rendered
- **THEN** only the outline-level entries are expanded by default and deeper levels are collapsed

#### Scenario: Active path expansion
- **WHEN** a page is rendered
- **THEN** the sidebar expands the active path to the current document

### Requirement: Stable heading anchors
The system SHALL generate heading IDs compatible with Qoder anchor links.

#### Scenario: Heading anchor
- **GIVEN** a heading with text "项目结构"
- **WHEN** the page is rendered
- **THEN** the heading has an ID that allows `#项目结构` (URL-encoded in the browser) to resolve

### Requirement: Internal link normalization
The system SHALL normalize internal wiki links to routed paths.

#### Scenario: Content link
- **GIVEN** a markdown link to `content/快速开始.md`
- **WHEN** the link is rendered
- **THEN** it points to `/快速开始.md` (relative to the mount root)
