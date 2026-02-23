package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer(
		"open-notebook-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
	)
	client := NewAPIClient()

	registerTools(s, client)

	transport := strings.TrimSpace(strings.ToLower(os.Getenv("MCP_TRANSPORT")))
	if transport == "" {
		transport = "stdio"
	}

	switch transport {
	case "stdio":
		if err := server.ServeStdio(s); err != nil {
			log.Fatalf("stdio server error: %v", err)
		}
	case "streamable-http":
		host := envOr("HOST", "127.0.0.1")
		port := envOr("PORT", "8000")
		path := envOr("MCP_PATH", "/mcp")
		addr := fmt.Sprintf("%s:%s", host, port)
		log.Printf("Starting streamable-http server on %s%s", addr, path)

		httpServer := server.NewStreamableHTTPServer(s,
			server.WithEndpointPath(path),
		)
		if err := httpServer.Start(addr); err != nil {
			log.Fatalf("http server error: %v", err)
		}
	default:
		log.Fatalf("unsupported transport: %s", transport)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// registerTools wires every tool into the MCP server.
func registerTools(s *server.MCPServer, api *APIClient) {
	// ---- Meta ----
	s.AddTool(toolDef("search_capabilities",
		"Search tools exposed by this server with progressive detail levels.",
		mcp.WithString("query", mcp.Description("Search query to filter tools")),
		mcp.WithString("detail", mcp.Description("Level of detail: name, summary, full"), mcp.Enum("name", "summary", "full")),
		mcp.WithNumber("limit", mcp.Description("Maximum results (1-50)")),
	), handleSearchCapabilities)

	// ---- Notebooks ----
	s.AddTool(toolDef("list_notebooks",
		"Get all notebooks with optional filtering and ordering.",
		mcp.WithBoolean("archived", mcp.Description("Filter by archived status")),
		mcp.WithString("order_by", mcp.Description("Order field and direction, e.g. 'updated desc'")),
		mcp.WithNumber("limit", mcp.Description("Maximum results (1-100)")),
	), notebookList(api))

	s.AddTool(toolDef("get_notebook",
		"Get a specific notebook by ID.",
		mcp.WithString("notebook_id", mcp.Required(), mcp.Description("Notebook ID")),
	), simpleGet[NotebookResponse](api, "/api/notebooks/%s", "notebook_id", "notebook"))

	s.AddTool(toolDef("create_notebook",
		"Create a new notebook.",
		mcp.WithString("name", mcp.Required(), mcp.Description("Notebook name")),
		mcp.WithString("description", mcp.Description("Optional description")),
	), bodyPost(api, "/api/notebooks", "notebook", "name", "description"))

	s.AddTool(toolDef("update_notebook",
		"Update a notebook.",
		mcp.WithString("notebook_id", mcp.Required(), mcp.Description("Notebook ID")),
		mcp.WithString("name", mcp.Description("New name")),
		mcp.WithString("description", mcp.Description("New description")),
		mcp.WithBoolean("archived", mcp.Description("Archived status")),
	), notebookUpdate(api))

	s.AddTool(toolDef("delete_notebook",
		"Delete a notebook.",
		mcp.WithString("notebook_id", mcp.Required(), mcp.Description("Notebook ID")),
	), simpleDelete(api, "/api/notebooks/%s", "notebook_id"))

	// ---- Sources ----
	s.AddTool(toolDef("list_sources",
		"Get all sources with optional filtering.",
		mcp.WithString("notebook_id", mcp.Description("Filter by notebook ID")),
		mcp.WithNumber("limit", mcp.Description("Maximum results (1-100)")),
		mcp.WithNumber("offset", mcp.Description("Pagination offset")),
	), paramList[SourceListItem](api, "/api/sources", "sources", func(req mcp.CallToolRequest) map[string]string {
		p := map[string]string{
			"limit":  strconv.Itoa(clamp(req.GetInt("limit", 20), 1, maxLimit)),
			"offset": strconv.Itoa(req.GetInt("offset", 0)),
		}
		if _, ok := req.GetArguments()["notebook_id"]; ok {
			p["notebook_id"] = req.GetString("notebook_id", "")
		}
		return p
	}))

	s.AddTool(toolDef("get_source",
		"Get a specific source by ID.",
		mcp.WithString("source_id", mcp.Required(), mcp.Description("Source ID")),
	), simpleGet[SourceResponse](api, "/api/sources/%s", "source_id", "source"))

	s.AddTool(toolDef("create_source",
		"Create a new source (link, upload, or text).",
		mcp.WithString("notebook_id", mcp.Required(), mcp.Description("Notebook ID")),
		mcp.WithString("type", mcp.Required(), mcp.Description("Source type: link, upload, text")),
		mcp.WithString("url", mcp.Description("URL for link sources")),
		mcp.WithString("title", mcp.Description("Optional title")),
		mcp.WithBoolean("embed", mcp.Description("Generate embeddings (default true)")),
	), sourceCreate(api))

	s.AddTool(toolDef("update_source",
		"Update a source.",
		mcp.WithString("source_id", mcp.Required(), mcp.Description("Source ID")),
		mcp.WithString("title", mcp.Description("New title")),
	), sourceUpdate(api))

	s.AddTool(toolDef("delete_source",
		"Delete a source.",
		mcp.WithString("source_id", mcp.Required(), mcp.Description("Source ID")),
	), simpleDelete(api, "/api/sources/%s", "source_id"))

	// ---- Notes ----
	s.AddTool(toolDef("list_notes",
		"Get all notes with optional filtering.",
		mcp.WithString("notebook_id", mcp.Description("Filter by notebook ID")),
		mcp.WithNumber("limit", mcp.Description("Maximum results (1-100)")),
		mcp.WithNumber("offset", mcp.Description("Pagination offset")),
	), paramList[NoteResponse](api, "/api/notes", "notes", func(req mcp.CallToolRequest) map[string]string {
		p := map[string]string{
			"limit":  strconv.Itoa(clamp(req.GetInt("limit", 20), 1, maxLimit)),
			"offset": strconv.Itoa(req.GetInt("offset", 0)),
		}
		if _, ok := req.GetArguments()["notebook_id"]; ok {
			p["notebook_id"] = req.GetString("notebook_id", "")
		}
		return p
	}))

	s.AddTool(toolDef("get_note",
		"Get a specific note by ID.",
		mcp.WithString("note_id", mcp.Required(), mcp.Description("Note ID")),
	), simpleGet[NoteResponse](api, "/api/notes/%s", "note_id", "note"))

	s.AddTool(toolDef("create_note",
		"Create a new note.",
		mcp.WithString("notebook_id", mcp.Required(), mcp.Description("Notebook ID")),
		mcp.WithString("title", mcp.Required(), mcp.Description("Note title")),
		mcp.WithString("content", mcp.Required(), mcp.Description("Note content")),
	), noteCreate(api))

	s.AddTool(toolDef("update_note",
		"Update a note.",
		mcp.WithString("note_id", mcp.Required(), mcp.Description("Note ID")),
		mcp.WithString("title", mcp.Description("New title")),
		mcp.WithString("content", mcp.Description("New content")),
	), noteUpdate(api))

	s.AddTool(toolDef("delete_note",
		"Delete a note.",
		mcp.WithString("note_id", mcp.Required(), mcp.Description("Note ID")),
	), simpleDelete(api, "/api/notes/%s", "note_id"))

	// ---- Search ----
	s.AddTool(toolDef("search",
		"Search content using vector or text search.",
		mcp.WithString("query", mcp.Required(), mcp.Description("Search query")),
		mcp.WithString("type", mcp.Description("Search type: vector or text"), mcp.Enum("vector", "text")),
		mcp.WithString("notebook_id", mcp.Description("Limit search to notebook")),
		mcp.WithNumber("limit", mcp.Description("Maximum results (1-50)")),
	), searchHandler(api))

	s.AddTool(toolDef("ask_question",
		"Ask a question about your content with detailed control.",
		mcp.WithString("question", mcp.Required(), mcp.Description("Question to ask")),
		mcp.WithString("strategy_model", mcp.Required(), mcp.Description("Model ID for strategy")),
		mcp.WithString("answer_model", mcp.Required(), mcp.Description("Model ID for answering")),
		mcp.WithString("final_answer_model", mcp.Required(), mcp.Description("Model ID for final synthesis")),
		mcp.WithString("notebook_id", mcp.Description("Limit context to notebook")),
	), askHandler(api, "/api/search/ask"))

	s.AddTool(toolDef("ask_simple",
		"Ask a question about your content with simplified interface.",
		mcp.WithString("question", mcp.Required(), mcp.Description("Question to ask")),
		mcp.WithString("strategy_model", mcp.Required(), mcp.Description("Model ID for strategy")),
		mcp.WithString("answer_model", mcp.Required(), mcp.Description("Model ID for answering")),
		mcp.WithString("final_answer_model", mcp.Required(), mcp.Description("Model ID for final synthesis")),
		mcp.WithString("notebook_id", mcp.Description("Limit context to notebook")),
	), askHandler(api, "/api/search/ask/simple"))

	// ---- Models ----
	s.AddTool(toolDef("list_models",
		"Get all configured AI models.",
		mcp.WithNumber("limit", mcp.Description("Maximum results (1-100)")),
	), modelList(api))

	s.AddTool(toolDef("get_model",
		"Get a specific model by ID.",
		mcp.WithString("model_id", mcp.Required(), mcp.Description("Model ID")),
	), simpleGet[ModelResponse](api, "/api/models/%s", "model_id", "model"))

	s.AddTool(toolDef("create_model",
		"Create a new AI model configuration.",
		mcp.WithString("name", mcp.Required(), mcp.Description("Model name")),
		mcp.WithString("provider", mcp.Required(), mcp.Description("Provider (openai, anthropic, ...)")),
		mcp.WithString("type", mcp.Required(), mcp.Description("Model type (language, embedding)")),
	), bodyPost(api, "/api/models", "model", "name", "provider", "type"))

	s.AddTool(toolDef("delete_model",
		"Delete a model configuration.",
		mcp.WithString("model_id", mcp.Required(), mcp.Description("Model ID")),
	), simpleDelete(api, "/api/models/%s", "model_id"))

	s.AddTool(toolDef("get_default_models",
		"Get default model configurations.",
	), func(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		data, err := getTyped[DefaultModelsResponse](api, "/api/models/defaults")
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("defaults", data), nil
	})

	// ---- Chat ----
	s.AddTool(toolDef("list_chat_sessions",
		"Get all chat sessions with optional filtering.",
		mcp.WithString("notebook_id", mcp.Description("Filter by notebook ID")),
		mcp.WithNumber("limit", mcp.Description("Maximum results (1-100)")),
	), chatSessionList(api))

	s.AddTool(toolDef("create_chat_session",
		"Create a new chat session.",
		mcp.WithString("notebook_id", mcp.Required(), mcp.Description("Notebook ID")),
		mcp.WithString("title", mcp.Required(), mcp.Description("Session title")),
	), bodyPost(api, "/api/chat/sessions", "session", "notebook_id", "title"))

	s.AddTool(toolDef("get_chat_session",
		"Get a specific chat session by ID.",
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Session ID")),
	), func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := req.GetString("session_id", "")
		if id == "" {
			return errResult("session_id is required"), nil
		}
		data, err := getTyped[ChatSessionWithMessages](api, fmt.Sprintf("/api/chat/sessions/%s", id))
		if err != nil {
			return errResult(err.Error()), nil
		}
		data.Messages = cleanMessages(data.Messages)
		return wrapResult("session", data), nil
	})

	s.AddTool(toolDef("update_chat_session",
		"Update a chat session.",
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Session ID")),
		mcp.WithString("title", mcp.Description("New title")),
	), chatSessionUpdate(api))

	s.AddTool(toolDef("delete_chat_session",
		"Delete a chat session.",
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Session ID")),
	), simpleDelete(api, "/api/chat/sessions/%s", "session_id"))

	s.AddTool(toolDef("execute_chat",
		"Send a message in a chat session.",
		mcp.WithString("session_id", mcp.Required(), mcp.Description("Session ID")),
		mcp.WithString("message", mcp.Required(), mcp.Description("Message to send")),
	), chatExecute(api))

	s.AddTool(toolDef("get_chat_context",
		"Build context for a chat conversation.",
		mcp.WithString("notebook_id", mcp.Required(), mcp.Description("Notebook ID")),
	), chatContext(api))

	// ---- Settings ----
	s.AddTool(toolDef("get_settings",
		"Get application settings.",
	), func(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		data, err := getTyped[SettingsResponse](api, "/api/settings")
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("settings", data), nil
	})

	s.AddTool(toolDef("update_settings",
		"Update application settings.",
	), func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		settings := mcp.ParseStringMap(req, "settings", nil)
		if settings == nil {
			settings = make(map[string]any)
			for k, v := range req.GetArguments() {
				settings[k] = v
			}
		}
		data, err := putTyped[SettingsResponse](api, "/api/settings", WithBody(settings))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("settings", data), nil
	})
}

