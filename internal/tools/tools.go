package tools

import (
    "github.com/mitasych/obsidian-cli-mcp/internal/cli"
    
    "github.com/mark3labs/mcp-go/mcp"
    "github.com/mark3labs/mcp-go/server"
)

// RegisterAll registers all MCP tools on the given server.
func RegisterAll(s *server.MCPServer, exec cli.Executor) {
    s.AddTool(mcp.NewTool("note_read",
        mcp.WithDescription("Read the content of a note from the Obsidian vault"),
        mcp.WithString("fileOrPath", mcp.Description("Note name (resolved like wikilinks)")),
    ), noteReadHandler(exec))
    
    s.AddTool(mcp.NewTool("note_create",
        mcp.WithDescription("Create a new note in the Obsidian vault"),
        mcp.WithString("name", mcp.Required(), mcp.Description("File name for the new note")),
        mcp.WithString("path", mcp.Description("File path (alternative to name)")),
        mcp.WithString("content", mcp.Description("Initial note content")),
        mcp.WithString("template", mcp.Description("Template name to apply")),
        mcp.WithBoolean("overwrite", mcp.Description("Overwrite if file already exists")),
    ), noteCreateHandler(exec))
    
    s.AddTool(mcp.NewTool("note_append",
        mcp.WithDescription("Append content to an existing note"),
        mcp.WithString("file", mcp.Description("Note name (resolved like wikilinks)")),
        mcp.WithString("path", mcp.Description("Exact vault-relative path")),
        mcp.WithString("content", mcp.Required(), mcp.Description("Content to append")),
    ), noteAppendHandler(exec))
    
    s.AddTool(mcp.NewTool("note_prepend",
        mcp.WithDescription("Prepend content to an existing note"),
        mcp.WithString("file", mcp.Description("Note name (resolved like wikilinks)")),
        mcp.WithString("path", mcp.Description("Exact vault-relative path")),
        mcp.WithString("content", mcp.Required(), mcp.Description("Content to prepend")),
    ), notePrependHandler(exec))
    
    s.AddTool(mcp.NewTool("vault_search",
        mcp.WithDescription("Full-text search across the Obsidian vault. Returns results as JSON."),
        mcp.WithString("query", mcp.Required(), mcp.Description("Search query text")),
        mcp.WithString("path", mcp.Description("Limit search to a folder")),
        mcp.WithNumber("limit", mcp.Description("Maximum number of files to return")),
        mcp.WithBoolean("case", mcp.Description("Case-sensitive search")),
    ), vaultSearchHandler(exec))
    
    s.AddTool(mcp.NewTool("files_list",
        mcp.WithDescription("List files in the Obsidian vault"),
        mcp.WithString("folder", mcp.Description("Filter by folder path")),
    ), filesListHandler(exec))
    
    s.AddTool(mcp.NewTool("property_set",
        mcp.WithDescription("Set a frontmatter property on a note"),
        mcp.WithString("name", mcp.Required(), mcp.Description("Property name")),
        mcp.WithString("value", mcp.Required(), mcp.Description("Property value")),
        mcp.WithString("type", mcp.Description("Property type: text, list, number, checkbox, date, datetime")),
        mcp.WithString("file", mcp.Description("Note name (resolved like wikilinks)")),
        mcp.WithString("path", mcp.Description("Exact vault-relative path")),
    ), propertySetHandler(exec))
    
    s.AddTool(mcp.NewTool("tags_list",
        mcp.WithDescription("List tags in the Obsidian vault. Returns results as JSON."),
        mcp.WithString("file", mcp.Description("Show tags for a specific note name")),
        mcp.WithString("path", mcp.Description("Show tags for a specific path")),
        mcp.WithBoolean("counts", mcp.Description("Include tag occurrence counts")),
        mcp.WithBoolean("total", mcp.Description("Return only the tag count")),
    ), tagsListHandler(exec))
}
