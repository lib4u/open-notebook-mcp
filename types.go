package main

import (
	"encoding/json"
	"strings"
)


// ---------------------------------------------------------------------------
// Types derived from Open Notebook OpenAPI spec.
// Only types used by the MCP server tools are included.
// ---------------------------------------------------------------------------

// --- Notebooks -------------------------------------------------------------

type NotebookResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Archived    bool   `json:"archived"`
	Created     string `json:"created"`
	Updated     string `json:"updated"`
	SourceCount int    `json:"source_count"`
	NoteCount   int    `json:"note_count"`
}

type NotebookCreate struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type NotebookUpdate struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Archived    *bool   `json:"archived,omitempty"`
}

type NotebookDeleteResponse struct {
	Message         string `json:"message"`
	DeletedNotes    int    `json:"deleted_notes"`
	DeletedSources  int    `json:"deleted_sources"`
	UnlinkedSources int    `json:"unlinked_sources"`
}

// --- Sources ---------------------------------------------------------------

type AssetModel struct {
	FilePath *string `json:"file_path,omitempty"`
	URL      *string `json:"url,omitempty"`
}

type SourceListItem struct {
	ID             string          `json:"id"`
	Title          *string         `json:"title"`
	Topics         []string        `json:"topics"`
	Asset          *AssetModel     `json:"asset,omitempty"`
	Embedded       bool            `json:"embedded"`
	EmbeddedChunks int             `json:"embedded_chunks"`
	InsightsCount  int             `json:"insights_count"`
	Created        string          `json:"created"`
	Updated        string          `json:"updated"`
	FileAvailable  *bool           `json:"file_available,omitempty"`
	CommandID      *string         `json:"command_id,omitempty"`
	Status         *string         `json:"status,omitempty"`
	ProcessingInfo map[string]any  `json:"processing_info,omitempty"`
}

type SourceResponse struct {
	ID             string         `json:"id"`
	Title          *string        `json:"title"`
	Topics         []string       `json:"topics"`
	Asset          *AssetModel    `json:"asset,omitempty"`
	FullText       *string        `json:"full_text,omitempty"`
	Embedded       bool           `json:"embedded"`
	EmbeddedChunks int            `json:"embedded_chunks"`
	FileAvailable  *bool          `json:"file_available,omitempty"`
	Created        string         `json:"created"`
	Updated        string         `json:"updated"`
	CommandID      *string        `json:"command_id,omitempty"`
	Status         *string        `json:"status,omitempty"`
	ProcessingInfo map[string]any `json:"processing_info,omitempty"`
	Notebooks      []string       `json:"notebooks,omitempty"`
}

type SourceCreate struct {
	NotebookID *string `json:"notebook_id,omitempty"`
	Type       string  `json:"type"`
	URL        *string `json:"url,omitempty"`
	Title      *string `json:"title,omitempty"`
	Embed      bool    `json:"embed"`
}

type SourceUpdate struct {
	Title  *string  `json:"title,omitempty"`
	Topics []string `json:"topics,omitempty"`
}

// --- Notes -----------------------------------------------------------------

type NoteResponse struct {
	ID       string  `json:"id"`
	Title    *string `json:"title"`
	Content  *string `json:"content"`
	NoteType *string `json:"note_type"`
	Created  string  `json:"created"`
	Updated  string  `json:"updated"`
}

type NoteCreate struct {
	NotebookID *string `json:"notebook_id,omitempty"`
	Title      *string `json:"title,omitempty"`
	Content    string  `json:"content"`
}

type NoteUpdate struct {
	Title    *string `json:"title,omitempty"`
	Content  *string `json:"content,omitempty"`
	NoteType *string `json:"note_type,omitempty"`
}

// --- Search ----------------------------------------------------------------

type SearchRequest struct {
	Query         string  `json:"query"`
	Type          string  `json:"type,omitempty"`
	Limit         int     `json:"limit,omitempty"`
	SearchSources bool    `json:"search_sources,omitempty"`
	SearchNotes   bool    `json:"search_notes,omitempty"`
	MinimumScore  float64 `json:"minimum_score,omitempty"`
	NotebookID    *string `json:"notebook_id,omitempty"`
}

type SearchResult struct {
	// Results are heterogeneous; keep as map.
}

type SearchResponse struct {
	Results    []map[string]any `json:"results"`
	TotalCount int              `json:"total_count"`
	SearchType string           `json:"search_type"`
}