// --- Tool definition shorthand ------------------------------------------

func toolDef(name, desc string, props ...mcp.ToolOption) mcp.Tool {
	return mcp.NewTool(name, mcp.WithDescription(desc), mcp.WithToolAnnotation(mcp.ToolAnnotation{
		Title: name,
	}), func() mcp.ToolOption {
		// Combine property options
		return func(t *mcp.Tool) {
			for _, p := range props {
				p(t)
			}
		}
	}())
}

// --- Reusable handler factories (DRY) -----------------------------------

// handleSearchCapabilities is the meta discovery tool.
func handleSearchCapabilities(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query := req.GetString("query", "")
	detail := req.GetString("detail", "")
	limit := req.GetInt("limit", 20)
	return jsonText(SearchCapabilities(query, detail, limit)), nil
}

// simpleGet creates a handler that GETs /endpoint/{id}.
func simpleGet[T any](api *APIClient, pathFmt, idKey, resultKey string) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := req.GetString(idKey, "")
		if id == "" {
			return errResult(idKey + " is required"), nil
		}
		data, err := getTyped[T](api, fmt.Sprintf(pathFmt, id))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult(resultKey, data), nil
	}
}

// simpleDelete creates a handler that DELETEs /endpoint/{id}.
func simpleDelete(api *APIClient, pathFmt, idKey string) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := req.GetString(idKey, "")
		if id == "" {
			return errResult(idKey + " is required"), nil
		}
		data, err := deleteTyped[SuccessResponse](api, fmt.Sprintf(pathFmt, id))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("result", data), nil
	}
}

