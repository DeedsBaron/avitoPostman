package service_releases

import (
	"cURLito/internal/utils"
	"context"
	"fmt"
	"sort"

	sr "cURLito/internal/generated/rpc/clients/service_releases"
	"cURLito/internal/models"

	"github.com/AlekSi/pointer"
)

type Client struct {
	client sr.Client
}

func New(client sr.Client) *Client {
	return &Client{client: client}
}

func (c *Client) GetDeployedReleasesInfo(ctx context.Context, serviceName string, env string) ([]models.DeployedReleaseInfo, error) {
	resp, err := c.client.Find(ctx, &sr.FindIn{
		ServiceName: pointer.To(utils.AddServicePrefix(serviceName)),
		Environment: &env,
		Status:      pointer.To("deployed"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get service schema: %w", err)
	}

	if resp == nil {
		return nil, fmt.Errorf("resp is nil")
	}

	if resp.ReleaseList == nil {
		return nil, fmt.Errorf("resp.ReleaseList is nil")
	}

	res := make([]models.DeployedReleaseInfo, 0, len(resp.ReleaseList))

	uniqueNames := make(map[string]struct{}, len(resp.ReleaseList))

	for _, release := range resp.ReleaseList {
		if release.CustomReleaseOptions.NameSuffix != "" {
			if _, ok := uniqueNames[release.CustomReleaseOptions.NameSuffix]; ok {
				continue
			} else {
				uniqueNames[release.CustomReleaseOptions.NameSuffix] = struct{}{}
			}
		}
	}

	for k := range uniqueNames {
		res = append(res, models.DeployedReleaseInfo{
			Name: k,
		})
	}

	sort.Slice(res, func(i, j int) bool {
		return res[i].Name > res[j].Name
	})

	return res, nil
}