type AskRequest struct {
	Question         string  `json:"question"`
	StrategyModel    string  `json:"strategy_model"`
	AnswerModel      string  `json:"answer_model"`
	FinalAnswerModel string  `json:"final_answer_model"`
	NotebookID       *string `json:"notebook_id,omitempty"`
}

type AskResponse struct {
	Answer   string `json:"answer"`
	Question string `json:"question"`
}

// --- Models ----------------------------------------------------------------

type ModelResponse struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Provider   string  `json:"provider"`
	Type       string  `json:"type"`
	Credential *string `json:"credential,omitempty"`
	Created    string  `json:"created"`
	Updated    string  `json:"updated"`
}

type ModelCreate struct {
	Name       string  `json:"name"`
	Provider   string  `json:"provider"`
	Type       string  `json:"type"`
	Credential *string `json:"credential,omitempty"`
}

type DefaultModelsResponse struct {
	DefaultChatModel            *string `json:"default_chat_model,omitempty"`
	DefaultTransformationModel  *string `json:"default_transformation_model,omitempty"`
	LargeContextModel           *string `json:"large_context_model,omitempty"`
	DefaultTextToSpeechModel    *string `json:"default_text_to_speech_model,omitempty"`
	DefaultSpeechToTextModel    *string `json:"default_speech_to_text_model,omitempty"`
	DefaultEmbeddingModel       *string `json:"default_embedding_model,omitempty"`
	DefaultToolsModel           *string `json:"default_tools_model,omitempty"`
}

// --- Chat ------------------------------------------------------------------

