package main

import (
	"focus-mcp/mcp/focus"
	"focus-mcp/mcp/util"
	"log"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	f1 := focus.FocusMCP{}

	url := ":8080"

	server := mcp.NewServer(&mcp.Implementation{Name: "focus-mcp-server", Version: "v1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "AccountBilledCost", Description: "AWS account billed cost"}, f1.GetAccountBilledCost)
	mcp.AddTool(server, &mcp.Tool{Name: "AccountsWithCostLessThan", Description: "AWS accounts with cost less than"}, f1.GetAccountsWithCostLessThan)

	handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
		return server
	}, nil)

	handlerWithLogging := util.LoggingHandler(handler)

	log.Printf("MCP server listening on %s", url)
	log.Printf("Available tool: AccountBilledCost(accountid) ")

	// Start the HTTP server with logging handler.
	if err := http.ListenAndServe(url, handlerWithLogging); err != nil {
		log.Fatalf("Server failed: %v", err)
	}

	/*// Run the server over stdin/stdout, until the client disconnects
	if err := server.Run(context.Background(), &mcp.Stdio...{}); err != nil {
		log.Fatal(err)
	}*/
}
