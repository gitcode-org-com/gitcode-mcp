package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	
	"github.com/gitcode-org-com/gitcode-mcp/api"
)

// AddSearchTools 添加搜索相关工具到MCP服务器
func AddSearchTools(s *server.MCPServer, apiClient *api.GitCodeAPI) {
	// 搜索代码
	searchCodeTool := mcp.NewTool("search_code",
		mcp.WithDescription("搜索代码"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("搜索关键词"),
		),
	)
	s.AddTool(searchCodeTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, _ := request.Params.Arguments["query"].(string)
		
		results, err := apiClient.Search.SearchCode(query)
		if err != nil {
			return nil, fmt.Errorf("搜索代码失败: %w", err)
		}
		return FormatJSONResult(results)
	})
	
	// 搜索仓库
	searchReposTool := mcp.NewTool("search_repositories",
		mcp.WithDescription("搜索仓库"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("搜索关键词"),
		),
	)
	s.AddTool(searchReposTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, _ := request.Params.Arguments["query"].(string)
		
		results, err := apiClient.Search.SearchRepositories(query)
		if err != nil {
			return nil, fmt.Errorf("搜索仓库失败: %w", err)
		}
		return FormatJSONResult(results)
	})
	
	// 搜索Issues
	searchIssuesTool := mcp.NewTool("search_issues",
		mcp.WithDescription("搜索Issues，支持GitHub风格的搜索语法"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("搜索查询，使用GitHub风格的Issues搜索语法"),
		),
		mcp.WithString("owner",
			mcp.Description("仓库所有者（可选，与repo一起使用时自动添加repo:owner/repo到查询）"),
		),
		mcp.WithString("repo",
			mcp.Description("仓库名称（可选，与owner一起使用时自动添加repo:owner/repo到查询）"),
		),
		mcp.WithString("sort",
			mcp.Description("排序字段：comments, created, updated（默认按最佳匹配排序）"),
		),
		mcp.WithString("order",
			mcp.Description("排序顺序：asc 或 desc"),
		),
		mcp.WithNumber("page",
			mcp.Description("页码（从1开始）"),
		),
		mcp.WithNumber("per_page",
			mcp.Description("每页结果数量（1-100）"),
		),
	)
	s.AddTool(searchIssuesTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, _ := request.Params.Arguments["query"].(string)
		owner, _ := request.Params.Arguments["owner"].(string)
		repo, _ := request.Params.Arguments["repo"].(string)
		sort, _ := request.Params.Arguments["sort"].(string)
		order, _ := request.Params.Arguments["order"].(string)
		page, _ := request.Params.Arguments["page"].(float64)
		perPage, _ := request.Params.Arguments["per_page"].(float64)

		// 如果同时提供了owner和repo，自动添加repo:owner/repo到查询
		if owner != "" && repo != "" {
			query = fmt.Sprintf("%s repo:%s/%s", query, owner, repo)
		}

		options := &api.IssueSearchOptions{
			Sort:    sort,
			Order:   order,
			Page:    int(page),
			PerPage: int(perPage),
		}

		results, err := apiClient.Search.SearchIssuesAdvanced(query, options)
		if err != nil {
			return nil, fmt.Errorf("搜索Issues失败: %w", err)
		}
		return FormatJSONResult(results)
	})
	
	// 搜索用户
	searchUsersTool := mcp.NewTool("search_users",
		mcp.WithDescription("搜索用户"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("搜索关键词"),
		),
	)
	s.AddTool(searchUsersTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, _ := request.Params.Arguments["query"].(string)
		
		results, err := apiClient.Search.SearchUsers(query)
		if err != nil {
			return nil, fmt.Errorf("搜索用户失败: %w", err)
		}
		return FormatJSONResult(results)
	})
} 