// bodyPost creates a handler that POSTs a JSON body built from named string args.
func bodyPost(api *APIClient, endpoint, resultKey string, fields ...string) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body := make(map[string]any)
		args := req.GetArguments()
		for _, f := range fields {
			if _, ok := args[f]; ok {
				body[f] = req.GetString(f, "")
			}
		}
		data, err := api.Post(endpoint, WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult(resultKey, data), nil
	}
}

// paramList creates a handler that GETs with query params and returns a typed list.
func paramList[T any](api *APIClient, endpoint, resultKey string, paramsFn func(mcp.CallToolRequest) map[string]string) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		list, err := getList[T](api, endpoint, WithParams(paramsFn(req)))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapListResult(resultKey, list, len(list)), nil
	}
}

// --- Specific handlers (where generic factories don't fit) ---------------

func notebookList(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		limit := clamp(req.GetInt("limit", 20), 1, maxLimit)
		params := map[string]string{
			"order_by": req.GetString("order_by", ""),
		}
		if params["order_by"] == "" {
			params["order_by"] = "updated desc"
		}
		if _, ok := req.GetArguments()["archived"]; ok {
			params["archived"] = strconv.FormatBool(req.GetBool("archived", false))
		}
		list, err := getList[NotebookResponse](api, "/api/notebooks", WithParams(params))
		if err != nil {
			return errResult(err.Error()), nil
		}
		if len(list) > limit {
			list = list[:limit]
		}
		return wrapListResult("notebooks", list, len(list)), nil
	}
}

