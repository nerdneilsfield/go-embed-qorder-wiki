package repowiki

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"sort"
	"strings"
)

const metadataPath = "meta/repowiki-metadata.json"

type metadata struct {
	WikiItems          []wikiItem `json:"wiki_items"`
	KnowledgeRelations []relation `json:"knowledge_relations"`
}

type wikiItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type relation struct {
	SourceID         string `json:"source_id"`
	TargetID         string `json:"target_id"`
	RelationshipType string `json:"relationship_type"`
}

type navItem struct {
	ID       string
	Title    string
	Path     string
	Children []*navItem
}

type navTree struct {
	Items []*navItem
}

func loadNavTree(root fs.FS, contentDir string) (*navTree, error) {
	payload, err := fs.ReadFile(root, metadataPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var meta metadata
	if err := json.Unmarshal(payload, &meta); err != nil {
		return nil, err
	}
	if len(meta.WikiItems) == 0 {
		return nil, nil
	}

	titlePaths, err := buildTitlePathMap(root, contentDir)
	if err != nil {
		return nil, err
	}

	return buildNavTree(meta, titlePaths), nil
}

func buildTitlePathMap(root fs.FS, contentDir string) (map[string]string, error) {
	rootDir := contentDir
	if strings.TrimSpace(rootDir) == "" {
		rootDir = "."
	}

	titlePaths := make(map[string]string)
	counts := make(map[string]int)

	err := fs.WalkDir(root, rootDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if path.Ext(p) != ".md" {
			return nil
		}

		base := strings.TrimSuffix(path.Base(p), ".md")
		if base == "" {
			return nil
		}

		rel := p
		if rootDir != "." {
			rel = strings.TrimPrefix(p, rootDir+"/")
		}
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			return nil
		}

		counts[base]++
		if counts[base] == 1 {
			titlePaths[base] = "/" + rel
		} else {
			delete(titlePaths, base)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return titlePaths, nil
}

func buildNavTree(meta metadata, titleToPath map[string]string) *navTree {
	items := make(map[string]*navItem)
	order := make(map[string]int)

	for i, item := range meta.WikiItems {
		title := strings.TrimSpace(item.Title)
		if item.ID == "" || title == "" {
			continue
		}
		items[item.ID] = &navItem{
			ID:    item.ID,
			Title: title,
			Path:  titleToPath[title],
		}
		order[item.ID] = i
	}

	childSet := make(map[string]map[string]struct{})
	isChild := make(map[string]bool)

	for _, rel := range meta.KnowledgeRelations {
		if rel.RelationshipType != "PARENT_CHILD" {
			continue
		}
		parent := items[rel.SourceID]
		child := items[rel.TargetID]
		if parent == nil || child == nil {
			continue
		}
		if _, ok := childSet[parent.ID]; !ok {
			childSet[parent.ID] = make(map[string]struct{})
		}
		if _, exists := childSet[parent.ID][child.ID]; exists {
			continue
		}
		childSet[parent.ID][child.ID] = struct{}{}
		parent.Children = append(parent.Children, child)
		isChild[child.ID] = true
	}

	var roots []*navItem
	for id, item := range items {
		if !isChild[id] {
			roots = append(roots, item)
		}
	}

	sort.Slice(roots, func(i, j int) bool {
		return navOrderLess(roots[i], roots[j], order)
	})
	for _, item := range roots {
		sortNavChildren(item, order)
	}

	roots = pruneNav(roots)
	if len(roots) == 0 {
		return nil
	}

	return &navTree{Items: roots}
}

func sortNavChildren(item *navItem, order map[string]int) {
	if len(item.Children) == 0 {
		return
	}
	sort.Slice(item.Children, func(i, j int) bool {
		return navOrderLess(item.Children[i], item.Children[j], order)
	})
	for _, child := range item.Children {
		sortNavChildren(child, order)
	}
}

func navOrderLess(a, b *navItem, order map[string]int) bool {
	aOrder, aOK := order[a.ID]
	bOrder, bOK := order[b.ID]
	if aOK && bOK && aOrder != bOrder {
		return aOrder < bOrder
	}
	if aOK != bOK {
		return aOK
	}
	return a.Title < b.Title
}

func pruneNav(items []*navItem) []*navItem {
	var pruned []*navItem
	for _, item := range items {
		item.Children = pruneNav(item.Children)
		if item.Path == "" && len(item.Children) == 0 {
			continue
		}
		pruned = append(pruned, item)
	}
	return pruned
}
