package azure

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v4"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/kubernetesconfiguration/armkubernetesconfiguration"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armsubscriptions"
)

// UserInfo represents the signed-in user.
type UserInfo struct {
	UPN      string
	Name     string
	TenantID string
}

// Subscription represents an Azure subscription.
type Subscription struct {
	ID       string
	Name     string
	TenantID string
}

// Cluster represents an AKS cluster with key properties.
type Cluster struct {
	Name                     string
	ResourceGroup            string
	ResourceID               string
	Location                 string
	SubscriptionID           string
	SubscriptionName         string
	KubernetesVersion        string
	ProvisioningState        string
	PowerState               string
	NodeCount                int
	FQDN                     string
	NetworkPlugin            string
	NetworkPolicy            string
	NetworkDataplane         string
	ServiceCIDR              string
	DNSServiceIP             string
	PodCIDR                  string
	SKU                      string
	Tier                     string
	Tags                     map[string]string
	NodePools                []NodePool
	Addons                   []string
	Extensions               []string
	ProvisioningError        string
	OutboundType             string
	UpgradeChannel           string
	NodeOSUpgradeChannel     string
	SupportPlan              string
	NodeProvisioningMode     string
	ClusterAutoscalerEnabled bool
	MaintenanceConfigs       []MaintenanceConfig
}

// NodePool represents an AKS node pool.
type NodePool struct {
	Name              string
	Type              string
	VMSize            string
	Count             int
	MinCount          int
	MaxCount          int
	Mode              string
	OSType            string
	OSSKU             string
	OSDiskType        string
	OSDiskSizeGB      int
	MaxPods           int
	PowerState        string
	ProvisioningState string
	K8sVersion        string
	VnetSubnet        string
	PodSubnet         string
	NodeImageVersion  string
	EnableAutoScaling bool
	AvailabilityZones []string
	ScaleSetPriority  string
	SpotMaxPrice      string
	ScaleDownMode     string
	MaxSurge          string
	NodeLabels        map[string]string
	NodeTaints        []string
	ManualVMCounts    []VMSizeCount
	StatusVMCounts    []VMSizeCount
	Upgrade           AgentPoolUpgradeInfo
}

// Client wraps Azure SDK clients for AKS management.
type Client struct {
	cred *azidentity.DefaultAzureCredential
}

// NewClient creates a new Azure client using DefaultAzureCredential.
func NewClient() (*Client, error) {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create credential: %w", err)
	}
	return &Client{cred: cred}, nil
}

// GetUserInfo extracts UPN and name from the Azure access token claims.
func (c *Client) GetUserInfo(ctx context.Context) UserInfo {
	token, err := c.cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{"https://management.azure.com/.default"},
	})
	if err != nil {
		return UserInfo{UPN: "unknown", Name: "unknown"}
	}
	claims := parseJWTClaims(token.Token)
	upn := claims["upn"]
	if upn == "" {
		upn = claims["unique_name"]
	}
	if upn == "" {
		upn = claims["preferred_username"]
	}
	name := claims["name"]
	if upn == "" {
		upn = "unknown"
	}
	if name == "" {
		name = "unknown"
	}
	tenantID := claims["tid"]
	return UserInfo{UPN: upn, Name: name, TenantID: tenantID}
}

func parseJWTClaims(token string) map[string]string {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil
	}
	payload := parts[1]
	// Add padding if needed
	switch len(payload) % 4 {
	case 2:
		payload += "=="
	case 3:
		payload += "="
	}
	data, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		return nil
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	result := make(map[string]string)
	for k, v := range raw {
		if s, ok := v.(string); ok {
			result[k] = s
		}
	}
	return result
}

// ListSubscriptions returns all accessible Azure subscriptions.
func (c *Client) ListSubscriptions(ctx context.Context) ([]Subscription, error) {
	client, err := armsubscriptions.NewClient(c.cred, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create subscriptions client: %w", err)
	}

	var subs []Subscription
	pager := client.NewListPager(nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list subscriptions: %w", err)
		}
		for _, s := range page.Value {
			tid := ""
			if s.TenantID != nil {
				tid = *s.TenantID
			}
			subs = append(subs, Subscription{
				ID:       deref(s.SubscriptionID),
				Name:     deref(s.DisplayName),
				TenantID: tid,
			})
		}
	}
	return subs, nil
}

