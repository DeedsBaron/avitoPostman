package api_composition_storage

import (
	"context"
	"fmt"

	acsClient "AvitoPostman/internal/generated/rpc/clients/api_composition_storage"
	"AvitoPostman/internal/models"
)

type Client struct {
	client acsClient.Client
}

func New(client acsClient.Client) *Client {
	return &Client{client: client}
}

func (c *Client) GetApicoFileMappingByServiceName(ctx context.Context, serviceName string) (map[string]models.ApicoSchema, error) {
	resp, err := c.client.GetServiceSchema(ctx, &acsClient.GetServiceSchemaIn{
		AppName: serviceName,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get service schema: %w", err)
	}

	if resp == nil {
		return nil, fmt.Errorf("resp is nil")
	}

	if resp.ServiceSchema == nil {
		return nil, fmt.Errorf("для указанного сервиса апико схема не существует")
	}

	res := make(map[string]models.ApicoSchema, len(resp.ServiceSchema.Schema))

	for k, v := range resp.ServiceSchema.Schema {
		res[k] = models.ApicoSchema{
			Base64File: v,
		}
	}

	return res, nil
}
