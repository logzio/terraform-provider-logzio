package logzio

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/logzio/logzio_terraform_client/metrics_accounts"
	"github.com/logzio/logzio_terraform_client/sub_accounts"
	"github.com/logzio/logzio_terraform_client/tracing_accounts"
	"github.com/stretchr/testify/assert"
)

// The API returns account ids in no guaranteed order, so a reordered read must equal the configured set.
func TestMetricsAccountAuthorizedAccountsIgnoresOrder(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceMetricsAccount().Schema, map[string]any{
		metricsAccountAuthorizedAccounts: []any{129014, 1182090},
	})
	configured := d.Get(metricsAccountAuthorizedAccounts).(*schema.Set)

	setMetricsAccount(d, &metrics_accounts.MetricsAccount{AuthorizedAccountsIds: []int32{1182090, 129014}})

	assert.True(t, configured.Equal(d.Get(metricsAccountAuthorizedAccounts)))
	assert.ElementsMatch(t, []int32{129014, 1182090}, getCreateMetricsAccountFromSchema(d).AuthorizedAccountsIds)
}

func TestTracingAccountAuthorizedAccountsIgnoresOrder(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceTracingAccount().Schema, map[string]any{
		tracingAccountAuthorizedAccounts: []any{129014, 1182090},
	})
	configured := d.Get(tracingAccountAuthorizedAccounts).(*schema.Set)

	setTracingAccount(d, &tracing_accounts.TracingAccount{AuthorizedAccounts: []tracing_accounts.AuthorizedAccount{
		{AccountId: 1182090}, {AccountId: 129014},
	}})

	assert.True(t, configured.Equal(d.Get(tracingAccountAuthorizedAccounts)))
	assert.ElementsMatch(t, []int32{129014, 1182090}, getCreateTracingAccountFromSchema(d).AuthorizedAccountIds)
}

func TestSubAccountSharingObjectsAccountsIgnoresOrder(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceSubAccount().Schema, map[string]any{
		subAccountSharingObjectsAccounts: []any{129014, 1182090},
	})
	configured := d.Get(subAccountSharingObjectsAccounts).(*schema.Set)

	setSubAccount(d, &sub_accounts.SubAccount{SharingObjectsAccounts: []sub_accounts.SharingAccount{
		{AccountId: 1182090}, {AccountId: 129014},
	}})

	assert.True(t, configured.Equal(d.Get(subAccountSharingObjectsAccounts)))
	assert.ElementsMatch(t, []int32{129014, 1182090}, getCreateSubAccountFromSchema(d).SharingObjectsAccounts)
}
