package azure

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v4"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armsubscriptions"
)

func TestListManagedClustersRaw(t *testing.T) {
	if os.Getenv("AK9S_INTEGRATION") == "" {
		t.Skip("set AK9S_INTEGRATION=1")
	}
	ctx := context.Background()
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		t.Fatal(err)
	}
	subClient, err := armsubscriptions.NewClient(cred, nil)
	if err != nil {
		t.Fatal(err)
	}
	pager := subClient.NewListPager(nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range page.Value {
			subID := *s.SubscriptionID
			mc, err := armcontainerservice.NewManagedClustersClient(subID, cred, nil)
			if err != nil {
				t.Fatalf("client: %v", err)
			}
			mp := mc.NewListPager(nil)
			count := 0
			for mp.More() {
				pg, err := mp.NextPage(ctx)
				if err != nil {
					t.Errorf("sub %s list page: %v", subID, err)
					break
				}
				count += len(pg.Value)
				for _, v := range pg.Value {
					t.Logf("  cluster: %s @ %s", *v.Name, *v.Location)
				}
			}
			fmt.Printf("sub %s (%s): %d clusters\n", *s.DisplayName, subID, count)
		}
	}
}