func notebookUpdate(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := req.GetString("notebook_id", "")
		if id == "" {
			return errResult("notebook_id is required"), nil
		}
		body := NotebookUpdate{}
		args := req.GetArguments()
		if _, ok := args["name"]; ok {
			s := req.GetString("name", "")
			body.Name = &s
		}
		if _, ok := args["description"]; ok {
			s := req.GetString("description", "")
			body.Description = &s
		}
		if _, ok := args["archived"]; ok {
			b := req.GetBool("archived", false)
			body.Archived = &b
		}
		data, err := putTyped[NotebookResponse](api, fmt.Sprintf("/api/notebooks/%s", id), WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("notebook", data), nil
	}
}

func sourceCreate(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		nbID := req.GetString("notebook_id", "")
		body := SourceCreate{
			NotebookID: &nbID,
			Type:       req.GetString("type", ""),
			Embed:      true,
		}
		args := req.GetArguments()
		if _, ok := args["url"]; ok {
			s := req.GetString("url", "")
			body.URL = &s
		}
		if _, ok := args["title"]; ok {
			s := req.GetString("title", "")
			body.Title = &s
		}
		if _, ok := args["embed"]; ok {
			body.Embed = req.GetBool("embed", true)
		}
		data, err := postTyped[SourceResponse](api, "/api/sources/json", WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("source", data), nil
	}
}

func sourceUpdate(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := req.GetString("source_id", "")
		if id == "" {
			return errResult("source_id is required"), nil
		}
		body := SourceUpdate{}
		if _, ok := req.GetArguments()["title"]; ok {
			s := req.GetString("title", "")
			body.Title = &s
		}
		if v := req.GetStringSlice("topics", nil); v != nil {
			body.Topics = v
		}
		data, err := putTyped[SourceResponse](api, fmt.Sprintf("/api/sources/%s", id), WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("source", data), nil
	}
}