// ListClusters returns all AKS clusters across all subscriptions.
func (c *Client) ListClusters(ctx context.Context, subscriptions []Subscription) ([]Cluster, error) {
	var clusters []Cluster
	var errs []error

	for _, sub := range subscriptions {
		subClusters, err := c.listClustersInSubscription(ctx, sub)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", sub.Name, err))
			continue
		}
		clusters = append(clusters, subClusters...)
	}
	if len(clusters) == 0 && len(errs) > 0 {
		return nil, fmt.Errorf("list clusters failed: %w", errors.Join(errs...))
	}
	return clusters, nil
}

// StartCluster starts a stopped AKS cluster.
func (c *Client) StartCluster(ctx context.Context, subscriptionID, resourceGroup, clusterName string) error {
	client, err := armcontainerservice.NewManagedClustersClient(subscriptionID, c.cred, nil)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	poller, err := client.BeginStart(ctx, resourceGroup, clusterName, nil)
	if err != nil {
		return fmt.Errorf("failed to start cluster: %w", err)
	}
	_, err = poller.PollUntilDone(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed waiting for cluster start: %w", err)
	}
	return nil
}

// StopCluster stops a running AKS cluster.
func (c *Client) StopCluster(ctx context.Context, subscriptionID, resourceGroup, clusterName string) error {
	client, err := armcontainerservice.NewManagedClustersClient(subscriptionID, c.cred, nil)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	poller, err := client.BeginStop(ctx, resourceGroup, clusterName, nil)
	if err != nil {
		return fmt.Errorf("failed to stop cluster: %w", err)
	}
	_, err = poller.PollUntilDone(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed waiting for cluster stop: %w", err)
	}
	return nil
}

// DeleteCluster deletes an AKS cluster.
func (c *Client) DeleteCluster(ctx context.Context, subscriptionID, resourceGroup, clusterName string) error {
	client, err := armcontainerservice.NewManagedClustersClient(subscriptionID, c.cred, nil)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	poller, err := client.BeginDelete(ctx, resourceGroup, clusterName, nil)
	if err != nil {
		return fmt.Errorf("failed to delete cluster: %w", err)
	}
	_, err = poller.PollUntilDone(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed waiting for cluster deletion: %w", err)
	}
	return nil
}

// DeleteResourceGroup deletes an Azure resource group.
func (c *Client) DeleteResourceGroup(ctx context.Context, subscriptionID, resourceGroup string) error {
	client, err := armresources.NewResourceGroupsClient(subscriptionID, c.cred, nil)
	if err != nil {
		return fmt.Errorf("failed to create resource groups client: %w", err)
	}
	poller, err := client.BeginDelete(ctx, resourceGroup, nil)
	if err != nil {
		return fmt.Errorf("failed to delete resource group: %w", err)
	}
	_, err = poller.PollUntilDone(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed waiting for resource group deletion: %w", err)
	}
	return nil
}

func (c *Client) listClustersInSubscription(ctx context.Context, sub Subscription) ([]Cluster, error) {
	client, err := armcontainerservice.NewManagedClustersClient(sub.ID, c.cred, nil)
	if err != nil {
		return nil, err
	}

	var clusters []Cluster
	pager := client.NewListPager(nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, mc := range page.Value {
			cluster := mapCluster(mc, sub)
			// Fetch extensions for this cluster
			extensions, _ := c.listExtensions(ctx, sub.ID, cluster.ResourceGroup, cluster.Name)
			cluster.Extensions = extensions
			// For non-Succeeded clusters, re-fetch via Get API for latest state
			if cluster.ProvisioningState != "" && cluster.ProvisioningState != "Succeeded" {
				if latest, err := client.Get(ctx, cluster.ResourceGroup, cluster.Name, nil); err == nil {
					cluster = mapCluster(&latest.ManagedCluster, sub)
					cluster.Extensions = extensions
				}
				cluster.ProvisioningError = c.GetProvisioningError(ctx, sub.ID, cluster.ResourceID)
			}
			clusters = append(clusters, cluster)
		}
	}
	return clusters, nil
}

