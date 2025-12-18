package products

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/unicdev/mcp-server-shop/internal/client"
	"github.com/unicdev/mcp-server-shop/internal/mcp"
)

// ProductToolset is a toolset for products
type ProductToolset struct {
	reg        *mcp.Registry
	logger     *logrus.Logger
	restClient *client.RestClient
}

// NewProductToolset creates a new product toolset
func NewProductToolset(reg *mcp.Registry, restClient *client.RestClient, logger *logrus.Logger) *ProductToolset {
	pt := &ProductToolset{
		reg:        reg,
		restClient: restClient,
		logger:     logger,
	}

	pt.registerProductTools() // register all product-related tools

	return pt
}

// registerProductTools registers all product-related tools
func (r *ProductToolset) registerProductTools() {
	r.reg.Register(mcp.Tool{
		Name:        "list_products",
		Description: "List all available products from the store",
		InputSchema: mcp.InputSchema{
			Type: "object",
			Properties: map[string]mcp.Property{
				"limit": {
					Type:        "number",
					Description: "Maximum number of products to return (default: 20)",
				},
				"offset": {
					Type:        "number",
					Description: "Number of products to skip (default: 0)",
				},
			},
			Required: []string{},
		},
	}, r.handleListProducts)

}

// handleListProducts handles the list products tool
func (r *ProductToolset) handleListProducts(_ context.Context, args map[string]any) (mcp.CallToolResult, error) {
	limit := 20
	offset := 0

	if l, ok := args["limit"].(float64); ok {
		limit = int(l)
	}

	if o, ok := args["offset"].(float64); ok {
		offset = int(o)
	}

	params := map[string]string{
		"limit":  fmt.Sprintf("%d", limit),
		"offset": fmt.Sprintf("%d", offset),
	}

	response, err := r.restClient.Get("/products", params)
	if err != nil {
		return mcp.CallToolResult{}, fmt.Errorf("failed to fetch products: %w", err)
	}

	r.logger.WithField("response", string(response)).Info("Fetched products")

	var products ProductResponse
	if err := json.Unmarshal(response, &products); err != nil {
		return mcp.CallToolResult{}, fmt.Errorf("failed to parse products: %w", err)
	}

	resultText := fmt.Sprintf("Found %d products:\n\n", len(products.Data))
	for i, product := range products.Data {
		resultText += fmt.Sprintf("%d. %s\n", i+1, formatProduct(product))
	}

	return mcp.CallToolResult{
		Content: []mcp.Content{
			{
				Type: "text",
				Text: resultText,
			},
		},
	}, nil
}

// formatProduct formats a product for display
func formatProduct(product Product) string {
	name := product.Name
	price := product.Price
	id := product.Id

	return fmt.Sprintf("**%s** (ID: %d) - $%.2f", name, id, price)
}