func noteCreate(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		nbID := req.GetString("notebook_id", "")
		title := req.GetString("title", "")
		body := NoteCreate{
			NotebookID: &nbID,
			Title:      &title,
			Content:    req.GetString("content", ""),
		}
		data, err := postTyped[NoteResponse](api, "/api/notes", WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("note", data), nil
	}
}

func noteUpdate(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := req.GetString("note_id", "")
		if id == "" {
			return errResult("note_id is required"), nil
		}
		body := NoteUpdate{}
		args := req.GetArguments()
		if _, ok := args["title"]; ok {
			s := req.GetString("title", "")
			body.Title = &s
		}
		if _, ok := args["content"]; ok {
			s := req.GetString("content", "")
			body.Content = &s
		}
		data, err := putTyped[NoteResponse](api, fmt.Sprintf("/api/notes/%s", id), WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("note", data), nil
	}
}

func searchHandler(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		searchType := req.GetString("type", "vector")
		if searchType == "" {
			searchType = "vector"
		}
		body := SearchRequest{
			Query: req.GetString("query", ""),
			Type:  searchType,
			Limit: clamp(req.GetInt("limit", 10), 1, 50),
		}
		if _, ok := req.GetArguments()["notebook_id"]; ok {
			s := req.GetString("notebook_id", "")
			body.NotebookID = &s
		}
		data, err := postTyped[SearchResponse](api, "/api/search", WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		data.Results = cleanSearchResults(data.Results)
		return wrapResult("results", data), nil
	}
}

func askHandler(api *APIClient, endpoint string) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body := AskRequest{
			Question:         req.GetString("question", ""),
			StrategyModel:    req.GetString("strategy_model", ""),
			AnswerModel:      req.GetString("answer_model", ""),
			FinalAnswerModel: req.GetString("final_answer_model", ""),
		}
		if _, ok := req.GetArguments()["notebook_id"]; ok {
			s := req.GetString("notebook_id", "")
			body.NotebookID = &s
		}
		data, err := postTyped[AskResponse](api, endpoint, WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		data.Answer = cleanMessageContent(data.Answer)
		return wrapResult("result", data), nil
	}
}

func modelList(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		limit := clamp(req.GetInt("limit", 50), 1, maxLimit)
		list, err := getList[ModelResponse](api, "/api/models")
		if err != nil {
			return errResult(err.Error()), nil
		}
		if len(list) > limit {
			list = list[:limit]
		}
		return wrapListResult("models", list, len(list)), nil
	}
}

func chatSessionList(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		limit := clamp(req.GetInt("limit", 20), 1, maxLimit)
		params := map[string]string{}
		if _, ok := req.GetArguments()["notebook_id"]; ok {
			params["notebook_id"] = req.GetString("notebook_id", "")
		}
		list, err := getList[ChatSessionResponse](api, "/api/chat/sessions", WithParams(params))
		if err != nil {
			return errResult(err.Error()), nil
		}
		if len(list) > limit {
			list = list[:limit]
		}
		return wrapListResult("sessions", list, len(list)), nil
	}
}

func chatSessionUpdate(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := req.GetString("session_id", "")
		if id == "" {
			return errResult("session_id is required"), nil
		}
		body := UpdateSessionRequest{}
		if _, ok := req.GetArguments()["title"]; ok {
			s := req.GetString("title", "")
			body.Title = &s
		}
		data, err := putTyped[ChatSessionResponse](api, fmt.Sprintf("/api/chat/sessions/%s", id), WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("session", data), nil
	}
}

func chatExecute(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body := ExecuteChatRequest{
			SessionID: req.GetString("session_id", ""),
			Message:   req.GetString("message", ""),
		}
		if v := mcp.ParseStringMap(req, "context", nil); v != nil {
			body.Context = v
		}
		data, err := postTyped[ExecuteChatResponse](api, "/api/chat/execute", WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		data.Messages = cleanMessages(data.Messages)

		return wrapResult("response", data), nil
	}
}

func chatContext(api *APIClient) server.ToolHandlerFunc {
	return func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body := BuildContextRequest{
			NotebookID: req.GetString("notebook_id", ""),
		}
		if v := mcp.ParseStringMap(req, "context_config", nil); v != nil {
			body.ContextConfig = v
		}
		data, err := postTyped[BuildContextResponse](api, "/api/chat/context", WithBody(body))
		if err != nil {
			return errResult(err.Error()), nil
		}
		return wrapResult("context", data), nil
	}
}