func (c *Client) listExtensions(ctx context.Context, subscriptionID, resourceGroup, clusterName string) ([]string, error) {
	client, err := armkubernetesconfiguration.NewExtensionsClient(subscriptionID, c.cred, nil)
	if err != nil {
		return nil, err
	}

	var extensions []string
	pager := client.NewListPager(resourceGroup, "Microsoft.ContainerService", "managedClusters", clusterName, nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return extensions, nil // silently ignore errors
		}
		for _, ext := range page.Value {
			if ext.Name != nil {
				extensions = append(extensions, *ext.Name)
			}
		}
	}
	return extensions, nil
}

// GetProvisioningError queries the AKS operations API for the most recent failed operation
// on the given cluster and returns the error message.
func (c *Client) GetProvisioningError(ctx context.Context, subscriptionID, resourceID string) string {
	token, err := c.cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{"https://management.azure.com/.default"},
	})
	if err != nil {
		return ""
	}

	apiURL := fmt.Sprintf("https://management.azure.com%s/operations?api-version=2024-02-01", resourceID)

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

	var result struct {
		Value []struct {
			Status string `json:"status"`
			Error  struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		} `json:"value"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return ""
	}

	// Find the most recent failed operation (first in the list)
	for _, op := range result.Value {
		if op.Status == "Failed" && op.Error.Message != "" {
			if op.Error.Code != "" {
				return fmt.Sprintf("[%s] %s", op.Error.Code, op.Error.Message)
			}
			return op.Error.Message
		}
	}

	return ""
}

func mapCluster(mc *armcontainerservice.ManagedCluster, sub Subscription) Cluster {
	c := Cluster{
		Name:             deref(mc.Name),
		Location:         deref(mc.Location),
		SubscriptionID:   sub.ID,
		SubscriptionName: sub.Name,
	}

	// Extract resource group from ID
	if mc.ID != nil {
		c.ResourceID = deref(mc.ID)
		c.ResourceGroup = extractResourceGroup(c.ResourceID)
	}

	if mc.Properties != nil {
		props := mc.Properties
		c.KubernetesVersion = deref(props.CurrentKubernetesVersion)
		if c.KubernetesVersion == "" {
			c.KubernetesVersion = deref(props.KubernetesVersion)
		}
		c.ProvisioningState = deref(props.ProvisioningState)
		c.FQDN = deref(props.Fqdn)

		if props.PowerState != nil && props.PowerState.Code != nil {
			c.PowerState = string(*props.PowerState.Code)
		}

		if props.AutoUpgradeProfile != nil {
			if props.AutoUpgradeProfile.UpgradeChannel != nil {
				c.UpgradeChannel = string(*props.AutoUpgradeProfile.UpgradeChannel)
			}
			if props.AutoUpgradeProfile.NodeOSUpgradeChannel != nil {
				c.NodeOSUpgradeChannel = string(*props.AutoUpgradeProfile.NodeOSUpgradeChannel)
			}
		}

		if props.SupportPlan != nil {
			c.SupportPlan = string(*props.SupportPlan)
		}

		if props.NetworkProfile != nil {
			np := props.NetworkProfile
			if np.OutboundType != nil {
				c.OutboundType = string(*np.OutboundType)
			}
			if np.NetworkPlugin != nil {
				c.NetworkPlugin = string(*np.NetworkPlugin)
			}
			if np.NetworkPolicy != nil {
				c.NetworkPolicy = string(*np.NetworkPolicy)
			}
			if np.NetworkDataplane != nil {
				c.NetworkDataplane = string(*np.NetworkDataplane)
			}
			c.ServiceCIDR = deref(np.ServiceCidr)
			c.DNSServiceIP = deref(np.DNSServiceIP)
			c.PodCIDR = deref(np.PodCidr)
		}

		if props.AgentPoolProfiles != nil {
			for _, pool := range props.AgentPoolProfiles {
				np := NodePool{
					Name:   deref(pool.Name),
					VMSize: deref(pool.VMSize),
				}
				if pool.Type != nil {
					np.Type = string(*pool.Type)
				}
				np.ProvisioningState = deref(pool.ProvisioningState)
				if pool.OSSKU != nil {
					np.OSSKU = string(*pool.OSSKU)
				}
				if pool.OSDiskType != nil {
					np.OSDiskType = string(*pool.OSDiskType)
				}
				if pool.MaxPods != nil {
					np.MaxPods = int(*pool.MaxPods)
				}
				if pool.AvailabilityZones != nil {
					for _, z := range pool.AvailabilityZones {
						np.AvailabilityZones = append(np.AvailabilityZones, deref(z))
					}
				}
				if pool.ScaleSetPriority != nil {
					np.ScaleSetPriority = string(*pool.ScaleSetPriority)
				}
				if pool.SpotMaxPrice != nil {
					np.SpotMaxPrice = fmt.Sprintf("%g", *pool.SpotMaxPrice)
				}
				if pool.ScaleDownMode != nil {
					np.ScaleDownMode = string(*pool.ScaleDownMode)
				}
				if pool.UpgradeSettings != nil && pool.UpgradeSettings.MaxSurge != nil {
					np.MaxSurge = *pool.UpgradeSettings.MaxSurge
				}
				if pool.NodeLabels != nil {
					np.NodeLabels = make(map[string]string)
					for k, v := range pool.NodeLabels {
						np.NodeLabels[k] = deref(v)
					}
				}
				if pool.NodeTaints != nil {
					for _, t := range pool.NodeTaints {
						np.NodeTaints = append(np.NodeTaints, deref(t))
					}
				}
				if pool.EnableAutoScaling != nil && *pool.EnableAutoScaling {
					np.EnableAutoScaling = true
					c.ClusterAutoscalerEnabled = true
				}
				np.NodeImageVersion = deref(pool.NodeImageVersion)
				if pool.Count != nil {
					np.Count = int(*pool.Count)
					c.NodeCount += np.Count
				}
				if pool.MinCount != nil {
					np.MinCount = int(*pool.MinCount)
				}
				if pool.MaxCount != nil {
					np.MaxCount = int(*pool.MaxCount)
				}
				if pool.Mode != nil {
					np.Mode = string(*pool.Mode)
				}
				if pool.OSType != nil {
					np.OSType = string(*pool.OSType)
				}
				if pool.OSDiskSizeGB != nil {
					np.OSDiskSizeGB = int(*pool.OSDiskSizeGB)
				}
				if pool.PowerState != nil && pool.PowerState.Code != nil {
					np.PowerState = string(*pool.PowerState.Code)
				}
				np.K8sVersion = deref(pool.CurrentOrchestratorVersion)
				if np.K8sVersion == "" {
					np.K8sVersion = deref(pool.OrchestratorVersion)
				}
				np.VnetSubnet = deref(pool.VnetSubnetID)
				np.PodSubnet = deref(pool.PodSubnetID)
				c.NodePools = append(c.NodePools, np)
			}
		}
	}

	if mc.SKU != nil {
		if mc.SKU.Name != nil {
			c.SKU = string(*mc.SKU.Name)
		}
		if mc.SKU.Tier != nil {
			c.Tier = string(*mc.SKU.Tier)
		}
	}

	if mc.Tags != nil {
		c.Tags = make(map[string]string)
		for k, v := range mc.Tags {
			c.Tags[k] = deref(v)
		}
	}

	// Extract enabled addons
	if mc.Properties != nil && mc.Properties.AddonProfiles != nil {
		for name, profile := range mc.Properties.AddonProfiles {
			if profile != nil && profile.Enabled != nil && *profile.Enabled {
				c.Addons = append(c.Addons, name)
			}
		}
	}

	return c
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func extractResourceGroup(id string) string {
	// /subscriptions/.../resourceGroups/RG_NAME/providers/...
	parts := splitPath(id)
	for i, p := range parts {
		if (p == "resourceGroups" || p == "resourcegroups") && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

func splitPath(path string) []string {
	var parts []string
	current := ""
	for _, c := range path {
		if c == '/' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}
