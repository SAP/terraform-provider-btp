package btpcli

import (
	"context"

	"github.com/SAP/terraform-provider-btp/internal/btpcli/types/saas_manager_service"
)

func newAccountsSubscriptionFacade(cliClient *v2Client) accountsSubscriptionFacade {
	return accountsSubscriptionFacade{cliClient: cliClient}
}

type accountsSubscriptionFacade struct {
	cliClient *v2Client
}

func (f *accountsSubscriptionFacade) getCommand() string {
	return "accounts/subscription"
}

func (f *accountsSubscriptionFacade) List(ctx context.Context, subaccountId string) ([]saas_manager_service.EntitledApplicationsResponseObject, CommandResponse, error) {
	type wrapper struct { // TODO should be in types package
		Applications []saas_manager_service.EntitledApplicationsResponseObject `json:"applications"`
	}

	data, res, err := doExecute[wrapper](f.cliClient, ctx, NewListRequest(f.getCommand(), map[string]string{
		"subaccount": subaccountId,
	}))

	return data.Applications, res, err
}

func (f *accountsSubscriptionFacade) Get(ctx context.Context, subaccountId string, appName string, planName string) (saas_manager_service.EntitledApplicationsResponseObject, CommandResponse, error) {
	params := map[string]string{
		"subaccount": subaccountId,
		"appName":    appName,
	}

	if len(planName) > 0 {
		params["planName"] = planName
	}

	result, res, err := doExecute[saas_manager_service.EntitledApplicationsResponseObject](f.cliClient, ctx, NewGetRequest(f.getCommand(), params))
	if planName == "" && (err != nil || result.State != saas_manager_service.StateSubscribed) {
		apps, _, listErr := f.List(ctx, subaccountId)
		if listErr == nil {
			for _, app := range apps {
				if (app.AppName == appName || app.CommercialAppName == appName) && app.PlanName == "" && app.State == saas_manager_service.StateSubscribed {
					return app, res, nil
				}
			}
		}
	}
	return result, res, err
}

func (f *accountsSubscriptionFacade) Update(ctx context.Context, subaccountId string, appName string, planName string, parameters string) (saas_manager_service.EntitledApplicationsResponseObject, CommandResponse, error) {
	params := map[string]string{
		"subaccount": subaccountId,
		"appName":    appName,
	}

	if len(planName) > 0 {
		params["planName"] = planName
	}

	if parameters != "{}" {
		params["subscriptionParams"] = parameters
	}

	return doExecute[saas_manager_service.EntitledApplicationsResponseObject](f.cliClient, ctx, NewUpdateRequest(f.getCommand(), params))
}
