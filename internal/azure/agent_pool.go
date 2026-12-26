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

// VMSizeCount is one size/count pair for Virtual Machines node pools.
type VMSizeCount struct {
	Size  string
	Count int
}

// AgentPoolUpgradeInfo is upgrade metadata for one pool.
type AgentPoolUpgradeInfo struct {
	LatestNodeImageVersion string
	KubernetesUpgrades     []string
}

// AgentPoolREST enriches VM-type pools when the stable SDK omits fields.
type AgentPoolREST struct {
	Type string
	// ManualVMCounts is declared scale for VirtualMachines pools.
	ManualVMCounts []VMSizeCount
	// StatusVMCounts is observed node counts per size.
	StatusVMCounts []VMSizeCount
}

// GetAgentPoolUpgradeProfile fetches upgrade targets for a single agent pool.
func (c *Client) GetAgentPoolUpgradeProfile(ctx context.Context, subscriptionID, resourceGroup, clusterName, poolName string) (AgentPoolUpgradeInfo, error) {
	ap, err := armcontainerservice.NewAgentPoolsClient(subscriptionID, c.cred, nil)
	if err != nil {
		return AgentPoolUpgradeInfo{}, err
	}
	resp, err := ap.GetUpgradeProfile(ctx, resourceGroup, clusterName, poolName, nil)
	if err != nil {
		return AgentPoolUpgradeInfo{}, fmt.Errorf("agent pool upgrade profile: %w", err)
	}
	info := AgentPoolUpgradeInfo{}
	if resp.Properties != nil {
		info.LatestNodeImageVersion = deref(resp.Properties.LatestNodeImageVersion)
		for _, u := range resp.Properties.Upgrades {
			if u != nil && u.KubernetesVersion != nil {
				info.KubernetesUpgrades = append(info.KubernetesUpgrades, *u.KubernetesVersion)
			}
		}
	}
	return info, nil
}

// GetAgentPoolREST reads agent pool properties including VirtualMachines via REST.
func (c *Client) GetAgentPoolREST(ctx context.Context, subscriptionID, resourceGroup, clusterName, poolName string) (AgentPoolREST, error) {
	token, err := c.cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{"https://management.azure.com/.default"},
	})
	if err != nil {
		return AgentPoolREST{}, err
	}
	apiURL := fmt.Sprintf(
		"https://management.azure.com/subscriptions/%s/resourceGroups/%s/providers/Microsoft.ContainerService/managedClusters/%s/agentPools/%s?api-version=2024-09-02-preview",
		subscriptionID, resourceGroup, clusterName, poolName,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return AgentPoolREST{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return AgentPoolREST{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return AgentPoolREST{}, fmt.Errorf("agent pool REST %s: %s", resp.Status, string(body))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return AgentPoolREST{}, err
	}
	var parsed struct {
		Properties struct {
			Type                   string `json:"type"`
			VirtualMachinesProfile *struct {
				Scale *struct {
					Manual []struct {
						Size  string `json:"size"`
						Count int    `json:"count"`
					} `json:"manual"`
				} `json:"scale"`
			} `json:"virtualMachinesProfile"`
			VirtualMachineNodesStatus []struct {
				Size  string `json:"size"`
				Count int    `json:"count"`
			} `json:"virtualMachineNodesStatus"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return AgentPoolREST{}, err
	}
	out := AgentPoolREST{Type: parsed.Properties.Type}
	if parsed.Properties.VirtualMachinesProfile != nil &&
		parsed.Properties.VirtualMachinesProfile.Scale != nil {
		for _, m := range parsed.Properties.VirtualMachinesProfile.Scale.Manual {
			out.ManualVMCounts = append(out.ManualVMCounts, VMSizeCount{Size: m.Size, Count: m.Count})
		}
	}
	for _, s := range parsed.Properties.VirtualMachineNodesStatus {
		out.StatusVMCounts = append(out.StatusVMCounts, VMSizeCount{Size: s.Size, Count: s.Count})
	}
	return out, nil
}
