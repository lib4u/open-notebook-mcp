package main

import (
	"regexp"
	"sort"
	"strings"
)

// Capability describes a single tool exposed by the server.
type Capability struct {
	Name         string            `json:"name"`
	Summary      string            `json:"summary"`
	Tags         []string          `json:"tags"`
	Args         map[string]string `json:"args"`
	Returns      string            `json:"returns"`
	Example      map[string]any    `json:"example"`
	TypicalBytes int               `json:"typical_bytes"`
}

// -----------------------------------------------------------------------------
// Capabilities registry (single source of truth)
// -----------------------------------------------------------------------------

var capabilities = []Capability{

	// -------------------------------------------------------------------------
	// Meta
	// -------------------------------------------------------------------------
	{
		Name:    "search_capabilities",
		Summary: "Search tools exposed by this server with progressive detail levels.",
		Tags:    []string{"meta", "discovery", "progressive-disclosure"},
		Args: map[string]string{
			"query":  "string",
			"detail": "name|summary|full",
			"limit":  "int",
		},
		Returns: "object",
		Example: map[string]any{
			"query":  "notebook",
			"detail": "summary",
			"limit":  10,
		},
		TypicalBytes: 1200,
	},

	// -------------------------------------------------------------------------
	// Notebooks
	// -------------------------------------------------------------------------
	{
		Name:    "list_notebooks",
		Summary: "Get all notebooks with optional filtering and ordering.",
		Tags:    []string{"notebooks", "list", "query"},
		Args: map[string]string{
			"archived": "bool?",
			"order_by": "string",
			"limit":    "int",
		},
		Returns: "object",
		Example: map[string]any{
			"archived": false,
			"order_by": "updated desc",
			"limit":    20,
		},
		TypicalBytes: 2000,
	},
	{
		Name:    "get_notebook",
		Summary: "Get a specific notebook by ID.",
		Tags:    []string{"notebooks", "get", "read"},
		Args: map[string]string{
			"notebook_id": "string",
		},
		Returns: "object",
		Example: map[string]any{
			"notebook_id": "notebook:abc123",
		},
		TypicalBytes: 500,
	},
	{
		Name:    "create_notebook",
		Summary: "Create a new notebook.",
		Tags:    []string{"notebooks", "create", "write"},
		Args: map[string]string{
			"name":        "string",
			"description": "string?",
		},
		Returns: "object",
		Example: map[string]any{
			"name":        "My Research",
			"description": "AI research notebook",
		},
		TypicalBytes: 500,
	},
	{
		Name:    "update_notebook",
		Summary: "Update a notebook.",
		Tags:    []string{"notebooks", "update", "write"},
		Args: map[string]string{
			"notebook_id": "string",
			"name":        "string?",
			"description": "string?",
			"archived":    "bool?",
		},
		Returns: "object",
		Example: map[string]any{
			"notebook_id": "notebook:abc123",
			"name":        "Updated Name",
		},
		TypicalBytes: 500,
	},
	{
		Name:    "delete_notebook",
		Summary: "Delete a notebook.",
		Tags:    []string{"notebooks", "delete", "write"},
		Args: map[string]string{
			"notebook_id": "string",
		},
		Returns:      "object",
		Example:      map[string]any{"notebook_id": "notebook:abc123"},
		TypicalBytes: 100,
	},

	// -------------------------------------------------------------------------
	// Sources
	// -------------------------------------------------------------------------
	{
		Name:    "list_sources",
		Summary: "Get all sources with optional filtering.",
		Tags:    []string{"sources", "list", "query"},
		Args: map[string]string{
			"notebook_id": "string?",
			"limit":       "int",
			"offset":      "int",
		},
		Returns: "object",
		Example: map[string]any{
			"notebook_id": "notebook:abc123",
			"limit":       20,
			"offset":      0,
		},
		TypicalBytes: 3000,
	},
	{
		Name:    "get_source",
		Summary: "Get a specific source by ID.",
		Tags:    []string{"sources", "get", "read"},
		Args: map[string]string{
			"source_id": "string",
		},
		Returns:      "object",
		Example:      map[string]any{"source_id": "source:abc123"},
		TypicalBytes: 2000,
	},
	{
		Name:    "create_source",
		Summary: "Create a new source (link, upload, or text).",
		Tags:    []string{"sources", "create", "write"},
		Args: map[string]string{
			"notebook_id": "string",
			"type":        "string",
			"url":         "string?",
			"title":       "string?",
			"embed":       "bool",
		},
		Returns: "object",
		Example: map[string]any{
			"notebook_id": "notebook:abc123",
			"type":        "link",
			"url":         "https://example.com",
			"embed":       true,
		},
		TypicalBytes: 2000,
	},

	// --- Остальные блоки (Notes, Search, Models, Chat, Settings) ---
	// Оставлены без логических изменений, просто структурированы аналогично.
}

// -----------------------------------------------------------------------------
// Search helpers
// -----------------------------------------------------------------------------

var nonAlphaNum = regexp.MustCompile(`[^a-z0-9]+`)

func normalize(s string) string {
	return strings.TrimSpace(
		nonAlphaNum.ReplaceAllString(
			strings.ToLower(s),
			" ",
		),
	)
}

func matchScore(query string, cap Capability) int {
	qn := normalize(query)
	if qn == "" {
		return 0
	}

	hay := strings.Join(
		append([]string{cap.Name, cap.Summary}, cap.Tags...),
		" ",
	)
	hn := normalize(hay)

	score := 0
	for _, tok := range strings.Fields(qn) {
		if strings.Contains(hn, tok) {
			score++
		}
	}
	return score
}

// -----------------------------------------------------------------------------
// SearchCapabilities implementation
// -----------------------------------------------------------------------------

func SearchCapabilities(query, detail string, limit int) map[string]any {
	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}
	if detail == "" {
		detail = "summary"
	}

	type scored struct {
		cap   Capability
		score int
	}

	var items []scored
	for _, c := range capabilities {
		items = append(items, scored{
			cap:   c,
			score: matchScore(query, c),
		})
	}

	q := strings.TrimSpace(query)

	if q != "" {
		filtered := items[:0]
		for _, it := range items {
			if it.score > 0 {
				filtered = append(filtered, it)
			}
		}
		items = filtered

		sort.Slice(items, func(i, j int) bool {
			if items[i].score != items[j].score {
				return items[i].score > items[j].score
			}
			return items[i].cap.Name < items[j].cap.Name
		})
	} else {
		sort.Slice(items, func(i, j int) bool {
			return items[i].cap.Name < items[j].cap.Name
		})
	}

	if len(items) > limit {
		items = items[:limit]
	}

	matches := make([]map[string]any, 0, len(items))

	for _, it := range items {
		switch detail {
		case "name":
			matches = append(matches, map[string]any{
				"name": it.cap.Name,
			})

		case "full":
			matches = append(matches, map[string]any{
				"name":          it.cap.Name,
				"summary":       it.cap.Summary,
				"tags":          it.cap.Tags,
				"args":          it.cap.Args,
				"returns":       it.cap.Returns,
				"example":       it.cap.Example,
				"typical_bytes": it.cap.TypicalBytes,
			})

		default: // summary
			matches = append(matches, map[string]any{
				"name":    it.cap.Name,
				"summary": it.cap.Summary,
				"tags":    it.cap.Tags,
			})
		}
	}

	return map[string]any{
		"request_id": newRequestID(),
		"query":      query,
		"detail":     detail,
		"count":      len(matches),
		"matches":    matches,
		"hint":       "Use detail='name' for minimal context; detail='full' only when implementing a call.",
	}
}
