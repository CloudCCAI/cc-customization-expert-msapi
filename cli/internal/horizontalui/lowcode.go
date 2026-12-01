package horizontalui

import (
	"fmt"
	"io"
	"strings"
)

var aliases = map[string]string{
	"field": "fields", "fieldId": "fields",
	"fieldDependency": "fieldDependency", "field-dependency": "fieldDependency", "field-dependencies": "fieldDependency",
	"fieldTracking": "fieldTracking", "fieldTrack": "fieldTracking", "field-tracking": "fieldTracking",
	"detailPageReport": "detailPageReport", "detail-page-report": "detailPageReport", "detailPageChart": "detailPageReport", "detail-page-chart": "detailPageReport",
	"pageLayout": "pagelayout", "layout": "pagelayout",
	"record-type": "recordType", "record-type-list": "recordType",
	"currencies": "currency", "companyCurrency": "currency", "company-currency": "currency",
	"fiscal-year": "fiscalYear", "fiscalYears": "fiscalYear", "fiscal-years": "fiscalYear",
	"object-view": "view", "object-views": "view",
	"apiRegister": "apiRegistrar", "api-registrar": "apiRegistrar", "api-register": "apiRegistrar",
	"ccchat": "ccchat", "ccChat": "ccchat", "ccchatSetting": "ccchat", "ccchatFeedTracking": "ccchat", "feedTracking": "ccchat",
	"ccchat-settings": "ccchat", "ccchat-feed-tracking": "ccchat",
	"mobileSetting": "mobile-settings", "mobileSettings": "mobile-settings", "mobile-setting": "mobile-settings", "mobile-settings": "mobile-settings",
	"publicGroup": "publicGroup", "publicGroups": "publicGroup", "public-group": "publicGroup", "public-groups": "publicGroup", "public_group": "publicGroup", "publicgroup": "publicGroup",
	"queue": "queue", "queues": "queue",
	"marketSea": "marketSea", "marketsea": "marketSea", "market-sea": "marketSea", "market-seas": "marketSea", "pool": "marketSea",
	"dupeCatcher": "dupeCatcher", "dupe-catcher": "dupeCatcher", "dupe-catchers": "dupeCatcher",
}

// HandleLowCode fails closed until a maintained main-app Struts Action contract
// is registered for the requested operation. Horizontal compatibility must not
// call legacy Jersey Resource endpoints: those resources have not been
// maintained as a complete, stable setup API and may be absent or incomplete in
// a target deployment. Explicit horizontal projects never fall back to
// Lightning setup-svc/api-svc routes.
func HandleLowCode(action string, resource string, _ []string, _ io.Writer, _ string) error {
	resource = normalizeResource(resource)
	if resource == "apiRegistrar" {
		return fmt.Errorf("horizontal UIAPI does not expose a maintained API-registrar management contract; use the MSAPI provider")
	}
	if resource == "detailPageReport" {
		return fmt.Errorf("horizontal UIAPI does not expose a maintained detail-page report assignment contract; use the MSAPI provider")
	}
	if resource == "ccchat" {
		return fmt.Errorf("ccchat_horizontal_uiapi_unsupported: horizontal UIAPI has no maintained CCChat settings/feed-tracking contract; use MSAPI")
	}
	if resource == "mobile-settings" {
		return fmt.Errorf("mobile_settings_horizontal_uiapi_unsupported: horizontal UIAPI has no verified mobile-settings persistence contract; use MSAPI")
	}
	if resource == "publicGroup" {
		return fmt.Errorf("public_group_horizontal_uiapi_unsupported: horizontal UIAPI has no maintained public-group management contract; use MSAPI")
	}
	if resource == "queue" {
		return fmt.Errorf("queue_horizontal_uiapi_unsupported: horizontal UIAPI has no verified queue persistence contract; use MSAPI")
	}
	if resource == "marketSea" {
		return fmt.Errorf("market_sea_horizontal_uiapi_unsupported: horizontal UIAPI has no verified maintained public-pool Struts contract; use MSAPI")
	}
	if resource == "dupeCatcher" {
		return fmt.Errorf("dupe_catcher_horizontal_uiapi_unsupported: horizontal UIAPI has no verified duplicate-catcher persistence contract; use MSAPI")
	}
	return fmt.Errorf("cloudcc %s %s is not supported by horizontal UIAPI: legacy main-app Jersey Resource endpoints are intentionally disabled; a maintained Struts Action adapter is required", action, resource)
}

func normalizeResource(resource string) string {
	resource = strings.TrimSpace(resource)
	if canonical, ok := aliases[resource]; ok {
		return canonical
	}
	return resource
}
