package focus

import (
	"context"
	"errors"
	"focus-mcp/mcp/util"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FocusMCPInput struct {
	AccountID string `json:"account_id" jsonschema:"the unique identifier for the account"`
	MinCost   int64  `json:"min_cost" jsonschema:"the minimum cost threshold"`
}

type Account struct {
	ID              string       `json:"id" jsonschema:"the unique identifier for the account"`
	Name            string       `json:"name" jsonschema:"the name of the account"`
	TotalBilledCost float64      `json:"billed_cost" jsonschema:"the total cost billed to the account"`
	RegionCosts     []RegionCost `json:"region_costs,omitempty" jsonschema:"the costs incurred in different regions"`
}

type RegionCost struct {
	Region     string  `json:"region" jsonschema:"the region of the cloud provider"`
	BilledCost float64 `json:"cost" jsonschema:"the cost incurred in this region"`
}

type Accounts struct {
	ListOfAccounts []Account `json:"accounts,omitempty" jsonschema:"list of accounts"`
}

type FocusMCP struct {
}

func (f FocusMCP) GetAccountBilledCost(ctx context.Context, req *mcp.CallToolRequest, input FocusMCPInput) (*mcp.CallToolResult, Account, error) {
	// Placeholder implementation

	if input.AccountID == "" {
		return util.WrapErrorAsCallToolResult(errors.New("account_id is required")), Account{}, nil
	}
	account := Account{
		ID:              input.AccountID,
		Name:            "Example Account",
		TotalBilledCost: 1234.56,
		RegionCosts: []RegionCost{
			{Region: "us-west-1", BilledCost: 567.89},
			{Region: "eu-central-1", BilledCost: 666.67},
		},
	}
	return nil, account, nil
}

func (f FocusMCP) GetAccountsWithCostLessThan(ctx context.Context, req *mcp.CallToolRequest, input FocusMCPInput) (*mcp.CallToolResult, Accounts, error) {
	if input.MinCost <= 0 {
		return util.WrapErrorAsCallToolResult(errors.New("account_id is required")), Accounts{}, nil
	}

	// Placeholder implementation
	accounts := []Account{
		{
			ID:              "acc-123",
			Name:            "Low Cost Account",
			TotalBilledCost: float64(input.MinCost) - 10,
			RegionCosts: []RegionCost{
				{Region: "us-west-1", BilledCost: float64(input.MinCost) - 10},
			},
		},
	}
	return nil, Accounts{ListOfAccounts: accounts}, nil
}
