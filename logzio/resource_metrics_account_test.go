package logzio

import (
	"context"
	"fmt"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/logzio/logzio_terraform_provider/logzio/utils"
	"github.com/stretchr/testify/require"
	"os"
	"regexp"
	"strconv"
	"testing"
)

func TestAccLogzioMetricsAccount_CreateMetricsAccount(t *testing.T) {
	accountId := os.Getenv(envLogzioAccountId)
	email := os.Getenv(envLogzioEmail)
	accountName := "test_create_metrics_" + getRandomId()
	terraformPlan := testAccCheckLogzioMetricsAccountConfig(email, accountName, accountId)
	defer utils.SleepAfterTest()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckApiToken(t)
			testAccPreCheckAccountId(t)
			testAccPreCheckEmail(t)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMetricsAccountDestroy,
		Steps: []resource.TestStep{
			{
				Config: terraformPlan,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"logzio_metrics_account.test_subaccount", "email", email),
				),
			},
			{
				Config:                  terraformPlan,
				ResourceName:            "logzio_metrics_account.test_subaccount",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{metricsAccountEmail},
			},
		},
	})
}

func TestAccLogzioMetricsAccount_CreateMetricsAccountEmptyAuthorizedAccounts(t *testing.T) {
	email := os.Getenv(envLogzioEmail)
	accountName := "test_metrics_empty_sharing_" + getRandomId()
	terraformPlan := testAccCheckLogzioMetricsAccountConfigEmptyAuthorizedAccounts(email, accountName)
	defer utils.SleepAfterTest()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckApiToken(t)
			testAccPreCheckEmail(t)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMetricsAccountDestroy,
		Steps: []resource.TestStep{
			{
				Config: terraformPlan,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"logzio_metrics_account.test_subaccount", "email", email),
				),
			},
			{
				Config:                  terraformPlan,
				ResourceName:            "logzio_metrics_account.test_subaccount",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{metricsAccountEmail, metricsAccountAuthorizedAccounts},
			},
		},
	})
}

// The API sometimes reports an authorized account on a metrics account created with none, and
// sometimes not, depending on timing - so this test only checks that creating with an empty list
// works, not what authorized_accounts reads back afterwards.
func testAccCheckLogzioMetricsAccountConfigEmptyAuthorizedAccounts(email string, accountName string) string {
	return fmt.Sprintf(`
resource "logzio_metrics_account" "test_subaccount" {
  email = "%s"
  account_name = "%s"
  plan_uts = 100
  authorized_accounts = []

  lifecycle {
    ignore_changes = [authorized_accounts]
  }
}
`, email, accountName)
}

func TestAccLogzioMetricsAccount_CreateMetricsAccountNoEmail(t *testing.T) {
	email := ""
	accountName := "test_no_email"
	terraformPlan := testAccCheckLogzioMetricsAccountConfig(email, accountName, "")
	defer utils.SleepAfterTest()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckApiToken(t)
		},
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      terraformPlan,
				ExpectError: regexp.MustCompile("email must be set"),
			},
		},
	})
}

func TestAccLogzioMetricsAccount_CreateMetricsAccountInvalidEmail(t *testing.T) {
	email := "some@invalid.mail"
	accountName := "test_invalid_email"
	terraformPlan := testAccCheckLogzioMetricsAccountConfig(email, accountName, "")
	defer utils.SleepAfterTest()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckApiToken(t)
			testAccPreCheckEmail(t)
		},
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      terraformPlan,
				ExpectError: regexp.MustCompile("There is no registered user for the passed email"),
			},
		},
	})
}

func TestAccLogzioMetricsAccount_CreateMetricsAccountNoName(t *testing.T) {
	accountId := os.Getenv(envLogzioAccountId)
	email := os.Getenv(envLogzioEmail)
	resourceName := "logzio_metrics_account.test_subaccount"
	terraformPlan := testAccCheckLogzioMetricsAccountConfigNoName(email, accountId)
	defer utils.SleepAfterTest()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckApiToken(t)
			testAccPreCheckAccountId(t)
			testAccPreCheckEmail(t)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMetricsAccountDestroy,
		Steps: []resource.TestStep{
			{
				Config: terraformPlan,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, metricsAccountPlanUts, "160"),
					resource.TestCheckResourceAttr(resourceName, metricsAccountEmail, email),
					resource.TestMatchResourceAttr(resourceName, metricsAccountName, regexp.MustCompile(".*_metrics")),
				),
			},
		},
	})
}