type ChatMessage struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`
	Content   string  `json:"content"`
	Timestamp *string `json:"timestamp,omitempty"`
}

type ChatSessionResponse struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	NotebookID    *string `json:"notebook_id,omitempty"`
	Created       string  `json:"created"`
	Updated       string  `json:"updated"`
	MessageCount  *int    `json:"message_count,omitempty"`
	ModelOverride *string `json:"model_override,omitempty"`
}

type ChatSessionWithMessages struct {
	ID            string        `json:"id"`
	Title         string        `json:"title"`
	NotebookID    *string       `json:"notebook_id,omitempty"`
	Created       string        `json:"created"`
	Updated       string        `json:"updated"`
	MessageCount  *int          `json:"message_count,omitempty"`
	ModelOverride *string       `json:"model_override,omitempty"`
	Messages      []ChatMessage `json:"messages,omitempty"`
}

type CreateSessionRequest struct {
	NotebookID    string  `json:"notebook_id"`
	Title         *string `json:"title,omitempty"`
	ModelOverride *string `json:"model_override,omitempty"`
}

type UpdateSessionRequest struct {
	Title         *string `json:"title,omitempty"`
	ModelOverride *string `json:"model_override,omitempty"`
}

type ExecuteChatRequest struct {
	SessionID     string         `json:"session_id"`
	Message       string         `json:"message"`
	Context       map[string]any `json:"context,omitempty"`
	ModelOverride *string        `json:"model_override,omitempty"`
}

type ExecuteChatResponse struct {
	SessionID string        `json:"session_id"`
	Messages  []ChatMessage `json:"messages"`
}

type BuildContextRequest struct {
	NotebookID    string         `json:"notebook_id"`
	ContextConfig map[string]any `json:"context_config,omitempty"`
}

type BuildContextResponse struct {
	Context    map[string]any `json:"context"`
	TokenCount int            `json:"token_count"`
	CharCount  int            `json:"char_count"`
}

// --- Settings --------------------------------------------------------------

type SettingsResponse struct {
	DefaultContentProcessingEngineDoc *string  `json:"default_content_processing_engine_doc,omitempty"`
	DefaultContentProcessingEngineURL *string  `json:"default_content_processing_engine_url,omitempty"`
	DefaultEmbeddingOption            *string  `json:"default_embedding_option,omitempty"`
	AutoDeleteFiles                   *string  `json:"auto_delete_files,omitempty"`
	YoutubePreferredLanguages         []string `json:"youtube_preferred_languages,omitempty"`
}

type SettingsUpdate = SettingsResponse // same shape

// --- Common ----------------------------------------------------------------

type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// --- Chat content helpers --------------------------------------------------

// contentBlock represents a single block in the chat content JSON array.
type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
	// extras is intentionally omitted so it gets stripped.
}

// cleanMessageContent extracts plain text from chat message content.
// The API may return content in two formats:
//
//  1. JSON:   [{"type":"text","text":"...","extras":{...}}]
//  2. Python: [{'type': 'text', 'text': '...', 'extras': {...}}]
//
// This function extracts and concatenates all "text" blocks, stripping extras.
// If content is already plain text, it is returned as-is.
func cleanMessageContent(content string) string {
	// Try standard JSON first.
	var blocks []contentBlock
	if err := json.Unmarshal([]byte(content), &blocks); err == nil {
		var sb strings.Builder
		for i, b := range blocks {
			if b.Type == "text" || b.Type == "" {
				if i > 0 && sb.Len() > 0 {
					sb.WriteString("\n")
				}
				sb.WriteString(b.Text)
			}
		}
		if sb.Len() > 0 {
			return sb.String()
		}
		return content
	}

	// Fallback: Python repr format with single quotes.
	// Look for pattern: 'text': '...' and extract the value,
	// stripping 'extras': {...} blocks.
	if !strings.Contains(content, "'text'") && !strings.Contains(content, "\"text\"") {
		return content
	}

	extracted := extractPythonTextField(content)
	if extracted != "" {
		return extracted
	}

	return content
}

// extractPythonTextField extracts the value of 'text' field from Python repr.
// Handles nested quotes and multi-line content.
func extractPythonTextField(s string) string {
	// Find 'text': ' or "text": " marker
	markers := []string{"'text': '", "'text': \"", "\"text\": '", "\"text\": \""}
	for _, marker := range markers {
		idx := strings.Index(s, marker)
		if idx == -1 {
			continue
		}
		start := idx + len(marker)
		quote := s[start-1] // closing quote character

		// Walk through the string, handling escaped quotes
		var sb strings.Builder
		i := start
		for i < len(s) {
			if s[i] == '\\' && i+1 < len(s) {
				// Escaped character — keep it
				sb.WriteByte(s[i])
				sb.WriteByte(s[i+1])
				i += 2
				continue
			}
			if s[i] == quote {
				// Found closing quote — check it's followed by , or }
				result := sb.String()
				// Unescape \\n → \n for readability
				result = strings.ReplaceAll(result, "\\n", "\n")
				result = strings.ReplaceAll(result, "\\t", "\t")
				return strings.TrimSpace(result)
			}
			sb.WriteByte(s[i])
			i++
		}
	}
	return ""
}

// cleanMessages processes a slice of ChatMessage, cleaning content in place.
func cleanMessages(msgs []ChatMessage) []ChatMessage {
	for i := range msgs {
		msgs[i].Content = cleanMessageContent(msgs[i].Content)
	}
	return msgs
}

// cleanSearchResults strips extras from matches and title in search results.
func cleanSearchResults(results []map[string]any) []map[string]any {
	for i, r := range results {
		// Clean title
		if title, ok := r["title"].(string); ok {
			results[i]["title"] = cleanMessageContent(title)
		}

		// Clean matches
		matches, ok := r["matches"]
		if !ok {
			continue
		}
		arr, ok := matches.([]any)
		if !ok {
			continue
		}
		cleaned := make([]string, 0, len(arr))
		for _, m := range arr {
			s, ok := m.(string)
			if !ok {
				continue
			}
			cleaned = append(cleaned, cleanMessageContent(s))
		}
		results[i]["matches"] = cleaned
	}
	return results
}

// cleanAPIErrorBody strips extras/signature data and truncates large embedded
// JSON from API error messages. Handles three cases:
//  1. Python/JSON arrays with extras: [{...extras...}] → extract text only
//  2. "Invalid json output:" with embedded JSON → truncate to summary
//  3. Any remaining body > 500 chars → truncate
func cleanAPIErrorBody(body string) string {
	// Case 1: try to clean [{...}] array with extras/signature.
	if start := strings.Index(body, "[{"); start != -1 {
		if end := strings.LastIndex(body, "}]"); end > start {
			jsonPart := body[start : end+2]
			cleaned := cleanMessageContent(jsonPart)
			if cleaned != jsonPart {
				prefix := strings.TrimSpace(body[:start])
				suffix := strings.TrimSpace(body[end+2:])
				result := prefix
				if result != "" {
					result += " "
				}
				result += cleaned
				if suffix != "" {
					result += " " + suffix
				}
				return result
			}
		}
	}

	// Case 2: "Invalid json output:" — strip the raw JSON dump.
	if idx := strings.Index(body, "Invalid json output:"); idx != -1 {
		prefix := strings.TrimSpace(body[:idx])
		return prefix + " Invalid json output (model returned unparseable response, try again)"
	}

	// Case 3: truncate very long error bodies.
	const maxLen = 500
	if len(body) > maxLen {
		return body[:maxLen] + "... (truncated)"
	}

	return body
}



