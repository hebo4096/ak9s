package azure

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v4"
)

// GetCluster fetches a single cluster with maintenance configurations and extensions.
func (c *Client) GetCluster(ctx context.Context, sub Subscription, resourceGroup, clusterName string) (Cluster, error) {
	mcClient, err := armcontainerservice.NewManagedClustersClient(sub.ID, c.cred, nil)
	if err != nil {
		return Cluster{}, fmt.Errorf("create managed clusters client: %w", err)
	}
	resp, err := mcClient.Get(ctx, resourceGroup, clusterName, nil)
	if err != nil {
		return Cluster{}, fmt.Errorf("get cluster: %w", err)
	}

	cluster := mapCluster(&resp.ManagedCluster, sub)
	extensions, _ := c.listExtensions(ctx, sub.ID, cluster.ResourceGroup, cluster.Name)
	cluster.Extensions = extensions

	if cluster.ProvisioningState != "" && cluster.ProvisioningState != "Succeeded" {
		cluster.ProvisioningError = c.GetProvisioningError(ctx, sub.ID, cluster.ResourceID)
	}

	maint, err := c.listMaintenanceConfigurations(ctx, sub.ID, resourceGroup, clusterName)
	if err == nil {
		cluster.MaintenanceConfigs = maint
	}

	if mode := c.getNodeProvisioningMode(ctx, sub.ID, resourceGroup, clusterName); mode != "" {
		cluster.NodeProvisioningMode = mode
	}

	for i := range cluster.NodePools {
		pool := &cluster.NodePools[i]
		if up, err := c.GetAgentPoolUpgradeProfile(ctx, sub.ID, resourceGroup, clusterName, pool.Name); err == nil {
			pool.Upgrade = up
		}
		needsVMREST := pool.Type == "VirtualMachines" || (pool.VMSize == "" && pool.Count == 0)
		if needsVMREST {
			if rest, err := c.GetAgentPoolREST(ctx, sub.ID, resourceGroup, clusterName, pool.Name); err == nil {
				if pool.Type == "" {
					pool.Type = rest.Type
				}
				pool.ManualVMCounts = rest.ManualVMCounts
				pool.StatusVMCounts = rest.StatusVMCounts
			}
		}
	}

	return cluster, nil
}

func (c *Client) listMaintenanceConfigurations(ctx context.Context, subscriptionID, resourceGroup, clusterName string) ([]MaintenanceConfig, error) {
	client, err := armcontainerservice.NewMaintenanceConfigurationsClient(subscriptionID, c.cred, nil)
	if err != nil {
		return nil, err
	}
	var configs []*armcontainerservice.MaintenanceConfiguration
	pager := client.NewListByManagedClusterPager(resourceGroup, clusterName, nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		configs = append(configs, page.Value...)
	}
	return mapMaintenanceConfigs(configs), nil
}

// getNodeProvisioningMode reads NAP mode via REST (not exposed on stable SDK list types).
func (c *Client) getNodeProvisioningMode(ctx context.Context, subscriptionID, resourceGroup, clusterName string) string {
	token, err := c.cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{"https://management.azure.com/.default"},
	})
	if err != nil {
		return ""
	}
	apiURL := fmt.Sprintf(
		"https://management.azure.com/subscriptions/%s/resourceGroups/%s/providers/Microsoft.ContainerService/managedClusters/%s?api-version=2024-02-01",
		subscriptionID, resourceGroup, clusterName,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bearer "+token.Token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}
	var parsed struct {
		Properties struct {
			NodeProvisioningProfile *struct {
				Mode string `json:"mode"`
			} `json:"nodeProvisioningProfile"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ""
	}
	if parsed.Properties.NodeProvisioningProfile != nil {
		return parsed.Properties.NodeProvisioningProfile.Mode
	}
	return ""
}
