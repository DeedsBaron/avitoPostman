package atlas

import (
	"context"
	"fmt"

	atlasClient "AvitoPostman/internal/generated/rpc/clients/atlas"
	"AvitoPostman/internal/models"
)

type Client struct {
	client atlasClient.Client
}

func New(client atlasClient.Client) *Client {
	return &Client{client: client}
}

func (c *Client) ListServices(ctx context.Context) ([]models.ServiceList, error) {
	resp, err := c.client.FindServices(ctx, &atlasClient.ServicesSelector{})
	if err != nil {
		return []models.ServiceList{}, fmt.Errorf("failed to get services list: %w", err)
	}

	if resp.Services == nil {
		return []models.ServiceList{}, fmt.Errorf("services list is empty")
	}

	res := make([]models.ServiceList, 0, len(*resp.Services))

	for i := range *resp.Services {
		res = append(res, models.ServiceList{
			Name: (*resp.Services)[i].Name,
		})
	}

	return res, nil
}