func TestAccLogzioMetricsAccount_UpdateMetricsAccount(t *testing.T) {
	accountId := os.Getenv(envLogzioAccountId)
	email := os.Getenv(envLogzioEmail)
	suffix := getRandomId()
	accountName := "test_metrics_update_before_" + suffix
	accountNameUpdate := "test_metrics_update_after_" + suffix
	resourceName := "logzio_metrics_account.test_subaccount"
	terraformPlan := testAccCheckLogzioMetricsAccountConfig(email, accountName, accountId)
	terraformPlanUpdate := testAccCheckLogzioMetricsAccountConfig(email, accountNameUpdate, accountId)
	defer utils.SleepAfterTest()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckApiToken(t)
			testAccPreCheckAccountId(t)
			testAccPreCheckEmail(t)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMetricsAccountDestroy,
		Steps: []resource.TestStep{
			{
				Config: terraformPlan,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						resourceName, "email", email),
				),
			},
			{
				Config: terraformPlanUpdate,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						resourceName, subAccountName, accountNameUpdate),
				),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{subAccountEmail},
			},
		},
	})
}

func testAccCheckMetricsAccountDestroy(s *terraform.State) error {
	if testAccProvider.Meta() == nil {
		return nil
	}
	client, err := MetricsAccountClient(testAccProvider.Meta())
	if err != nil {
		return err
	}
	for _, r := range s.RootModule().Resources {
		if r.Type != "logzio_metrics_account" {
			continue
		}
		id, err := strconv.ParseInt(r.Primary.ID, 10, 64)
		if err != nil {
			return err
		}
		_, err = client.GetMetricsAccount(id)
		if err == nil {
			return fmt.Errorf("metrics account %s still exists", r.Primary.ID)
		}
	}
	return nil
}

func testAccCheckLogzioMetricsAccountConfig(email string, accountName string, accountId string) string {
	return fmt.Sprintf(`
resource "logzio_metrics_account" "test_subaccount" {
  email = "%s"
  account_name = "%s"
  plan_uts = 100
  authorized_accounts = [
    %s
  ]
}
`, email, accountName, accountId)
}

func testAccCheckLogzioMetricsAccountConfigNoName(email string, accountId string) string {
	return fmt.Sprintf(`
resource "logzio_metrics_account" "test_subaccount" {
  email = "%s"
  plan_uts = 160
  authorized_accounts = [
    %s
  ]
}
`, email, accountId)
}

func testAccCheckLogzioMetricsAccountFromDatasource(email string, accountId string) string {
	return fmt.Sprintf(`
resource "logzio_metrics_account" "test_subaccount" {
  email = "%s"
  account_name = data.logzio_metrics_account.metrics_account_datasource_by_id.account_name
  plan_uts = 100
  authorized_accounts = [
    %s
  ]
}
`, email, accountId)
}

func TestAccLogzioMetricsAccount_CreateMetricsAccountConsumptionSoftLimit(t *testing.T) {
	accountId := os.Getenv(envLogzioConsumptionAccountId)
	email := os.Getenv(envLogzioEmail)
	accountName := "test_metrics_soft_limit_" + getRandomId()
	resourceName := "logzio_metrics_account.test_subaccount"
	terraformPlan := testAccCheckLogzioMetricsAccountConfigSoftLimit(email, accountName, accountId, "1000")
	terraformPlanUpdate := testAccCheckLogzioMetricsAccountConfigSoftLimit(email, accountName, accountId, "2000")
	terraformPlanRename := testAccCheckLogzioMetricsAccountConfigSoftLimit(email, accountName+"_renamed", accountId, "2000")
	defer utils.SleepAfterTest()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckApiTokenConsumption(t)
			testAccPreCheckConsumptionAccountId(t)
			testAccPreCheckEmail(t)
		},
		ProviderFactories: testAccConsumptionProviderFactories,
		CheckDestroy:      testAccCheckMetricsAccountDestroy,
		Steps: []resource.TestStep{
			{
				Config: terraformPlan,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, metricsAccountSoftLimit, "1000"),
				),
			},
			{
				Config: terraformPlanUpdate,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, metricsAccountSoftLimit, "2000"),
				),
			},
			{
				// An update that leaves the soft limit as is must not reset it to plan_uts
				Config: terraformPlanRename,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, metricsAccountSoftLimit, "2000"),
				),
			},
			{
				Config:                  terraformPlanRename,
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{metricsAccountEmail},
			},
		},
	})
}

func TestAccLogzioMetricsAccount_CreateMetricsAccountNegativeSoftLimit(t *testing.T) {
	email := os.Getenv(envLogzioEmail)
	accountName := "test_metrics_negative_soft_limit_" + getRandomId()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckApiToken(t)
			testAccPreCheckEmail(t)
		},
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccCheckLogzioMetricsAccountConfigSoftLimit(email, accountName, "", "-1"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("expected soft_limit_unique_metrics to be at least"),
			},
		},
	})
}

func testAccCheckLogzioMetricsAccountConfigSoftLimit(email string, accountName string, accountId string, softLimit string) string {
	return fmt.Sprintf(`
resource "logzio_metrics_account" "test_subaccount" {
  email = "%s"
  account_name = "%s"
  plan_uts = 100
  soft_limit_unique_metrics = %s
  authorized_accounts = [
    %s
  ]
}
`, email, accountName, softLimit, accountId)
}

func TestSuppressPlanUtsDiffWhenSoftLimitConfigured(t *testing.T) {
	cases := []struct {
		name          string
		state         map[string]string // nil for an account that is not created yet
		config        map[string]cty.Value
		expectPlanUts bool
	}{
		{
			name:          "consumption account, API set plan_uts to the soft limit",
			state:         map[string]string{metricsAccountPlanUts: "1000", metricsAccountSoftLimit: "1000"},
			config:        map[string]cty.Value{metricsAccountPlanUts: cty.NumberIntVal(100), metricsAccountSoftLimit: cty.NumberIntVal(1000)},
			expectPlanUts: false,
		},
		{
			name:          "consumption account without a configured soft limit",
			state:         map[string]string{metricsAccountPlanUts: "100", metricsAccountSoftLimit: "100"},
			config:        map[string]cty.Value{metricsAccountPlanUts: cty.NumberIntVal(200)},
			expectPlanUts: true,
		},
		{
			name:          "new consumption account",
			config:        map[string]cty.Value{metricsAccountPlanUts: cty.NumberIntVal(100), metricsAccountSoftLimit: cty.NumberIntVal(1000)},
			expectPlanUts: true,
		},
		{
			name:          "subscription account",
			state:         map[string]string{metricsAccountPlanUts: "100"},
			config:        map[string]cty.Value{metricsAccountPlanUts: cty.NumberIntVal(200)},
			expectPlanUts: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			metricsAccountResource := resourceMetricsAccount()
			attributes := map[string]cty.Value{}
			for name, attributeType := range metricsAccountResource.CoreConfigSchema().ImpliedType().AttributeTypes() {
				attributes[name] = cty.NullVal(attributeType)
			}
			for name, value := range tc.config {
				attributes[name] = value
			}
			configValue := cty.ObjectVal(attributes)
			config := terraform.NewResourceConfigShimmed(configValue, metricsAccountResource.CoreConfigSchema())
			// Terraform hands the provider the raw config on the prior state, as PlanResourceChange does
			state := &terraform.InstanceState{Attributes: tc.state, RawConfig: configValue}
			if tc.state != nil {
				state.ID = "1"
			}

			diff, err := metricsAccountResource.Diff(context.Background(), state, config, nil)
			require.NoError(t, err)

			_, hasPlanUts := diff.Attributes[metricsAccountPlanUts]
			require.Equal(t, tc.expectPlanUts, hasPlanUts)
		})
	}
}
