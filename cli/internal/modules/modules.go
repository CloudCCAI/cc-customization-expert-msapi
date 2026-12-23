package modules

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"

	"cloudcc-customization-expert-go/internal/compatibility"
	"cloudcc-customization-expert-go/internal/config"
	"cloudcc-customization-expert-go/internal/dynamiclayout"
	"cloudcc-customization-expert-go/internal/httpclient"
	"cloudcc-customization-expert-go/internal/jsonx"
	"cloudcc-customization-expert-go/internal/msapi"
	"cloudcc-customization-expert-go/internal/projectlayout"
	projecttemplates "cloudcc-customization-expert-go/internal/templates"
)

type endpoint struct {
	base string
	path string
}

var genericEndpoints = map[string]map[string]endpoint{
	"mobileSetting": {},
	"ccchat": {
		"settings.get":        {"setup", "/api/chatterGroup/queryChatterSetup"},
		"settings.update":     {"setup", "/api/chatterGroup/saveSetup"},
		"feedTracking.list":   {"setup", "/api/feedTrack/queryObjectList"},
		"feedTracking.get":    {"setup", "/api/feedTrack/queryObjectFieldList"},
		"feedTracking.update": {"setup", "/api/feedTrack/saveTrack"},
	},
	"apiRegistrar": {
		"get":        {"setup", "/api/register/list"},
		"getList":    {"setup", "/api/register/list"},
		"detail":     {"setup", "/api/register/detail"},
		"create":     {"setup", "/api/register/register"},
		"register":   {"setup", "/api/register/register"},
		"update":     {"setup", "/api/register/update"},
		"modify":     {"setup", "/api/register/update"},
		"delete":     {"setup", "/api/register/delete"},
		"debug":      {"setup", "/api/register/debug"},
		"test":       {"setup", "/api/register/debug"},
		"logs":       {"setup", "/api/register/logs"},
		"logDetail":  {"setup", "/api/register/logDetail"},
		"log-detail": {"setup", "/api/register/logDetail"},
	},
	"approval": {
		"get":     {"setup", "/api/approvalsetup/list"},
		"getList": {"setup", "/api/approvalsetup/list"},
		"detail":  {"setup", "/api/approvalsetup/detail"},
		"newInfo": {"setup", "/api/approvalsetup/editAapproval"},
		"create":  {"setup", "/api/approvalsetup/saveApproval"},
		"update":  {"setup", "/api/approvalsetup/saveApproval"},
		"save":    {"setup", "/api/approvalsetup/saveApproval"},
		"delete":  {"setup", "/api/approvalsetup/deleteApproval"},
	},
	"approvalProcess": {
		"get":     {"setup", "/api/approvalsetup/list"},
		"getList": {"setup", "/api/approvalsetup/list"},
		"detail":  {"setup", "/api/approvalsetup/detail"},
		"newInfo": {"setup", "/api/approvalsetup/editAapproval"},
		"create":  {"setup", "/api/approvalsetup/saveApproval"},
		"update":  {"setup", "/api/approvalsetup/saveApproval"},
		"save":    {"setup", "/api/approvalsetup/saveApproval"},
		"delete":  {"setup", "/api/approvalsetup/deleteApproval"},
	},
	"application": {
		"get":    {"setup", "/api/newApp/getAppList"},
		"create": {"setup", "/api/newApp/save"},
		"update": {"setup", "/api/newApp/save"},
		"delete": {"setup", "/api/newApp/deleteApp"},
	},
	"button": {
		"get":    {"setup", "/api/buttonlink/listButton"},
		"detail": {"setup", "/api/buttonlink/detailButton"},
		"create": {"setup", "/api/buttonlink/saveButton"},
		"update": {"setup", "/api/buttonlink/saveButton"},
		"delete": {"setup", "/api/buttonlink/deleteButton"},
	},
	"customSetting": {
		"get":    {"setup", "/api/customsetting/list"},
		"detail": {"setup", "/api/customsetting/detail"},
		"create": {"setup", "/api/customsetting/save"},
		"update": {"setup", "/api/customsetting/modify"},
		"delete": {"setup", "/api/customsetting/deleteobj"},
		"modify": {"setup", "/api/customsetting/modify"},
	},
	"dupeCatcher": {
		"get":          {"setup", "/api/duplication/getList"},
		"detail":       {"setup", "/api/duplication/detailfilter"},
		"capabilities": {"setup", "/api/duplication/insetNewfilter"},
		"candidates":   {"setup", "/api/duplication/insetNewfilter"},
		"detail-rule":  {"setup", "/api/duplication/updateNewrule"},
		"detailRule":   {"setup", "/api/duplication/updateNewrule"},
		"create-rule":  {"setup", "/api/duplication/nsaverule"},
		"createRule":   {"setup", "/api/duplication/nsaverule"},
		"update-rule":  {"setup", "/api/duplication/nsaverule"},
		"updateRule":   {"setup", "/api/duplication/nsaverule"},
		"delete-rule":  {"setup", "/api/duplication/deleterule"},
		"deleteRule":   {"setup", "/api/duplication/deleterule"},
		"create":       {"setup", "/api/duplication/saveFilter"},
		"update":       {"setup", "/api/duplication/saveFilter"},
		"delete":       {"setup", "/api/duplication/deletefilter"},
	},
	"dashboard": {
		"get":     {"api", "/api/dashboard/getDashboardList"},
		"getList": {"api", "/api/dashboard/getDashboardList"},
		"detail":  {"api", "/api/dashboard/getDashboardList"},
		"create":  {"api", "/api/dashboard/addDashboard"},
		"update":  {"api", "/api/dashboard/updateDashboard"},
		"save":    {"api", "/api/dashboard/updateDashboard"},
		"delete":  {"api", "/api/dashboard/deleteDashboard"},
	},
	"dashboardFolder": {
		"get":        {"api", "/api/dashboard/getDashboardFolderList"},
		"getList":    {"api", "/api/dashboard/getDashboardFolderList"},
		"detail":     {"api", "/api/dashboard/getDashboardFolder"},
		"candidates": {"api", "/api/dashboard/getDashboardFolder"},
		"create":     {"api", "/api/dashboard/saveDashboardFolder"},
		"update":     {"api", "/api/dashboard/saveDashboardFolder"},
		"save":       {"api", "/api/dashboard/saveDashboardFolder"},
		"delete":     {"api", "/api/dashboard/deleteDashboardFolder"},
		"pin":        {"api", "/api/dashboard/topFolder"},
		"unpin":      {"api", "/api/dashboard/topFolder"},
	},
	"fields": {
		"detail": {"setup", "/api/fieldSetup/detailField"},
		"create": {"setup", "/api/fieldSetup/save"},
		"update": {"setup", "/api/fieldSetup/save"},
		"delete": {"setup", "/api/fieldSetup/deleteFieldCompletely"},
	},
	"fieldDependency": {
		"get":                   {"setup", "/api/fieldDependencyManage/list"},
		"getList":               {"setup", "/api/fieldDependencyManage/list"},
		"candidates":            {"setup", "/api/fieldDependencyManage/newPage"},
		"newInfo":               {"setup", "/api/fieldDependencyManage/newPage"},
		"detail":                {"setup", "/api/fieldDependencyManage/editPage"},
		"editInfo":              {"setup", "/api/fieldDependencyManage/editPage"},
		"create":                {"setup", "/api/fieldDependencyManage/editSave"},
		"update":                {"setup", "/api/fieldDependencyManage/editSave"},
		"editSave":              {"setup", "/api/fieldDependencyManage/editSave"},
		"delete":                {"setup", "/api/fieldDependencyManage/delete"},
		"validDelete":           {"setup", "/api/fieldDependencyManage/checkDependency"},
		"applyGlobalDependency": {"setup", "/api/fieldDependencyManage/applyGlobalDependency"},
	},
	"fieldTracking": {
		"get":        {"setup", "/api/fieldTrackManage/queryFieldToTrack"},
		"getList":    {"setup", "/api/fieldTrackManage/queryFieldToTrack"},
		"candidates": {"setup", "/api/fieldTrackManage/queryFieldToTrack"},
		"update":     {"setup", "/api/fieldTrackManage/saveButton"},
		"save":       {"setup", "/api/fieldTrackManage/saveButton"},
		"clear":      {"setup", "/api/fieldTrackManage/saveButton"},
	},
	"detailPageReport": {
		"get":     {"setup", "/api/reportChartBase/queryReportChartList"},
		"getList": {"setup", "/api/reportChartBase/queryReportChartList"},
		"detail":  {"setup", "/api/reportChartBase/queryReportChartDetail"},
		"create":  {"setup", "/api/report/chart/save"},
		"update":  {"setup", "/api/report/chart/save"},
		"save":    {"setup", "/api/report/chart/save"},
		"delete":  {"setup", "/api/reportChartBase/removeReportChartRecord"},
	},
	"globalSelectList": {
		"get":    {"setup", "/api/globalSelectSetup/queryList"},
		"detail": {"setup", "/api/globalSelectSetup/detail"},
		"create": {"setup", "/api/globalSelectSetup/save"},
		"update": {"setup", "/api/globalSelectSetup/save"},
		"delete": {"setup", "/api/globalSelectSetup/delete"},
	},
	"identityProvider": {
		"get":      {"setup", "/api/samlSp/queryList"},
		"detail":   {"setup", "/api/samlSp/detail"},
		"create":   {"setup", "/api/samlSp/save"},
		"update":   {"setup", "/api/samlSp/save"},
		"delete":   {"setup", "/api/samlSp/delete"},
		"download": {"setup", "/api/spconfig/downloadXml"},
	},
	"menu": {
		"get":    {"setup", "/api/customTab/queryTabList"},
		"create": {"setup", "/api/customTab/tabSetDone"},
		"delete": {"setup", "/api/customTab/deleteTab"},
	},
	"pagelayout": {
		"get":    {"setup", "/api/layout/queryPageLayout"},
		"create": {"setup", "/api/layout/cloneLayout"},
		"delete": {"setup", "/api/layout/deleteButton"},
	},
	"permission": {
		"get":    {"setup", "/api/permissionGroup/queryPermsetsList"},
		"query":  {"setup", "/api/permissionGroup/queryPermsetsList"},
		"create": {"setup", "/api/permissionGroup/savePermsets"},
		"update": {"setup", "/api/permissionGroup/modifyPermsets"},
		"delete": {"setup", "/api/permissionGroup/deletePermsets"},
		"assign": {"setup", "/api/permissionGroup/addUsersetup"},
		"add":    {"setup", "/api/permissionGroup/addUsersetup"},
		"remove": {"setup", "/api/permissionGroup/deleteUsersetup"},
	},
	"profile": {
		"get":    {"setup", "/api/profile/listAll"},
		"detail": {"setup", "/api/profile/detailInfo"},
		"create": {"setup", "/api/profile/newProfile"},
		"update": {"setup", "/api/profile/saveProfile"},
		"delete": {"setup", "/api/profile/delProfile"},
	},
	"publicGroup": {
		"get":        {"setup", "/api/publicGroup/getPublicGrouplist"},
		"getList":    {"setup", "/api/publicGroup/getPublicGrouplist"},
		"detail":     {"setup", "/api/publicGroup/detail"},
		"candidates": {"setup", "/api/publicGroup/getPermissionDataJson"},
		"newInfo":    {"setup", "/api/publicGroup/getPermissionDataJson"},
		"editInfo":   {"setup", "/api/publicGroup/getPermissionDataJson"},
		"create":     {"setup", "/api/publicGroup/save"},
		"update":     {"setup", "/api/publicGroup/save"},
		"save":       {"setup", "/api/publicGroup/save"},
		"assign":     {"setup", "/api/publicGroup/save"},
		"delete":     {"setup", "/api/publicGroup/delete"},
		"popup":      {"setup", "/api/publicGroup/popup"},
	},
	"queue": {
		"get":          {"setup", "/api/queueSetup/list"},
		"detail":       {"setup", "/api/queueSetup/query"},
		"capabilities": {"setup", "/api/queueSetup/getAvailableTabs"},
		"candidates":   {"setup", "/api/queueSetup/getAvailableTabs"},
		"impact":       {"setup", "/api/queueSetup/checkBeforeDeleting"},
		"create":       {"setup", "/api/queueSetup/save"},
		"update":       {"setup", "/api/queueSetup/save"},
		"assign":       {"setup", "/api/queueSetup/save"},
		"delete":       {"setup", "/api/queueSetup/delete"},
	},
	"emailTemplate": {
		"get": {"setup", "/api/template/queryTemplateByFolder"}, "detail": {"setup", "/api/template/queryTemplateById"},
		"create": {"setup", "/api/template/saveTemplate"}, "update": {"setup", "/api/template/saveTemplate"},
	},
	"emailTemplateFolder": {
		"get": {"setup", "/api/templateFolder/queryTemplateFolder"}, "detail": {"setup", "/api/templateFolder/queryTemplateFolderById"},
		"create": {"setup", "/api/templateFolder/saveTemplateFolder"}, "update": {"setup", "/api/templateFolder/saveTemplateFolder"},
		"assign": {"setup", "/api/templateFolder/saveTemplateFolder"},
	},
	"recordType": {
		"get":         {"setup", "/api/recordType/getRecordTypeList"},
		"getList":     {"setup", "/api/recordType/getRecordTypeList"},
		"newInfo":     {"setup", "/api/recordType/newRecordType"},
		"detail":      {"setup", "/api/recordType/getRecoderTypeDetail"},
		"create":      {"setup", "/api/recordType/saveRecordType"},
		"editInfo":    {"setup", "/api/recordType/editRecordType"},
		"editSave":    {"setup", "/api/recordType/editSave"},
		"update":      {"setup", "/api/recordType/editSave"},
		"validDelete": {"setup", "/api/recordType/validDelete"},
		"delete":      {"setup", "/api/recordType/deleteObj"},
	},
	"report": {
		"get":     {"api", "/api/report/tab/getReportList"},
		"getList": {"api", "/api/report/tab/getReportList"},
		"detail":  {"api", "/api/report/tab/getReportDetail"},
		"create":  {"api", "/api/report/tab/saveReport"},
		"update":  {"api", "/api/report/tab/saveReport"},
		"save":    {"api", "/api/report/tab/saveReport"},
		"delete":  {"api", "/api/report/base/deleteReport"},
	},
	"reports": {
		"get":     {"api", "/api/report/tab/getReportList"},
		"getList": {"api", "/api/report/tab/getReportList"},
		"detail":  {"api", "/api/report/tab/getReportDetail"},
		"create":  {"api", "/api/report/tab/saveReport"},
		"update":  {"api", "/api/report/tab/saveReport"},
		"save":    {"api", "/api/report/tab/saveReport"},
		"delete":  {"api", "/api/report/base/deleteReport"},
	},
	"reportTabular": {
		"create":   {"api", "/api/report/tab/saveReport"},
		"update":   {"api", "/api/report/tab/saveReport"},
		"save":     {"api", "/api/report/tab/saveReport"},
		"modify":   {"api", "/api/report/tab/saveReport"},
		"editSave": {"api", "/api/report/tab/saveReport"},
	},
	"reportSummary": {
		"create":   {"api", "/api/report/tab/saveReport"},
		"update":   {"api", "/api/report/tab/saveReport"},
		"save":     {"api", "/api/report/tab/saveReport"},
		"modify":   {"api", "/api/report/tab/saveReport"},
		"editSave": {"api", "/api/report/tab/saveReport"},
	},
	"reportMatrix": {
		"create":   {"api", "/api/report/tab/saveReport"},
		"update":   {"api", "/api/report/tab/saveReport"},
		"save":     {"api", "/api/report/tab/saveReport"},
		"modify":   {"api", "/api/report/tab/saveReport"},
		"editSave": {"api", "/api/report/tab/saveReport"},
	},
	"reportRatio": {
		"create":   {"api", "/api/report/tab/saveReport"},
		"update":   {"api", "/api/report/tab/saveReport"},
		"save":     {"api", "/api/report/tab/saveReport"},
		"modify":   {"api", "/api/report/tab/saveReport"},
		"editSave": {"api", "/api/report/tab/saveReport"},
	},
	"reportFolder": {
		"get":     {"api", "/api/report/tab/getReportFolders"},
		"getList": {"api", "/api/report/tab/getReportFolders"},
		"detail":  {"api", "/api/report/folder/getReportFolderInfo"},
		"create":  {"api", "/api/report/folder/addReportFolder"},
		"update":  {"api", "/api/report/folder/updateReportFolder"},
		"save":    {"api", "/api/report/folder/updateReportFolder"},
		"delete":  {"api", "/api/report/folder/deleteReportFolder"},
	},
	"role": {
		"get":      {"setup", "/api/role/queryRole"},
		"detail":   {"setup", "/api/role/editRole"},
		"create":   {"setup", "/api/role/saveRole"},
		"update":   {"setup", "/api/role/editSaveRole"},
		"assign":   {"setup", "/api/role/saveAssign"},
		"delete":   {"setup", "/api/role/deleteRole"},
		"editInfo": {"setup", "/api/role/editRole"},
	},
	"scheduleJob": {
		"get":     {"setup", "/api/schedulAbleprg/list"},
		"getList": {"setup", "/api/lookup/getLookupData"},
		"detail":  {"setup", "/api/schedulAbleprg/edit"},
		"create":  {"setup", "/api/schedulAbleprg/save"},
		"update":  {"setup", "/api/schedulAbleprg/save"},
		"delete":  {"setup", "/api/schedulAbleprg/delete"},
	},
	"singleSignOn": {
		"get":    {"setup", "/api/spconfig/list"},
		"detail": {"setup", "/api/spconfig/queryIdpById"},
		"create": {"setup", "/api/spconfig/save"},
		"update": {"setup", "/api/spconfig/save"},
		"delete": {"setup", "/api/spconfig/delete"},
	},
	"user": {
		"get":          {"setup", "/api/usermange/queryUserList"},
		"query":        {"setup", "/api/usermange/queryUserList"},
		"getList":      {"setup", "/api/usermange/queryUserList"},
		"views":        {"setup", "/api/usermange/queryUser"},
		"queryViews":   {"setup", "/api/usermange/queryUser"},
		"newInfo":      {"setup", "/api/usermange/addUserQuery"},
		"addUserQuery": {"setup", "/api/usermange/addUserQuery"},
		"detail":       {"setup", "/api/usermange/viewUser"},
		"view":         {"setup", "/api/usermange/viewUser"},
		"create":       {"setup", "/api/usermange/saveUser"},
		"save":         {"setup", "/api/usermange/saveUser"},
		"editInfo":     {"setup", "/api/usermange/editUserQuery"},
		"update":       {"setup", "/api/usermange/editandsave"},
		"editSave":     {"setup", "/api/usermange/editandsave"},
		"delete":       {"setup", "/api/usermange/editandsave"},
		"deactivate":   {"setup", "/api/usermange/editandsave"},
		"disable":      {"setup", "/api/usermange/editandsave"},
		"resetpw":      {"setup", "/api/usermange/resetpw"},
		"unlock":       {"setup", "/api/usermange/unlocked"},
		"unlocked":     {"setup", "/api/usermange/unlocked"},
		"unBindMfa":    {"setup", "/api/usermange/unBindMfa"},
		"mfa-unbind":   {"setup", "/api/usermange/unBindMfa"},
		"choseemail":   {"setup", "/api/usermange/choseemail"},
		"setSendFrom":  {"setup", "/api/usermange/setSendFrom"},
		"sendemail":    {"setup", "/api/usermange/sendemail"},
	},
	"validationRule": {
		"get":    {"setup", "/api/validateRule/queryByPrefix"},
		"create": {"setup", "/api/validateRule/save"},
		"update": {"setup", "/api/validateRule/save"},
		"delete": {"setup", "/api/validateRule/delete"},
	},
	"view": {
		"get":               {"api", "/api/view/list/getViewList"},
		"detail":            {"api", "/api/view/getViewInfo"},
		"create":            {"api", "/api/view/saveView"},
		"update":            {"api", "/api/view/saveView"},
		"delete":            {"api", "/api/view/deleteView"},
		"copy":              {"api", "/api/view/copyView"},
		"set-default":       {"api", "/api/view/list/setViewDefault"},
		"get-default":       {"api", "/api/view/list/getDefaultView"},
		"get-order":         {"api", "/api/view/getSortView"},
		"reorder":           {"api", "/api/view/saveSortView"},
		"list-public-order": {"api", "/api/view/list/getObjectViewList"},
		"reorder-public":    {"api", "/api/view/saveObjectSortView"},
	},
	"sharingRule": {
		"get":    {"setup", "/api/sharingSettings/queryRule"},
		"detail": {"setup", "/api/sharingSettings/toUpdateRule"},
		"create": {"setup", "/api/sharingSettings/insertRule"},
		"update": {"setup", "/api/sharingSettings/updateRule"},
		"delete": {"setup", "/api/sharingSettings/deleteRule"},
	},
}

func Handle(action string, resource string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	if resource == "apiRegister" || resource == "api-registrar" || resource == "api-register" {
		resource = "apiRegistrar"
	}
	if resource == "fieldTrack" || resource == "field-tracking" {
		resource = "fieldTracking"
	}
	if resource == "field-dependency" || resource == "field-dependencies" {
		resource = "fieldDependency"
	}
	if resource == "detail-page-report" || resource == "detailPageChart" || resource == "detail-page-chart" {
		resource = "detailPageReport"
	}
	if resource == "ccChat" {
		resource = "ccchat"
	}
	if resource == "mobileSettings" || resource == "mobile-setting" || resource == "mobile-settings" {
		resource = "mobileSetting"
	}
	if resource == "publicGroups" || resource == "public-group" || resource == "public-groups" || resource == "public_group" || resource == "publicgroup" {
		resource = "publicGroup"
	}
	if resource == "queues" {
		resource = "queue"
	}
	if resource == "market-sea" || resource == "market-seas" || resource == "marketsea" || resource == "pool" {
		resource = "marketSea"
	}
	if resource == "dashboard-folder" || resource == "dashboardfolder" {
		resource = "dashboardFolder"
	}
	switch resource {
	case "highcode":
		if action == "format" {
			return handleJavaFormat(resource, args, stdout, cwd)
		}
		if action == "capabilities" || action == "capability" {
			return handleHighcodeCapabilities(args, stdout, cwd)
		}
		return fmt.Errorf("unsupported highcode action: %s", action)
	case "config":
		return handleConfig(action, args, stdout, cwd)
	case "object":
		return handleObject(action, args, stdout, stderr, cwd)
	case "compactLayout", "compact-layout", "compact-layouts":
		return handleCompactLayout(action, args, stdout, cwd)
	case "brief":
		return handleBrief(action, args, stdout, cwd)
	case "fields":
		if action == "get" {
			return handleFieldsGet(args, stdout, cwd)
		}
	case "fieldTracking":
		return handleFieldTracking(action, args, stdout, cwd)
	case "ccchat", "ccchatSetting", "ccchatFeedTracking", "feedTracking", "ccchat-settings", "ccchat-feed-tracking":
		return handleCcchat(action, resource, args, stdout, cwd)
	case "mobileSetting":
		return handleMobileSettings(action, args, stdout, cwd)
	case "fieldDependency":
		return handleFieldDependency(action, args, stdout, cwd)
	case "detailPageReport":
		return handleDetailPageReport(action, args, stdout, cwd)
	case "classes":
		if action == "format" {
			return handleJavaFormat(resource, args, stdout, cwd)
		}
		if action == "doctor" || action == "prepare" || action == "validate" || action == "test" {
			return handleClassDev(action, args, stdout, stderr, cwd)
		}
		if action == "publish" {
			return publishClassResource(args, stdout, stderr, cwd)
		}
		if action == "create" {
			return createJavaResource("classes", resource, args, stderr, cwd)
		}
		return handleClassesRemote(action, args, stdout, stderr, cwd)
	case "trigger", "triggers":
		if action == "format" {
			return handleJavaFormat(resource, args, stdout, cwd)
		}
		return handleTrigger(action, args, stdout, stderr, cwd)
	case "timer", "schedule":
		if action == "format" {
			return handleJavaFormat(resource, args, stdout, cwd)
		}
		return handleCodeResource(action, "timer", "schedule", "ccPeak", args, stdout, stderr, cwd)
	case "script":
		return handleScript(action, args, stdout, stderr, cwd)
	case "html":
		return handleHTML(action, args, stdout, stderr, cwd)
	case "staticResource":
		return handleStaticResource(action, args, stdout, stderr, cwd)
	case "customPage":
		return handleCustomPage(action, args, stdout, stderr, cwd)
	case "systemLog", "syslog":
		return handleSystemLog(action, args, stdout, stderr, cwd)
	case "visualPage", "visualpage", "page":
		return handleVisualPage(action, args, stdout, stderr, cwd)
	case "customComponent", "customcomponent":
		return handleHorizontalCustomComponent(action, args, stdout, stderr, cwd)
	case "scheduleJob":
		return handleScheduleJob(action, args, stdout, cwd)
	case "pagecomponent", "plugin", "plugins":
		return handlePageComponent(action, resource, args, stdout, stderr, cwd)
	case "pagecomponent-build":
		return handlePageComponentBuildWorkspace(action, args, stdout, stderr, cwd)
	case "injectionPage":
		return handleInjectionPage(action, args, stdout, stderr, cwd)
	case "validationRule":
		return handleValidationRule(action, args, stdout, cwd)
	case "project":
		return handleProject(action, args, stderr, cwd)
	case "pagelayout":
		return handlePageLayout(action, args, stdout, stderr, cwd)
	case "menu":
		return handleMenu(action, args, stdout, cwd)
	case "user":
		return handleUser(action, args, stdout, cwd)
	case "publicGroup":
		return handlePublicGroup(action, args, stdout, cwd)
	case "queue":
		return handleQueue(action, args, stdout, cwd)
	case "marketSea":
		return handleMarketSea(action, args, stdout, cwd)
	case "dupeCatcher":
		return handleDupeCatcher(action, args, stdout, cwd)
	case "emailTemplate", "emailTemplateFolder":
		return handleEmailTemplate(action, resource, args, stdout, cwd)
	case "view":
		return handleView(action, args, stdout, cwd)
	case "dashboardFolder":
		return handleDashboardFolder(action, args, stdout, cwd)
	case "jsp", "site", "skill":
		return fmt.Errorf("%s %s is deferred to P4 or a later task in the Go rewrite", action, resource)
	}
	if isReportShortcutResource(resource) {
		if byAction, ok := genericEndpoints[resource]; ok {
			if ep, ok := byAction[action]; ok {
				return handleReportShortcut(ep, action, resource, args, stdout, cwd)
			}
		}
	}
	if byAction, ok := genericEndpoints[resource]; ok {
		if ep, ok := byAction[action]; ok {
			if resource == "apiRegistrar" && isApiRegistrarRuntimeAction(action) {
				if action == "debug" || action == "test" {
					if err := validateApiRegistrarDebugCommand(action, args, cwd); err != nil {
						return err
					}
				}
				return callGenericRedacted(ep, action, resource, args, stdout, cwd)
			}
			return callGeneric(ep, action, resource, args, stdout, cwd)
		}
	}
	return fmt.Errorf("unsupported command: cloudcc %s %s", action, resource)
}

func handleDashboardFolder(action string, args []string, stdout io.Writer, cwd string) error {
	ep, ok := genericEndpoints["dashboardFolder"][action]
	if !ok {
		return fmt.Errorf("unsupported dashboardFolder action: %s", action)
	}
	projectPath := firstArg(args, cwd)
	body := map[string]any{}
	switch action {
	case "get", "getList":
		if len(args) > 2 {
			return fmt.Errorf("cloudcc get dashboardFolder <projectPath> [@filter.json]")
		}
		if len(args) == 2 && strings.TrimSpace(args[1]) != "" {
			parsed, err := jsonx.ParseEncodedObject(args[1], "cloudcc get dashboardFolder")
			if err != nil {
				body["keyword"] = strings.TrimSpace(args[1])
			} else {
				body = parsed
			}
		}
	case "detail":
		if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc detail dashboardFolder <projectPath> <folderId>")
		}
		body["id"] = strings.TrimSpace(args[1])
	case "candidates":
		if len(args) < 2 || len(args) > 3 {
			return fmt.Errorf("cloudcc candidates dashboardFolder <projectPath> <folderId> [@filter.json]")
		}
		body["id"] = strings.TrimSpace(args[1])
		if len(args) == 3 {
			parsed, err := jsonx.ParseEncodedObject(args[2], "cloudcc candidates dashboardFolder")
			if err != nil {
				return err
			}
			for k, v := range parsed {
				body[k] = v
			}
		}
	case "create":
		if len(args) != 2 {
			return fmt.Errorf("cloudcc create dashboardFolder <projectPath> <@spec.json>")
		}
		parsed, err := jsonx.ParseEncodedObject(args[1], "cloudcc create dashboardFolder")
		if err != nil {
			return err
		}
		body, err = normalizeDashboardFolderUIAPI(parsed)
		if err != nil {
			return err
		}
	case "update", "save":
		if len(args) != 3 || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc update dashboardFolder <projectPath> <folderId> <@patch.json>")
		}
		parsed, err := jsonx.ParseEncodedObject(args[2], "cloudcc update dashboardFolder")
		if err != nil {
			return err
		}
		parsed["id"] = strings.TrimSpace(args[1])
		body, err = normalizeDashboardFolderUIAPI(parsed)
		if err != nil {
			return err
		}
	case "delete":
		if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc delete dashboardFolder <projectPath> <folderId>")
		}
		body["id"] = strings.TrimSpace(args[1])
	case "pin", "unpin":
		if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc %s dashboardFolder <projectPath> <folderId>", action)
		}
		body["folderId"] = strings.TrimSpace(args[1])
		body["isTop"] = fmt.Sprint(action == "pin")
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	if action == "update" || action == "save" {
		var before map[string]any
		if err := postClassResponse(projectPath, cfg, "api", "/api/dashboard/getDashboardFolder",
			map[string]any{"id": body["id"]}, &before); err != nil {
			return fmt.Errorf("dashboard_folder_update_read_before_write_failed: %w", err)
		}
		if err := mergeDashboardFolderUpdateBody(body, before); err != nil {
			return err
		}
	}
	return postClass(stdout, projectPath, cfg, ep.base, ep.path, body)
}

func normalizeDashboardFolderUIAPI(input map[string]any) (map[string]any, error) {
	out := map[string]any{}
	for key, value := range input {
		out[key] = value
	}
	out["folderType"] = "lightningdashboard"
	if visibility := strings.TrimSpace(fmt.Sprint(input["visibility"])); visibility != "" && visibility != "<nil>" {
		value, ok := map[string]string{"all": "0", "private": "1", "selected": "2"}[strings.ToLower(visibility)]
		if !ok {
			return nil, fmt.Errorf("dashboard_folder_visibility_invalid: visibility must be all, private or selected")
		}
		out["viewType"] = value
	}
	if access := strings.TrimSpace(fmt.Sprint(input["defaultAccess"])); access != "" && access != "<nil>" {
		value, ok := map[string]string{"read": "0", "write": "1"}[strings.ToLower(access)]
		if !ok {
			return nil, fmt.Errorf("dashboard_folder_default_access_invalid: defaultAccess must be read or write")
		}
		out["purview"] = value
	}
	if rawShares, exists := input["shares"]; exists {
		shares, ok := rawShares.([]any)
		if !ok {
			return nil, fmt.Errorf("dashboard_folder_shares_invalid: shares must be an array")
		}
		tokens := make([]string, 0, len(shares))
		seen := map[string]bool{}
		for _, value := range shares {
			share, ok := value.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("dashboard_folder_share_invalid: each share must be an object")
			}
			typeName := strings.TrimSpace(fmt.Sprint(share["type"]))
			id := strings.TrimSpace(fmt.Sprint(share["id"]))
			access := strings.ToLower(strings.TrimSpace(fmt.Sprint(share["access"])))
			canonicalTypes := map[string]string{"role": "role", "roleandsub": "RoleAndSub", "user": "user", "group": "group", "partneruser": "partneruser", "partnerrole": "partnerrole"}
			physicalType, validType := canonicalTypes[strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(typeName, "_", ""), "-", ""))]
			if !validType || id == "" || (access != "read" && access != "write") {
				return nil, fmt.Errorf("dashboard_folder_share_invalid: each share requires a supported type, id and access=read|write")
			}
			key := strings.ToLower(physicalType + "\x00" + id)
			if seen[key] {
				return nil, fmt.Errorf("dashboard_folder_share_duplicate: %s-%s", physicalType, id)
			}
			seen[key] = true
			suffix := "0"
			if access == "write" {
				suffix = "1"
			}
			tokens = append(tokens, physicalType+"-"+id+"-"+suffix)
		}
		out["folderUser"] = strings.Join(tokens, ",")
	}
	if rawIDs, exists := input["dashboardIds"]; exists {
		ids, ok := rawIDs.([]any)
		if !ok {
			return nil, fmt.Errorf("dashboard_folder_dashboard_ids_invalid: dashboardIds must be an array")
		}
		values := make([]string, 0, len(ids))
		seen := map[string]bool{}
		for _, id := range ids {
			value := strings.TrimSpace(fmt.Sprint(id))
			if value == "" || value == "<nil>" {
				return nil, fmt.Errorf("dashboard_folder_dashboard_ids_invalid: dashboardIds must not contain empty ids")
			}
			if seen[strings.ToLower(value)] {
				return nil, fmt.Errorf("dashboard_folder_dashboard_duplicate: %s", value)
			}
			seen[strings.ToLower(value)] = true
			values = append(values, value)
		}
		out["selectedDashboardIds"] = strings.Join(values, ",")
	}
	delete(out, "visibility")
	delete(out, "defaultAccess")
	delete(out, "shares")
	delete(out, "dashboardIds")
	delete(out, "expectedRevision")
	return out, nil
}

func mergeDashboardFolderUpdateBody(body map[string]any, response map[string]any) error {
	data, ok := response["data"].(map[string]any)
	if !ok {
		return fmt.Errorf("dashboard_folder_update_read_before_write_failed: detail response has no data")
	}
	folder, ok := data["folder"].(map[string]any)
	if !ok {
		return fmt.Errorf("dashboard_folder_update_read_before_write_failed: detail response has no folder")
	}
	fill := func(key string, source any) {
		if _, exists := body[key]; !exists {
			body[key] = source
		}
	}
	fill("name", folder["name"])
	fill("viewType", folder["viewType"])
	fill("purview", folder["purview"])
	if _, exists := body["folderUser"]; !exists {
		body["folderUser"] = dashboardFolderSelectedShares(data)
	}
	if _, exists := body["selectedDashboardIds"]; !exists {
		body["selectedDashboardIds"] = dashboardFolderSelectedIDs(data["selectDashboardList"])
	}
	if strings.TrimSpace(fmt.Sprint(body["name"])) == "" || strings.TrimSpace(fmt.Sprint(body["viewType"])) == "" {
		return fmt.Errorf("dashboard_folder_update_read_before_write_failed: detail response omitted name or viewType")
	}
	return nil
}

func dashboardFolderSelectedShares(data map[string]any) string {
	sections := []struct{ key, prefix string }{
		{"selectRoleList", "role"}, {"selectRoleAndSubList", "RoleAndSub"},
		{"selectUserList", "user"}, {"selectGroupList", "group"},
		{"selectPartnerUserList", "partneruser"}, {"selectPartnerRoleList", "partnerrole"},
	}
	tokens := []string{}
	for _, section := range sections {
		values, _ := data[section.key].([]any)
		for _, value := range values {
			item, ok := value.(map[string]any)
			if !ok {
				continue
			}
			id := strings.TrimSpace(fmt.Sprint(item["id"]))
			if id == "" || id == "<nil>" {
				continue
			}
			for _, prefix := range []string{"role", "RoleAndSub", "user", "group", "partneruser", "partnerrole"} {
				id = strings.TrimPrefix(id, prefix+"-")
			}
			access := "0"
			if strings.TrimSpace(fmt.Sprint(item["purview"])) == "1" {
				access = "1"
			}
			tokens = append(tokens, section.prefix+"-"+id+"-"+access)
		}
	}
	return strings.Join(tokens, ",")
}

func dashboardFolderSelectedIDs(raw any) string {
	values, _ := raw.([]any)
	ids := make([]string, 0, len(values))
	for _, value := range values {
		if item, ok := value.(map[string]any); ok {
			if id := strings.TrimSpace(fmt.Sprint(item["id"])); id != "" && id != "<nil>" {
				ids = append(ids, id)
			}
		}
	}
	return strings.Join(ids, ",")
}

func handleView(action string, args []string, stdout io.Writer, cwd string) error {
	ep, ok := genericEndpoints["view"][action]
	if !ok {
		return fmt.Errorf("unsupported view action: %s", action)
	}
	projectPath := firstArg(args, cwd)
	rest := []string{}
	if len(args) > 0 {
		rest = args[1:]
	}
	body, err := viewUIAPIBody(action, rest)
	if err != nil {
		return err
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	if action == "delete" && viewText(body["objId"]) == "" {
		var detail map[string]any
		if err := postClassResponse(projectPath, cfg, "api", "/api/view/getViewInfo", body, &detail); err != nil {
			return fmt.Errorf("view_delete_object_resolution_failed: %w", err)
		}
		if success, exists := detail["result"].(bool); exists && !success {
			return fmt.Errorf("view_delete_object_resolution_failed: %v", firstAny(detail["returnInfo"], detail["message"], detail))
		}
		body["objId"] = viewResponseObjectID(detail)
		if viewText(body["objId"]) == "" {
			return fmt.Errorf("view_delete_object_resolution_failed: detail response did not contain objId")
		}
	}
	requestedBody := copyStringAnyMap(body)
	if action == "update" {
		var before map[string]any
		if err := postClassResponse(projectPath, cfg, "api", "/api/view/getViewInfo", body, &before); err != nil {
			return fmt.Errorf("view_update_read_before_write_failed: %w", err)
		}
		if success, exists := before["result"].(bool); exists && !success {
			return fmt.Errorf("view_update_read_before_write_failed: %v", firstAny(before["returnInfo"], before["message"], before))
		}
		if err := mergeViewUpdateBody(body, before); err != nil {
			return err
		}
	}
	var response map[string]any
	if err := postClassResponse(projectPath, cfg, ep.base, ep.path, body, &response); err != nil {
		return err
	}
	if success, exists := response["result"].(bool); exists && !success {
		return fmt.Errorf("view_%s_failed: %v", action, firstAny(response["returnInfo"], response["message"], response))
	}
	if action == "create" || action == "update" || action == "copy" {
		viewID := viewResponseID(response)
		if viewID == "" {
			return fmt.Errorf("view_remote_result_unknown: %s response did not contain the saved view id", action)
		}
		var detail map[string]any
		if err := postClassResponse(projectPath, cfg, "api", "/api/view/getViewInfo",
			map[string]any{"viewId": viewID, "id": viewID, "objId": body["objId"]}, &detail); err != nil {
			return fmt.Errorf("view_remote_result_unknown: %s succeeded but detail readback failed: %w", action, err)
		}
		if success, exists := detail["result"].(bool); exists && !success {
			return fmt.Errorf("view_remote_result_unknown: %s succeeded but detail readback was negative", action)
		}
		if err := verifyViewWriteReadback(action, requestedBody, detail); err != nil {
			return err
		}
		return printJSON(stdout, detail)
	}
	if action == "delete" {
		var readback map[string]any
		if err := postClassResponse(projectPath, cfg, "api", "/api/view/list/getViewList",
			map[string]any{"objId": body["objId"]}, &readback); err != nil {
			return fmt.Errorf("view_remote_result_unknown: delete succeeded but list readback failed: %w", err)
		}
		if success, exists := readback["result"].(bool); exists && !success {
			return fmt.Errorf("view_remote_result_unknown: delete succeeded but list readback was negative")
		}
		if responseContainsViewID(readback, viewText(body["viewId"])) {
			return fmt.Errorf("view_remote_result_unknown: deleted view is still present in list readback")
		}
		return printJSON(stdout, readback)
	}
	if action == "set-default" {
		return readbackViewDefault(stdout, projectPath, cfg, body)
	}
	if action == "reorder" || action == "reorder-public" {
		return readbackViewOrder(stdout, projectPath, cfg, action, body)
	}
	return printJSON(stdout, response)
}

func mergeViewUpdateBody(body map[string]any, response map[string]any) error {
	data, ok := response["data"].(map[string]any)
	if !ok {
		return fmt.Errorf("view_update_read_before_write_failed: detail response has no data")
	}
	info, ok := data["viewInfo"].(map[string]any)
	if !ok {
		return fmt.Errorf("view_update_read_before_write_failed: detail response has no viewInfo")
	}
	fill := func(target string, values ...any) {
		if _, exists := body[target]; exists {
			return
		}
		for _, value := range values {
			if value != nil {
				body[target] = value
				return
			}
		}
	}
	fill("objId", info["objid"], info["objId"])
	fill("label", info["label"])
	fill("filter", info["filter"])
	fill("accesstype", info["accesstype"])
	fill("accessibleuserset", info["accessibleuserset"])
	fill("isUsedForMobile", info["isusedformobile"], info["isUsedForMobile"])
	fill("sortfield", info["sortfield"])
	fill("sortorder", info["sortorder"])
	if _, exists := body["selectedFieldIds"]; !exists {
		body["selectedFieldIds"] = joinViewDetailIDs(data["viewSelectedFieldList"], "fieldId", "field_id", "id")
	}
	if _, exists := body["customButtons"]; !exists {
		body["customButtons"] = joinViewDetailIDs(info["viewButtons"], "button_id", "buttonId", "id")
	}
	if _, exists := body["conditionVals"]; !exists {
		items, _ := data["conditionSelectedFieldList"].([]any)
		filter := ""
		if len(items) > 0 {
			if row, ok := items[0].(map[string]any); ok {
				filter = viewText(firstAny(row["boolfilter"], row["boolFilter"]))
			}
		}
		encoded, err := json.Marshal(map[string]any{"data": items, "filter": filter, "mainObjId": viewText(body["objId"])})
		if err != nil {
			return fmt.Errorf("view_update_read_before_write_failed: cannot preserve conditions: %w", err)
		}
		body["conditionVals"] = string(encoded)
	}
	if viewText(body["objId"]) == "" || viewText(body["selectedFieldIds"]) == "" || viewText(body["label"]) == "" {
		return fmt.Errorf("view_update_read_before_write_failed: detail response is missing required full-form state")
	}
	return nil
}

func joinViewDetailIDs(raw any, keys ...string) string {
	items, _ := raw.([]any)
	ids := make([]string, 0, len(items))
	for _, item := range items {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for _, key := range keys {
			if id := viewText(row[key]); id != "" {
				ids = append(ids, id)
				break
			}
		}
	}
	return strings.Join(ids, ",")
}

func verifyViewWriteReadback(action string, requested map[string]any, response map[string]any) error {
	data, ok := response["data"].(map[string]any)
	if !ok {
		return fmt.Errorf("view_remote_result_unknown: %s detail readback has no data", action)
	}
	info, ok := data["viewInfo"].(map[string]any)
	if !ok {
		return fmt.Errorf("view_remote_result_unknown: %s detail readback has no viewInfo", action)
	}
	checks := []struct {
		requestKey string
		actual     any
	}{
		{"label", info["label"]}, {"objId", firstAny(info["objid"], info["objId"])},
		{"filter", info["filter"]}, {"accesstype", info["accesstype"]},
		{"accessibleuserset", info["accessibleuserset"]},
		{"isUsedForMobile", firstAny(info["isusedformobile"], info["isUsedForMobile"])},
		{"sortfield", info["sortfield"]}, {"sortorder", info["sortorder"]},
		{"selectedFieldIds", joinViewDetailIDs(data["viewSelectedFieldList"], "fieldId", "field_id", "id")},
		{"customButtons", joinViewDetailIDs(info["viewButtons"], "button_id", "buttonId", "id")},
	}
	for _, check := range checks {
		if expected, supplied := requested[check.requestKey]; supplied && viewText(expected) != viewText(check.actual) {
			return fmt.Errorf("view_remote_result_unknown: %s detail readback mismatch for %s", action, check.requestKey)
		}
	}
	if expected, supplied := requested["conditionVals"]; supplied {
		actualItems, _ := data["conditionSelectedFieldList"].([]any)
		actualFilter := ""
		if len(actualItems) > 0 {
			if row, ok := actualItems[0].(map[string]any); ok {
				actualFilter = viewText(firstAny(row["boolfilter"], row["boolFilter"]))
			}
		}
		if viewConditionSignature(expected) != viewConditionSignature(map[string]any{
			"data": actualItems, "filter": actualFilter}) {
			return fmt.Errorf("view_remote_result_unknown: %s detail readback mismatch for conditions", action)
		}
	}
	return nil
}

func viewConditionSignature(raw any) string {
	var payload map[string]any
	switch value := raw.(type) {
	case string:
		if json.Unmarshal([]byte(value), &payload) != nil {
			return "invalid"
		}
	case map[string]any:
		payload = value
	default:
		return "invalid"
	}
	items, _ := payload["data"].([]any)
	parts := make([]string, 0, len(items))
	for _, value := range items {
		row, ok := value.(map[string]any)
		if !ok {
			continue
		}
		parts = append(parts, strings.Join([]string{
			viewText(firstAny(row["fieldId"], row["field_id"])),
			viewText(firstAny(row["op"], row["operator"])),
			viewText(firstAny(row["val"], row["value"])),
			viewText(firstAny(row["endval"], row["endValue"])),
		}, "\x1f"))
	}
	return viewText(payload["filter"]) + "\x1d" + strings.Join(parts, "\x1e")
}

func viewUIAPIBody(action string, args []string) (map[string]any, error) {
	if len(args) == 1 && strings.TrimSpace(args[0]) != "" && (strings.HasPrefix(strings.TrimSpace(args[0]), "{") || strings.HasPrefix(strings.TrimSpace(args[0]), "@") || strings.Contains(args[0], "%7B")) {
		body, err := jsonx.ParseEncodedObject(args[0], "cloudcc "+action+" view")
		if err != nil {
			return nil, err
		}
		normalized := normalizeViewUIAPIBody(body)
		if err := validateViewUIAPIBody(action, body, normalized); err != nil {
			return nil, err
		}
		return normalized, nil
	}
	switch action {
	case "get":
		if len(args) > 1 {
			return nil, fmt.Errorf("cloudcc get view <projectPath> [object]")
		}
		body := map[string]any{}
		if len(args) == 1 {
			body["objId"] = strings.TrimSpace(args[0])
		}
		return body, nil
	case "detail", "delete":
		if len(args) < 1 || len(args) > 2 || strings.TrimSpace(args[0]) == "" {
			return nil, fmt.Errorf("cloudcc %s view <projectPath> <viewId> [objectId]", action)
		}
		body := map[string]any{"viewId": strings.TrimSpace(args[0]), "id": strings.TrimSpace(args[0])}
		if len(args) == 2 {
			body["objId"] = strings.TrimSpace(args[1])
		}
		return body, nil
	case "copy":
		if len(args) != 3 {
			return nil, fmt.Errorf("cloudcc copy view <projectPath> <viewId> <newLabel> <objectId>")
		}
		return map[string]any{"viewId": strings.TrimSpace(args[0]), "label": strings.TrimSpace(args[1]), "objId": strings.TrimSpace(args[2])}, nil
	case "set-default":
		if len(args) != 2 {
			return nil, fmt.Errorf("cloudcc set-default view <projectPath> <objectId> <viewId>")
		}
		return map[string]any{"objId": strings.TrimSpace(args[0]), "defaultViewId": strings.TrimSpace(args[1])}, nil
	case "get-default", "get-order", "list-public-order":
		if len(args) != 1 {
			return nil, fmt.Errorf("cloudcc %s view <projectPath> <objectId>", action)
		}
		return map[string]any{"objId": strings.TrimSpace(args[0])}, nil
	case "reorder", "reorder-public":
		if len(args) != 2 {
			return nil, fmt.Errorf("cloudcc %s view <projectPath> <objectId> <semicolon-viewIds>", action)
		}
		return map[string]any{"objId": strings.TrimSpace(args[0]), "viewIds": strings.TrimSpace(args[1])}, nil
	case "create", "update":
		return nil, fmt.Errorf("cloudcc %s view <projectPath> <encodedJson>", action)
	default:
		return nil, fmt.Errorf("unsupported view action: %s", action)
	}
}

func validateViewUIAPIBody(action string, source map[string]any, normalized map[string]any) error {
	if action == "create" {
		if viewText(normalized["objId"]) == "" || viewText(normalized["label"]) == "" {
			return fmt.Errorf("view_create_required_fields: objectId and label are required")
		}
		if viewText(normalized["selectedFieldIds"]) == "" {
			return fmt.Errorf("view_fields_required: create requires at least one field ID")
		}
	}
	if action == "update" {
		if viewText(normalized["viewId"]) == "" {
			return fmt.Errorf("view_update_selector_required: id or viewId is required")
		}
	}
	if action == "create" || action == "update" {
		if _, supplied := source["fields"]; supplied && viewText(normalized["selectedFieldIds"]) == "" {
			return fmt.Errorf("view_fields_required: fields must contain at least one field ID")
		}
	}
	if action == "update" {
		if buttons, supplied := source["buttonIds"].([]any); supplied && len(buttons) == 0 {
			return fmt.Errorf("view_uiapi_button_clear_unsupported: current main-api saveView does not clear an empty customButtons collection")
		}
	}
	if visibility, ok := source["visibility"].(map[string]any); ok && viewText(visibility["type"]) == "members" {
		members, ok := visibility["memberIds"].([]any)
		if !ok || len(members) == 0 {
			return fmt.Errorf("view_visibility_members_required: members visibility requires memberIds")
		}
		for _, member := range members {
			if !validViewVisibilityMember(viewText(member)) {
				return fmt.Errorf("view_visibility_member_invalid: %s", viewText(member))
			}
		}
	}
	return nil
}

func normalizeViewUIAPIBody(body map[string]any) map[string]any {
	out := copyStringAnyMap(body)
	copyAlias := func(target string, sources ...string) {
		if viewText(out[target]) != "" {
			return
		}
		for _, source := range sources {
			if value, ok := out[source]; ok {
				out[target] = value
				return
			}
		}
	}
	copyAlias("objId", "objectId", "object")
	copyAlias("viewId", "id", "sourceViewId")
	copyAlias("isUsedForMobile", "mobileEnabled")
	if raw, ok := out["fields"].([]any); ok {
		ids := make([]string, 0, len(raw))
		for _, item := range raw {
			if row, ok := item.(map[string]any); ok {
				ids = append(ids, viewText(firstAny(row["fieldId"], row["id"])))
			} else {
				ids = append(ids, viewText(item))
			}
		}
		out["selectedFieldIds"] = strings.Join(nonBlankViewIDs(ids), ",")
	}
	if raw, ok := out["buttonIds"].([]any); ok {
		ids := make([]string, 0, len(raw))
		for _, item := range raw {
			ids = append(ids, viewText(item))
		}
		out["customButtons"] = strings.Join(nonBlankViewIDs(ids), ",")
	}
	if scope, ok := out["filterScope"].(map[string]any); ok {
		switch viewText(scope["type"]) {
		case "mine":
			out["filter"] = "1"
		case "queue":
			out["filter"] = scope["queueId"]
		default:
			out["filter"] = "0"
		}
	}
	if visibility, ok := out["visibility"].(map[string]any); ok {
		switch viewText(visibility["type"]) {
		case "allUsers":
			out["accesstype"] = "fshareall"
		case "members":
			out["accesstype"] = "fsharegroups"
		default:
			out["accesstype"] = "fsharenone"
		}
		if members, ok := visibility["memberIds"].([]any); ok {
			ids := make([]string, 0, len(members))
			for _, item := range members {
				id := viewText(item)
				if !validViewVisibilityMember(id) {
					continue
				}
				ids = append(ids, id)
			}
			out["accessibleuserset"] = strings.Join(nonBlankViewIDs(ids), ",")
		}
	}
	if conditions, ok := out["conditions"].(map[string]any); ok {
		legacy := map[string]any{
			"data":      normalizeViewConditions(conditions["items"]),
			"filter":    viewText(conditions["expression"]),
			"mainObjId": viewText(out["objId"]),
		}
		if encoded, err := json.Marshal(legacy); err == nil {
			out["conditionVals"] = string(encoded)
		}
	}
	if sort, ok := out["sort"].(map[string]any); ok {
		out["sortfield"] = sort["fieldId"]
		out["sortorder"] = sort["direction"]
	}
	return out
}

func normalizeViewConditions(raw any) []any {
	items, _ := raw.([]any)
	out := make([]any, 0, len(items))
	for _, value := range items {
		item, ok := value.(map[string]any)
		if !ok {
			continue
		}
		row := map[string]any{
			"fieldId": viewText(firstAny(item["fieldId"], item["field"])),
			"op":      viewLegacyOperator(viewText(firstAny(item["operator"], item["op"]))),
		}
		if typed, ok := item["value"].(map[string]any); ok {
			row["val"] = typed["value"]
			if end, exists := typed["endValue"]; exists {
				row["endval"] = end
			}
		} else {
			row["val"] = item["value"]
		}
		out = append(out, row)
	}
	return out
}

func viewLegacyOperator(value string) string {
	if mapped, ok := map[string]string{
		"eq": "e", "ne": "n", "lt": "l", "gt": "g", "lessOrEqual": "m",
		"greaterOrEqual": "h", "contains": "c", "notContains": "k", "startsWith": "s", "inRange": "o",
	}[value]; ok {
		return mapped
	}
	return value
}

func validViewVisibilityMember(value string) bool {
	parts := strings.SplitN(value, ":", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
		return false
	}
	switch parts[0] {
	case "User", "Role", "RoleAndSub", "Group":
		return true
	default:
		return false
	}
}

func readbackViewDefault(stdout io.Writer, projectPath string, cfg config.Config, body map[string]any) error {
	var readback map[string]any
	if err := postClassResponse(projectPath, cfg, "api", "/api/view/list/getDefaultView",
		map[string]any{"objId": body["objId"]}, &readback); err != nil {
		return fmt.Errorf("view_remote_result_unknown: set-default succeeded but readback failed: %w", err)
	}
	if success, exists := readback["result"].(bool); exists && !success {
		return fmt.Errorf("view_remote_result_unknown: set-default succeeded but readback was negative")
	}
	if viewResponseID(readback) != viewText(body["defaultViewId"]) {
		return fmt.Errorf("view_remote_result_unknown: default readback does not match requested view")
	}
	return printJSON(stdout, readback)
}

func readbackViewOrder(stdout io.Writer, projectPath string, cfg config.Config, action string, body map[string]any) error {
	path := "/api/view/getSortView"
	if action == "reorder-public" {
		path = "/api/view/list/getObjectViewList"
	}
	var readback map[string]any
	if err := postClassResponse(projectPath, cfg, "api", path, map[string]any{"objId": body["objId"]}, &readback); err != nil {
		return fmt.Errorf("view_remote_result_unknown: %s succeeded but readback failed: %w", action, err)
	}
	if success, exists := readback["result"].(bool); exists && !success {
		return fmt.Errorf("view_remote_result_unknown: %s succeeded but readback was negative", action)
	}
	want := splitViewOrder(viewText(body["viewIds"]))
	got := responseViewIDs(readback)
	if len(got) < len(want) || !reflect.DeepEqual(got[:len(want)], want) {
		return fmt.Errorf("view_remote_result_unknown: %s readback order does not match requested prefix", action)
	}
	return printJSON(stdout, readback)
}

func splitViewOrder(value string) []string {
	out := []string{}
	for _, item := range strings.Split(value, ";") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func responseViewIDs(response map[string]any) []string {
	data, _ := response["data"].([]any)
	out := make([]string, 0, len(data))
	for _, item := range data {
		if row, ok := item.(map[string]any); ok {
			if id := viewText(firstAny(row["id"], row["viewId"])); id != "" {
				out = append(out, id)
			}
		}
	}
	return out
}

func responseContainsViewID(response map[string]any, id string) bool {
	for _, candidate := range responseViewIDs(response) {
		if candidate == id {
			return true
		}
	}
	return false
}

func nonBlankViewIDs(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, strings.TrimSpace(value))
		}
	}
	return out
}
func viewText(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
func viewResponseID(response map[string]any) string {
	if data, ok := response["data"].(map[string]any); ok {
		return viewText(firstAny(data["id"], data["viewId"]))
	}
	return viewText(firstAny(response["id"], response["viewId"]))
}

func viewResponseObjectID(response map[string]any) string {
	if data, ok := response["data"].(map[string]any); ok {
		return viewText(firstAny(data["objId"], data["objectId"]))
	}
	return viewText(firstAny(response["objId"], response["objectId"]))
}

func isReportShortcutResource(resource string) bool {
	switch resource {
	case "report", "reports", "reportTabular", "reportSummary", "reportMatrix", "reportRatio", "reportFolder":
		return true
	default:
		return false
	}
}

func handleReportShortcut(ep endpoint, action string, resource string, args []string, stdout io.Writer, cwd string) error {
	projectPath := firstArg(args, cwd)
	body, err := msapi.NormalizeReportShortcut(action, resource, argsAfterProject(args))
	if err != nil {
		return err
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	return postClass(stdout, projectPath, cfg, ep.base, ep.path, body)
}

func argsAfterProject(args []string) []string {
	if len(args) <= 1 {
		return nil
	}
	return args[1:]
}

func handleScheduleJob(action string, args []string, stdout io.Writer, cwd string) error {
	byAction := genericEndpoints["scheduleJob"]
	ep, ok := byAction[action]
	if !ok {
		return fmt.Errorf("unsupported scheduleJob action: %s", action)
	}
	if action != "getList" {
		return callGeneric(ep, action, "scheduleJob", args, stdout, cwd)
	}

	projectPath := firstArg(args, cwd)
	body := map[string]any{
		"prefix":        "ccp",
		"searchKeyWord": "",
		"page":          1,
		"pageSize":      9999,
	}
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
		overrides, err := jsonx.ParseEncodedObject(args[1], "getList scheduleJob")
		if err != nil {
			return err
		}
		for key, value := range overrides {
			body[key] = value
		}
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	return postClass(stdout, projectPath, cfg, ep.base, ep.path, body)
}

func handleUser(action string, args []string, stdout io.Writer, cwd string) error {
	ep, ok := genericEndpoints["user"][action]
	if !ok {
		return fmt.Errorf("unsupported user action: %s", action)
	}
	projectPath := firstArg(args, cwd)
	rest := argsAfterProject(args)
	body, err := userRequestBody(action, rest)
	if err != nil {
		return err
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	return postClass(stdout, projectPath, cfg, ep.base, ep.path, body)
}

func handlePublicGroup(action string, args []string, stdout io.Writer, cwd string) error {
	ep, ok := genericEndpoints["publicGroup"][action]
	if !ok {
		return fmt.Errorf("unsupported publicGroup action: %s", action)
	}
	projectPath := firstArg(args, cwd)
	rest := argsAfterProject(args)
	body, err := publicGroupUIAPIRequestBody(action, rest)
	if err != nil {
		return err
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	if action != "create" && action != "update" && action != "save" && action != "assign" {
		return postClass(stdout, projectPath, cfg, ep.base, ep.path, body)
	}
	if err := validatePublicGroupUIAPIUsers(projectPath, cfg, body); err != nil {
		return err
	}
	var writeResponse map[string]any
	if err := postClassResponse(projectPath, cfg, ep.base, ep.path, body, &writeResponse); err != nil {
		return err
	}
	groupID := publicGroupText(body["id"])
	if groupID == "" {
		groupID = publicGroupResponseID(writeResponse)
	}
	if groupID == "" {
		return printJSON(stdout, map[string]any{"write": writeResponse,
			"readback": map[string]any{"status": "unavailable", "reason": "public_group_id_missing_in_save_response"}})
	}
	var readback map[string]any
	if err := postClassResponse(projectPath, cfg, "setup", "/api/publicGroup/detail",
		map[string]any{"id": groupID, "groupId": groupID}, &readback); err != nil {
		return err
	}
	return printJSON(stdout, map[string]any{"write": writeResponse, "readback": readback})
}

func validatePublicGroupUIAPIUsers(projectPath string, cfg config.Config, body map[string]any) error {
	var users []string
	for _, item := range strings.Split(publicGroupText(body["selecteditems"]), ",") {
		kind, id, _ := strings.Cut(item, ":")
		if kind == "User" {
			users = append(users, id)
		}
	}
	if len(users) == 0 {
		return nil
	}
	// Query without a group ID so selected users are included in UserList.
	var response map[string]any
	if err := postClassResponse(projectPath, cfg, "setup", "/api/publicGroup/getPermissionDataJson",
		map[string]any{}, &response); err != nil {
		return err
	}
	data, _ := response["data"].(map[string]any)
	if nested, ok := data["data"].(map[string]any); ok {
		data = nested
	}
	candidates, _ := data["UserList"].([]any)
	eligible := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		if user, ok := candidate.(map[string]any); ok {
			eligible[publicGroupText(user["id"])] = true
		}
	}
	for _, id := range users {
		if id == "" || !eligible[id] {
			return fmt.Errorf("public_group_provider_capability_unsupported: user %q is not an eligible Lightning candidate; use MSAPI for disabled users", id)
		}
	}
	return nil
}

func publicGroupResponseID(response map[string]any) string {
	if response == nil {
		return ""
	}
	for _, key := range []string{"id", "groupId", "publicGroupId"} {
		if value := publicGroupText(response[key]); value != "" {
			return value
		}
	}
	for _, key := range []string{"data", "result", "publicGroup"} {
		if nested, ok := response[key].(map[string]any); ok {
			if value := publicGroupResponseID(nested); value != "" {
				return value
			}
		}
	}
	return ""
}

func publicGroupUIAPIRequestBody(action string, args []string) (map[string]any, error) {
	if action == "candidates" && len(args) > 0 && args[len(args)-1] == "--include-inactive" {
		return nil, fmt.Errorf("public_group_provider_capability_unsupported: disabled user candidates require MSAPI")
	}
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		switch action {
		case "get", "getList", "candidates", "newInfo", "popup":
			return map[string]any{}, nil
		default:
			return nil, fmt.Errorf("cloudcc %s publicGroup <projectPath> <selector-or-encodedJson>", action)
		}
	}
	if action == "update" || action == "save" || action == "assign" {
		if len(args) == 2 && strings.TrimSpace(args[0]) != "" {
			body, err := jsonx.ParseEncodedObject(args[1], "cloudcc "+action+" publicGroup")
			if err != nil {
				return nil, err
			}
			if _, exists := body["id"]; !exists {
				body["id"] = strings.TrimSpace(args[0])
			}
			return normalizePublicGroupUIAPISaveBody(action, body)
		}
	}
	if body, err := jsonx.ParseEncodedObject(args[0], "cloudcc "+action+" publicGroup"); err == nil {
		if action == "create" || action == "update" || action == "save" || action == "assign" {
			return normalizePublicGroupUIAPISaveBody(action, body)
		}
		return body, nil
	}
	selector := strings.TrimSpace(args[0])
	switch action {
	case "detail", "editInfo", "delete":
		return map[string]any{"id": selector, "groupId": selector}, nil
	case "get", "getList":
		return map[string]any{"searchKeyWord": selector}, nil
	case "candidates", "newInfo", "popup":
		return map[string]any{"id": selector, "groupId": selector}, nil
	default:
		return nil, fmt.Errorf("cloudcc %s publicGroup expects an encoded JSON body", action)
	}
}

func normalizePublicGroupUIAPISaveBody(action string, body map[string]any) (map[string]any, error) {
	result := copyStringAnyMap(body)
	if action == "create" {
		if _, supplied := result["id"]; supplied {
			return nil, fmt.Errorf("public_group_explicit_id_requires_msapi: create id is supported only by the MSAPI provider")
		}
	}
	if selector := publicGroupText(result["selector"]); selector != "" {
		if _, exists := result["id"]; !exists {
			result["id"] = selector
		}
		delete(result, "selector")
	}
	if action == "assign" {
		mode := strings.ToLower(publicGroupText(result["mode"]))
		if mode != "" && mode != "replace" {
			return nil, fmt.Errorf("Lightning UIAPI publicGroup assignment supports mode=replace only; use the MSAPI provider for add/remove diffs")
		}
		delete(result, "mode")
	}
	members, exists := result["members"]
	if !exists {
		if (action == "create" || action == "assign") && publicGroupText(result["selecteditems"]) == "" {
			return nil, fmt.Errorf("public_group_provider_capability_unsupported: empty public group membership requires MSAPI")
		}
		return result, nil
	}
	items, ok := members.([]any)
	if !ok {
		return nil, fmt.Errorf("publicGroup members must be an array")
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("public_group_provider_capability_unsupported: empty public group membership requires MSAPI")
	}
	selected := make([]string, 0, len(items))
	for index, raw := range items {
		member, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("publicGroup members[%d] must be an object", index)
		}
		selector := publicGroupText(member["selector"])
		if selector == "" {
			selector = publicGroupText(member["id"])
		}
		if selector == "" {
			return nil, fmt.Errorf("publicGroup members[%d] requires selector or id", index)
		}
		storageType, err := publicGroupStorageType(publicGroupText(member["type"]))
		if err != nil {
			return nil, fmt.Errorf("publicGroup members[%d]: %w", index, err)
		}
		if storageType == "User" && member["active"] == false {
			return nil, fmt.Errorf("public_group_provider_capability_unsupported: disabled user membership requires MSAPI")
		}
		if strings.ContainsAny(selector, ",:") {
			return nil, fmt.Errorf("publicGroup members[%d] requires a platform ID without commas or colons", index)
		}
		selected = append(selected, storageType+":"+selector)
	}
	delete(result, "members")
	result["selecteditems"] = strings.Join(selected, ",")
	return result, nil
}

func publicGroupText(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func publicGroupStorageType(value string) (string, error) {
	switch strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(value), "-", ""), "_", "")) {
	case "user":
		return "User", nil
	case "role":
		return "Role", nil
	case "roleandsubordinates", "roleandsub":
		return "RoleAndSub", nil
	case "publicgroup", "group":
		return "Group", nil
	default:
		return "", fmt.Errorf("unsupported member type %q; expected user, role, roleAndSubordinates, or publicGroup", value)
	}
}

func userRequestBody(action string, args []string) (map[string]any, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		switch action {
		case "get", "query", "getList", "views", "queryViews", "newInfo", "addUserQuery":
			return map[string]any{}, nil
		default:
			return nil, fmt.Errorf("cloudcc %s user <projectPath> <encodedJson-or-userId>", action)
		}
	}
	if body, err := jsonx.ParseEncodedObject(args[0], "cloudcc "+action+" user"); err == nil {
		return normalizeUserRequestBody(action, body)
	}
	if action == "create" && len(args) >= 2 {
		form := map[string]any{
			"name":      strings.TrimSpace(args[0]),
			"profileId": strings.TrimSpace(args[1]),
		}
		if len(args) >= 3 && strings.TrimSpace(args[2]) != "" {
			form["email"] = strings.TrimSpace(args[2])
		}
		return userDataJsonBody(form, true)
	}
	id := strings.TrimSpace(args[0])
	switch action {
	case "detail", "view", "editInfo":
		return map[string]any{"userId": id, "id": id}, nil
	case "resetpw", "unlock", "unlocked", "unBindMfa", "mfa-unbind":
		return map[string]any{"userId": id, "id": id, "checkedid": id}, nil
	case "delete", "deactivate", "disable":
		return userDataJsonBody(map[string]any{"id": id, "isusing": "false"}, false)
	default:
		return nil, fmt.Errorf("cloudcc %s user expects an encoded JSON body", action)
	}
}

func normalizeUserRequestBody(action string, body map[string]any) (map[string]any, error) {
	switch action {
	case "create", "save":
		return normalizeUserSaveBody(body, true)
	case "update", "editSave":
		return normalizeUserSaveBody(body, false)
	case "delete", "deactivate", "disable":
		form := copyStringAnyMap(body)
		form["isusing"] = "false"
		return userDataJsonBody(form, false)
	default:
		return body, nil
	}
}

func normalizeUserSaveBody(body map[string]any, allowSendEmail bool) (map[string]any, error) {
	if _, exists := body["dataJson"]; exists {
		return body, nil
	}
	return userDataJsonBody(body, allowSendEmail)
}

func userDataJsonBody(form map[string]any, allowSendEmail bool) (map[string]any, error) {
	payload := copyStringAnyMap(form)
	sendEmail := false
	if allowSendEmail {
		sendEmail = truthy(payload["sendemail"]) || truthy(payload["sendEmail"]) || truthy(payload["isSendEmail"])
	}
	delete(payload, "sendemail")
	delete(payload, "sendEmail")
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"dataJson": string(bodyBytes)}
	if allowSendEmail {
		body["sendemail"] = sendEmail
	}
	return body, nil
}

func truthy(value any) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		switch strings.ToLower(strings.TrimSpace(typed)) {
		case "true", "1", "yes", "y":
			return true
		}
	case float64:
		return typed != 0
	case int:
		return typed != 0
	}
	return false
}

func handlePageLayout(action string, args []string, stdout io.Writer, _ io.Writer, cwd string) error {
	if len(args) > 1 {
		if kind := normalizePageLayoutKind(args[1]); kind != "" {
			return handlePageLayoutKind(action, kind, args, stdout, cwd)
		}
	}
	switch action {
	case "detail":
		return pageLayoutDetail(args, stdout, cwd)
	case "get":
		return pageLayoutList(args, stdout, cwd)
	case "update", "save":
		return pageLayoutSave(args, stdout, cwd)
	default:
		if _, ok := genericEndpoints["pagelayout"][action]; ok {
			return callGeneric(genericEndpoints["pagelayout"][action], action, "pagelayout", args, stdout, cwd)
		}
	}
	return fmt.Errorf("unsupported pagelayout action: %s", action)
}

func normalizePageLayoutKind(value string) string {
	switch strings.TrimSpace(value) {
	case "pc", "desktop":
		return "pc"
	case "mobile", "mobileLayout", "mobile-layout":
		return "mobile"
	case "row", "line", "lineLayout", "rowLayout", "multi", "multiLayout", "multi-layout":
		return "row"
	case "hover", "mini", "hoverLayout", "miniLayout", "mini-layout":
		return "hover"
	case "dynamic", "dynamicLayout", "dynamic-layout":
		return "dynamic"
	case "dynamic-main-condition", "dynamicMainCondition", "main-condition":
		return "dynamic-main-condition"
	case "dynamic-second-condition", "dynamicSecondCondition", "second-condition":
		return "dynamic-second-condition"
	case "dynamic-action", "dynamicAction":
		return "dynamic-action"
	default:
		return ""
	}
}

func handlePageLayoutKind(action string, kind string, args []string, stdout io.Writer, cwd string) error {
	projectPath := firstArg(args, cwd)
	rest := args[2:]
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	switch kind {
	case "pc":
		return handlePageLayout(action, append([]string{projectPath}, rest...), stdout, nil, cwd)
	case "mobile":
		return handlePageLayoutMobile(action, projectPath, rest, stdout, cfg)
	case "row":
		return handlePageLayoutRow(action, projectPath, rest, stdout, cfg)
	case "hover":
		return handlePageLayoutHover(action, projectPath, rest, stdout, cfg)
	case "dynamic":
		return handlePageLayoutDynamic(action, projectPath, rest, stdout, cfg)
	case "dynamic-main-condition", "dynamic-second-condition", "dynamic-action":
		return handlePageLayoutDynamicChild(action, kind, projectPath, rest, stdout, cfg)
	default:
		return fmt.Errorf("unsupported pagelayout kind: %s", kind)
	}
}

func handlePageLayoutMobile(action string, projectPath string, args []string, stdout io.Writer, cfg config.Config) error {
	switch action {
	case "detail", "editInfo":
		if len(args) < 2 {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> mobile <objId> <layoutId>", action)
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/modifyLayoutLightning/queryLayout",
			map[string]any{"objId": args[0], "layoutId": args[1], "type": "mobile"})
	case "update", "save":
		if len(args) < 2 {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> mobile <layoutId> <encodedLayoutJSON>", action)
		}
		layout, err := parsePageLayoutEncodedObject(args[1], "cloudcc "+action+" pagelayout mobile")
		if err != nil {
			return err
		}
		layoutJSON, err := normalizePageLayoutJSON(layout, args[0])
		if err != nil {
			return err
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/modifyLayoutLightning/saveLayout",
			map[string]any{"layoutId": args[0], "layoutJson": layoutJSON, "type": "mobile"})
	case "buttons", "queryButtons", "query-buttons":
		if len(args) < 1 {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> mobile <layoutId>", action)
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/modifyLayoutLightning/queryMobileLayoutButton",
			map[string]any{"layoutId": args[0], "type": "mobile"})
	default:
		return fmt.Errorf("unsupported mobile pagelayout action: %s", action)
	}
}

func handlePageLayoutRow(action string, projectPath string, args []string, stdout io.Writer, cfg config.Config) error {
	switch action {
	case "detail", "get", "query":
		if len(args) < 2 {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> row <prefix> <layoutId>", action)
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/modifyLayoutLightning/queryMultiLayout",
			map[string]any{"prefix": args[0], "layoutId": args[1]})
	case "update", "save":
		if len(args) < 3 {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> row <layoutId> <requiredFieldIds> <optionalFieldIds>", action)
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/modifyLayoutLightning/saveMultiLayout",
			map[string]any{"layoutId": args[0], "selectedrequiredFields": args[1], "selectedFieldIds": args[2]})
	default:
		return fmt.Errorf("unsupported row pagelayout action: %s", action)
	}
}

func handlePageLayoutHover(action string, projectPath string, args []string, stdout io.Writer, cfg config.Config) error {
	switch action {
	case "detail", "get", "query":
		if len(args) < 1 {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> hover <layoutId>", action)
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/modifyLayoutLightning/queryMiniLayout",
			map[string]any{"layoutId": args[0]})
	case "update", "save":
		if len(args) < 2 {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> hover <layoutId> <fieldIds> [miniRelationlistJSON]", action)
		}
		body := map[string]any{"layoutId": args[0], "selectedFieldIds": args[1]}
		if len(args) > 2 && strings.TrimSpace(args[2]) != "" {
			body["miniRelationlistjson"] = args[2]
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/modifyLayoutLightning/saveMiniLayout", body)
	default:
		return fmt.Errorf("unsupported hover pagelayout action: %s", action)
	}
}

func handlePageLayoutDynamic(action string, projectPath string, args []string, stdout io.Writer, cfg config.Config) error {
	switch action {
	case "get", "getList", "list":
		if len(args) < 1 {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> dynamic <layoutId>", action)
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/dynamicPageLayout/getDynamicLayoutList",
			map[string]any{"layoutId": args[0]})
	case "detail", "editInfo":
		if len(args) < 1 {
			return fmt.Errorf("cloudcc %s pagelayout <projectPath> dynamic <dynamicLayoutId>", action)
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/dynamicPageLayout/queryDynamicPageLayout",
			map[string]any{"dynamicId": args[0]})
	case "create", "add":
		body, err := pageLayoutDynamicBody(args, "cloudcc "+action+" pagelayout dynamic")
		if err != nil {
			return err
		}
		return createNativeDynamicLayout(stdout, projectPath, cfg, body)
	case "update", "save", "editSave":
		body, err := pageLayoutDynamicBody(args, "cloudcc "+action+" pagelayout dynamic")
		if err != nil {
			return err
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/dynamicPageLayout/editDynamic", body)
	case "enable", "activate":
		return pageLayoutDynamicActive(projectPath, args, stdout, cfg, true)
	case "disable", "deactivate":
		return pageLayoutDynamicActive(projectPath, args, stdout, cfg, false)
	case "delete", "remove":
		if len(args) < 1 {
			return fmt.Errorf("cloudcc delete pagelayout <projectPath> dynamic <dynamicLayoutId>")
		}
		return postClass(stdout, projectPath, cfg, "setup", "/api/dynamicPageLayout/deleteDynamicLayout",
			map[string]any{"id": args[0]})
	default:
		return fmt.Errorf("unsupported dynamic pagelayout action: %s", action)
	}
}

func handlePageLayoutDynamicChild(action string, kind string, projectPath string, args []string, stdout io.Writer, cfg config.Config) error {
	body, err := pageLayoutDynamicBody(args, "cloudcc "+action+" pagelayout "+kind)
	if err != nil {
		return err
	}
	if kind == "dynamic-main-condition" && (action == "create" || action == "update" || action == "save") {
		if err := dynamiclayout.Condition(body, "mainCondition", 1); err != nil {
			return err
		}
		if dynamiclayout.Text(body, "dynamicId") == "" {
			return fmt.Errorf("dynamicId is required")
		}
		if action != "create" && body["mainConditionId"] == nil {
			body["mainConditionId"] = body["id"]
		}
		if action != "create" && dynamiclayout.Text(body, "mainConditionId") == "" {
			return fmt.Errorf("mainConditionId is required for update")
		}
	}
	paths := map[string]map[string]string{
		"dynamic-main-condition": {
			"create": "/api/dynamicPageLayout/saveMainCondition",
			"update": "/api/dynamicPageLayout/saveMainCondition",
			"save":   "/api/dynamicPageLayout/saveMainCondition",
			"delete": "/api/dynamicPageLayout/deleteMainCondition",
		},
		"dynamic-second-condition": {
			"create": "/api/dynamicPageLayout/saveSecondCondition",
			"update": "/api/dynamicPageLayout/saveSecondCondition",
			"save":   "/api/dynamicPageLayout/saveSecondCondition",
			"delete": "/api/dynamicPageLayout/deleteSecondCondition",
		},
		"dynamic-action": {
			"create": "/api/dynamicPageLayout/saveAction",
			"update": "/api/dynamicPageLayout/saveAction",
			"save":   "/api/dynamicPageLayout/saveAction",
			"delete": "/api/dynamicPageLayout/deleteAction",
		},
	}
	path := paths[kind][action]
	if path == "" {
		return fmt.Errorf("unsupported %s pagelayout action: %s", kind, action)
	}
	return postClass(stdout, projectPath, cfg, "setup", path, body)
}

func pageLayoutDynamicActive(projectPath string, args []string, stdout io.Writer, cfg config.Config, active bool) error {
	if len(args) < 1 {
		return fmt.Errorf("cloudcc enable|disable pagelayout <projectPath> dynamic <dynamicLayoutId>")
	}
	body := map[string]any{"id": args[0], "isActive": active}
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
		overrides, err := parsePageLayoutEncodedObject(args[1], "cloudcc enable|disable pagelayout dynamic")
		if err != nil {
			return err
		}
		for key, value := range overrides {
			body[key] = value
		}
		body["id"] = args[0]
		body["isActive"] = active
	}
	return postClass(stdout, projectPath, cfg, "setup", "/api/dynamicPageLayout/editDynamic", body)
}

func pageLayoutDynamicBody(args []string, usage string) (map[string]any, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return nil, fmt.Errorf("%s requires an encoded JSON body", usage)
	}
	body, err := dynamiclayout.ParseBody(args[0], usage)
	if err == nil {
		return body, nil
	}
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
		body, err = dynamiclayout.ParseBody(args[1], usage)
		if err != nil {
			return nil, err
		}
		if _, ok := body["layoutId"]; !ok {
			body["layoutId"] = args[0]
		}
		return body, nil
	}
	return nil, err
}

func parsePageLayoutEncodedObject(value string, usage string) (map[string]any, error) {
	body, err := jsonx.ParseEncodedObject(value, usage)
	if err == nil {
		return body, nil
	}
	var raw map[string]any
	if err2 := json.Unmarshal([]byte(value), &raw); err2 == nil {
		return raw, nil
	}
	return nil, err
}

func handleMenu(action string, args []string, stdout io.Writer, cwd string) error {
	if action != "update" {
		ep, ok := genericEndpoints["menu"][action]
		if !ok {
			return fmt.Errorf("unsupported menu action: %s", action)
		}
		return callGeneric(ep, action, "menu", args, stdout, cwd)
	}
	if len(args) < 2 {
		return fmt.Errorf("cloudcc update menu <projectPath> <encodedMenuJSON>")
	}
	projectPath := firstArg(args, cwd)
	body, err := jsonx.ParseEncodedObject(args[1], "cloudcc update menu")
	if err != nil {
		return err
	}
	menuID := strings.TrimSpace(fmt.Sprint(firstAny(body["id"], body["tabid"], body["tabId"])))
	if menuID == "" || menuID == "<nil>" {
		return fmt.Errorf("cloudcc update menu requires id, tabid, or tabId")
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	var editResponse map[string]any
	if err := postClassResponse(projectPath, cfg, "setup", "/api/customTab/updatetab", map[string]any{"id": menuID}, &editResponse); err != nil {
		return err
	}
	return postClass(stdout, projectPath, cfg, "setup", "/api/customTab/updatesavetab", body)
}

func pageLayoutList(args []string, stdout io.Writer, cwd string) error {
	if len(args) < 2 {
		return fmt.Errorf("cloudcc get pagelayout <projectPath> <prefix>")
	}
	projectPath := firstArg(args, cwd)
	prefix := strings.TrimSpace(args[1])
	body := map[string]any{"prefix": prefix}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	return postClass(stdout, projectPath, cfg, "setup", "/api/layout/queryPageLayout", body)
}

func pageLayoutDetail(args []string, stdout io.Writer, cwd string) error {
	if len(args) < 3 {
		return fmt.Errorf("cloudcc detail pagelayout <projectPath> <objId> <layoutId> [type]")
	}
	projectPath := firstArg(args, cwd)
	body := map[string]any{
		"objId":    args[1],
		"layoutId": args[2],
	}
	if len(args) > 3 && strings.TrimSpace(args[3]) != "" {
		body["type"] = args[3]
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	return postClass(stdout, projectPath, cfg, "setup", "/api/modifyLayoutLightning/queryLayout", body)
}

func pageLayoutSave(args []string, stdout io.Writer, cwd string) error {
	if len(args) < 3 {
		return fmt.Errorf("cloudcc update pagelayout <projectPath> <layoutId> <encodedLayoutJSON>")
	}
	projectPath := firstArg(args, cwd)
	layoutId := args[1]
	layoutArg := args[2]
	layout, err := parsePageLayoutEncodedObject(layoutArg, "cloudcc update pagelayout")
	if err != nil {
		return err
	}
	layoutJSON, err := normalizePageLayoutJSON(layout, layoutId)
	if err != nil {
		return err
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	body := map[string]any{
		"layoutId":   layoutId,
		"layoutJson": layoutJSON,
	}
	return postClass(stdout, projectPath, cfg, "setup", "/api/modifyLayoutLightning/saveLayout", body)
}

func normalizePageLayoutJSON(layout map[string]any, layoutId string) (string, error) {
	rawSections, ok := layout["sections"]
	if !ok {
		switch data := layout["data"].(type) {
		case map[string]any:
			rawSections = data["sections"]
		default:
			rawSections = layout["data"]
		}
	}
	sections, ok := rawSections.([]any)
	if !ok {
		return "", fmt.Errorf("invalid layout payload: sections is required and must be an array")
	}
	for _, section := range sections {
		m, ok := section.(map[string]any)
		if !ok {
			return "", fmt.Errorf("invalid layout payload: each section must be an object")
		}
		sectionID := firstAny(m["sectionId"], m["sectionid"])
		if sectionID == nil {
			return "", fmt.Errorf("invalid layout payload: each section must include sectionId")
		}
		m["sectionId"] = sectionID
		delete(m, "sortOrder")
		delete(m, "categoriesAllowed")
		delete(m, "canChangeColumns")
		delete(m, "canDeleteSection")
	}
	if layoutId == "" {
		if v := firstAny(layout["layoutid"], layout["layoutId"]); v != nil && fmt.Sprint(v) != "" {
			layoutId = fmt.Sprint(v)
		}
		if data, ok := layout["data"].(map[string]any); ok {
			if v := firstAny(data["layoutid"], data["layoutId"]); v != nil && fmt.Sprint(v) != "" {
				layoutId = fmt.Sprint(v)
			}
		}
	}
	if layoutId == "" {
		return "", fmt.Errorf("layoutId is required")
	}
	b, err := json.Marshal(map[string]any{"sections": sections})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func handleProject(action string, args []string, stderr io.Writer, cwd string) error {
	if action != "create" {
		return fmt.Errorf("unsupported project action: %s", action)
	}
	if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("cloudcc create project <name|.> [--platform lightning|horizontal]")
	}
	options, err := projectCreationOptions(args[1:])
	if err != nil {
		return err
	}
	target := strings.TrimSpace(args[0])
	if target == "." {
		target = cwd
	} else if !filepath.IsAbs(target) {
		target = filepath.Join(cwd, target)
	}
	if err := projecttemplates.WriteProjectWithOptions(target, filepath.Base(target), options); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "Created CloudCC project: %s\n", target)
	if options.PlatformMode == config.PlatformHorizontal {
		fmt.Fprintln(stderr, "Horizontal config created: replace mainAppUrl/username/password placeholders, then run cloudcc doctor platform <projectPath> and cloudcc doctor provider <projectPath>.")
	} else {
		fmt.Fprintln(stderr, "Compatibility check pending: provide CloudCCDev/setupSvc and MetadataService config, then run cloudcc doctor provider <projectPath>.")
	}
	return nil
}

func projectCreationOptions(args []string) (projecttemplates.ProjectOptions, error) {
	options := projecttemplates.ProjectOptions{PlatformMode: config.PlatformLightning}
	for index := 0; index < len(args); index++ {
		name, value, consumed, err := projectOption(args, index)
		if err != nil {
			return options, err
		}
		index += consumed
		switch name {
		case "platform":
			options.PlatformMode = strings.ToLower(value)
		case "execution-mode":
			options.ExecutionMode = strings.ToLower(value)
		case "main-app-url":
			options.MainAppURL = value
		case "username":
			options.Username = value
		case "language":
			options.Language = value
		case "metadata-service-url":
			options.MetadataServiceURL = value
		default:
			return options, fmt.Errorf("unsupported project option --%s", name)
		}
	}
	if options.PlatformMode != config.PlatformHorizontal {
		if options.ExecutionMode != "" || options.MainAppURL != "" || options.Username != "" || options.Language != "" || options.MetadataServiceURL != "" {
			return options, fmt.Errorf("horizontal project options require --platform horizontal")
		}
	}
	return options, nil
}

func projectOption(args []string, index int) (name string, value string, consumed int, err error) {
	arg := strings.TrimSpace(args[index])
	if !strings.HasPrefix(arg, "--") {
		return "", "", 0, fmt.Errorf("unexpected project argument %q", arg)
	}
	option := strings.TrimPrefix(arg, "--")
	if before, after, found := strings.Cut(option, "="); found {
		if strings.TrimSpace(after) == "" {
			return "", "", 0, fmt.Errorf("--%s requires a value", before)
		}
		return before, strings.TrimSpace(after), 0, nil
	}
	if index+1 >= len(args) || strings.HasPrefix(strings.TrimSpace(args[index+1]), "--") {
		return "", "", 0, fmt.Errorf("--%s requires a value", option)
	}
	return option, strings.TrimSpace(args[index+1]), 1, nil
}

func handleConfig(action string, args []string, stdout io.Writer, cwd string) error {
	projectPath := firstArg(args, cwd)
	switch action {
	case "get":
		cfg, err := config.Load(projectPath)
		if err != nil {
			return err
		}
		displayCfg := config.ForDisplay(cfg)
		displayCfg["compatibility"] = compatibility.CheckAll(projectPath)
		return printJSON(stdout, displayCfg)
	case "use":
		if len(args) == 0 {
			return fmt.Errorf("cloudcc use config <env> [projectPath]")
		}
		projectPath = cwd
		if len(args) > 1 {
			projectPath = args[1]
		}
		return config.Use(projectPath, args[0])
	default:
		return fmt.Errorf("unsupported config action: %s", action)
	}
}

func handleFieldTracking(action string, args []string, stdout io.Writer, cwd string) error {
	projectPath := firstArg(args, cwd)
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	if action == "get" || action == "getList" || action == "candidates" {
		if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc %s fieldTracking <projectPath> <object>", action)
		}
		object := strings.TrimSpace(args[1])
		var query map[string]any
		if err := postClassResponse(projectPath, cfg, "setup", "/api/fieldTrackManage/queryFieldToTrack",
			map[string]any{"objid": object}, &query); err != nil {
			return err
		}
		return printJSON(stdout, normalizeFieldTrackingResponse(object, query))
	}
	var object string
	tracked := []string{}
	if action == "clear" {
		if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc clear fieldTracking <projectPath> <object>")
		}
		object = strings.TrimSpace(args[1])
	} else if action == "update" || action == "save" {
		if len(args) != 2 {
			return fmt.Errorf("cloudcc %s fieldTracking <projectPath> <@tracking.json>", action)
		}
		spec, parseErr := jsonx.ParseEncodedObject(args[1], action+" fieldTracking")
		if parseErr != nil {
			return parseErr
		}
		if objectValue, ok := spec["object"].(string); ok {
			object = strings.TrimSpace(objectValue)
		}
		values, ok := spec["trackedFields"].([]any)
		if object == "" || !ok {
			return fmt.Errorf("fieldTracking update requires object and an explicit trackedFields array")
		}
		for _, value := range values {
			selector := strings.TrimSpace(fmt.Sprint(value))
			if selector == "" {
				return fmt.Errorf("trackedFields must contain non-empty field IDs or API names")
			}
			tracked = append(tracked, selector)
		}
	} else {
		return fmt.Errorf("unsupported fieldTracking action: %s", action)
	}

	var query map[string]any
	if err := postClassResponse(projectPath, cfg, "setup", "/api/fieldTrackManage/queryFieldToTrack",
		map[string]any{"objid": object}, &query); err != nil {
		return err
	}
	bySelector := map[string]string{}
	for _, field := range fieldTrackingRows(query) {
		idValue := firstAny(field["id"], field["ID"])
		apiValue := firstAny(field["apiname"], field["apiName"], field["schemefieldName"])
		id := ""
		api := ""
		if idValue != nil {
			id = strings.TrimSpace(fmt.Sprint(idValue))
		}
		if apiValue != nil {
			api = strings.TrimSpace(fmt.Sprint(apiValue))
		}
		if id != "" {
			bySelector[strings.ToLower(id)] = id
		}
		if id != "" && api != "" {
			bySelector[strings.ToLower(api)] = id
		}
	}
	resolved := make([]string, 0, len(tracked))
	seen := map[string]bool{}
	for _, selector := range tracked {
		id := bySelector[strings.ToLower(selector)]
		if id == "" {
			return fmt.Errorf("field %q is not an eligible field-tracking candidate on object %s", selector, object)
		}
		if seen[id] {
			return fmt.Errorf("trackedFields resolves to duplicate field %s", id)
		}
		seen[id] = true
		resolved = append(resolved, id)
	}
	idCSV := ""
	if len(resolved) > 0 {
		idCSV = strings.Join(resolved, ",")
	}
	return postClass(stdout, projectPath, cfg, "setup", "/api/fieldTrackManage/saveButton",
		map[string]any{"objid": object, "id": idCSV})
}

func handleFieldDependency(action string, args []string, stdout io.Writer, cwd string) error {
	projectPath := firstArg(args, cwd)
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	endpointAction, body, err := fieldDependencyRequest(action, argsAfterProject(args))
	if err != nil {
		return err
	}
	ep, ok := genericEndpoints["fieldDependency"][endpointAction]
	if !ok {
		return fmt.Errorf("unsupported fieldDependency action: %s", action)
	}
	return postClass(stdout, projectPath, cfg, ep.base, ep.path, body)
}

func fieldDependencyRequest(action string, args []string) (string, map[string]any, error) {
	action = strings.TrimSpace(action)
	switch action {
	case "get", "getList", "candidates", "newInfo":
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return "", nil, fmt.Errorf("cloudcc %s fieldDependency <projectPath> <object>", action)
		}
		if body, err := jsonx.ParseEncodedObject(args[0], action+" fieldDependency"); err == nil {
			object := fieldDependencyString(body, "object", "objid")
			if object == "" {
				return "", nil, fmt.Errorf("fieldDependency %s requires object", action)
			}
			return action, map[string]any{"objid": object}, nil
		}
		return action, map[string]any{"objid": strings.TrimSpace(args[0])}, nil
	case "detail", "editInfo":
		body, err := fieldDependencyPairBody(action, args)
		return action, body, err
	case "delete", "validDelete", "applyGlobalDependency", "apply-global":
		body, err := fieldDependencyPairBody(action, args)
		if err != nil {
			return "", nil, err
		}
		if action == "applyGlobalDependency" || action == "apply-global" {
			return "applyGlobalDependency", body, nil
		}
		return action, body, nil
	case "create", "update", "editSave":
		if len(args) != 1 {
			return "", nil, fmt.Errorf("cloudcc %s fieldDependency <projectPath> <@spec.json>", action)
		}
		spec, err := jsonx.ParseEncodedObject(args[0], action+" fieldDependency")
		if err != nil {
			return "", nil, err
		}
		return normalizeFieldDependencyWrite(action, spec)
	default:
		return "", nil, fmt.Errorf("unsupported fieldDependency action: %s", action)
	}
}

func fieldDependencyPairBody(action string, args []string) (map[string]any, error) {
	if len(args) == 1 {
		body, err := jsonx.ParseEncodedObject(args[0], action+" fieldDependency")
		if err != nil {
			return nil, fmt.Errorf("cloudcc %s fieldDependency <projectPath> <object> <control-field> <dependent-field> or <@spec.json>", action)
		}
		return normalizeFieldDependencyPair(body)
	}
	if len(args) != 3 {
		return nil, fmt.Errorf("cloudcc %s fieldDependency <projectPath> <object> <control-field> <dependent-field> or <@spec.json>", action)
	}
	object := strings.TrimSpace(args[0])
	control := strings.TrimSpace(args[1])
	dependent := strings.TrimSpace(args[2])
	if object == "" || control == "" || dependent == "" {
		return nil, fmt.Errorf("fieldDependency %s requires non-empty object, control field, and dependent field", action)
	}
	return map[string]any{"objid": object, "controlFieldId": control, "depFieldId": dependent}, nil
}

func normalizeFieldDependencyPair(spec map[string]any) (map[string]any, error) {
	object := fieldDependencyString(spec, "object", "objid")
	control := fieldDependencyString(spec, "controlField", "controlFieldId")
	dependent := fieldDependencyString(spec, "dependentField", "depFieldId", "dependencyFieldId")
	if control == "" || dependent == "" {
		return nil, fmt.Errorf("fieldDependency requires controlField/controlFieldId and dependentField/depFieldId")
	}
	body := map[string]any{"controlFieldId": control, "depFieldId": dependent}
	if object != "" {
		body["objid"] = object
	}
	if configID := fieldDependencyString(spec, "configId"); configID != "" {
		body["configId"] = configID
	}
	return body, nil
}

func normalizeFieldDependencyWrite(action string, spec map[string]any) (string, map[string]any, error) {
	pair, err := normalizeFieldDependencyPair(spec)
	if err != nil {
		return "", nil, err
	}
	mode := strings.ToLower(strings.TrimSpace(fmt.Sprint(firstAny(spec["mode"], "custom"))))
	if mode == "<nil>" || mode == "" {
		mode = "custom"
	}
	if mode == "global" {
		if mappings, exists := spec["mappings"]; exists && mappings != nil {
			return "", nil, fmt.Errorf("fieldDependency global mode does not accept mappings")
		}
		return "applyGlobalDependency", pair, nil
	}
	if mode != "custom" {
		return "", nil, fmt.Errorf("fieldDependency mode must be custom or global")
	}
	if native, ok := spec["saveContent"].([]any); ok {
		pair["saveContent"] = native
		pair["isUseGlobalDependency"] = firstAny(spec["isUseGlobalDependency"], false)
		return action, pair, nil
	}
	mappings, ok := spec["mappings"].([]any)
	if !ok {
		return "", nil, fmt.Errorf("fieldDependency custom mode requires an explicit mappings array")
	}
	saveContent := make([]map[string]any, 0, len(mappings))
	seenControls := map[string]bool{}
	for index, raw := range mappings {
		mapping, ok := raw.(map[string]any)
		if !ok {
			return "", nil, fmt.Errorf("fieldDependency mappings[%d] must be an object", index)
		}
		controlValue := fieldDependencyString(mapping, "controlValue", "controlField")
		allowed, ok := firstAny(mapping["allowedValues"], mapping["dependFields"]).([]any)
		if controlValue == "" || !ok {
			return "", nil, fmt.Errorf("fieldDependency mappings[%d] requires controlValue and allowedValues", index)
		}
		if seenControls[controlValue] {
			return "", nil, fmt.Errorf("fieldDependency mappings contains duplicate control value %s", controlValue)
		}
		seenControls[controlValue] = true
		dependFields := make([]map[string]any, 0, len(allowed))
		seenAllowed := map[string]bool{}
		for allowedIndex, rawAllowed := range allowed {
			value := ""
			if item, itemOK := rawAllowed.(map[string]any); itemOK {
				value = fieldDependencyString(item, "name", "value", "id", "code")
			} else {
				value = strings.TrimSpace(fmt.Sprint(rawAllowed))
			}
			if value == "" || value == "<nil>" {
				return "", nil, fmt.Errorf("fieldDependency mappings[%d].allowedValues[%d] must be non-empty", index, allowedIndex)
			}
			if seenAllowed[value] {
				return "", nil, fmt.Errorf("fieldDependency mappings[%d] contains duplicate allowed value %s", index, value)
			}
			seenAllowed[value] = true
			dependFields = append(dependFields, map[string]any{"name": value})
		}
		saveContent = append(saveContent, map[string]any{"controlField": controlValue, "dependFields": dependFields})
	}
	pair["saveContent"] = saveContent
	pair["isUseGlobalDependency"] = false
	return action, pair, nil
}

func fieldDependencyString(values map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := values[key]; ok && value != nil {
			text := strings.TrimSpace(fmt.Sprint(value))
			if text != "" && text != "<nil>" {
				return text
			}
		}
	}
	return ""
}

func handleDetailPageReport(action string, args []string, stdout io.Writer, cwd string) error {
	projectPath := firstArg(args, cwd)
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	endpoint, ok := genericEndpoints["detailPageReport"][action]
	if !ok {
		return fmt.Errorf("unsupported detailPageReport action: %s", action)
	}
	body := map[string]any{}
	switch action {
	case "get", "getList":
		if len(args) != 1 {
			return fmt.Errorf("cloudcc %s detailPageReport <projectPath>", action)
		}
	case "detail", "delete":
		if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("cloudcc %s detailPageReport <projectPath> <assignment-id>", action)
		}
		body["id"] = strings.TrimSpace(args[1])
	case "create", "update", "save":
		specArg := ""
		assignmentID := ""
		if len(args) == 2 {
			specArg = args[1]
		} else if action == "update" && len(args) == 3 && strings.TrimSpace(args[1]) != "" {
			assignmentID = strings.TrimSpace(args[1])
			specArg = args[2]
		} else {
			return fmt.Errorf("cloudcc %s detailPageReport <projectPath> [assignment-id] <@spec.json>", action)
		}
		spec, parseErr := jsonx.ParseEncodedObject(specArg, action+" detailPageReport")
		if parseErr != nil {
			return parseErr
		}
		if assignmentID != "" {
			spec["id"] = assignmentID
		}
		object := strings.TrimSpace(fmt.Sprint(firstAny(spec["object"], spec["objectId"], spec["objid"])))
		if object == "" || object == "<nil>" {
			return fmt.Errorf("detailPageReport requires object")
		}
		recordTypeValue := firstAny(spec["recordTypeId"], spec["recordType"], spec["recordtype"])
		if structured, ok := recordTypeValue.(map[string]any); ok {
			recordTypeValue = firstAny(structured["id"], structured["recordTypeId"], structured["mode"])
		}
		recordType := strings.TrimSpace(fmt.Sprint(recordTypeValue))
		if recordType == "<nil>" || strings.EqualFold(recordType, "main") || strings.EqualFold(recordType, "master") || strings.EqualFold(recordType, "default") {
			recordType = ""
		}
		assignment := map[string]any{
			"id":         strings.TrimSpace(fmt.Sprint(firstAny(spec["id"], spec["placementId"]))),
			"objid":      object,
			"recordtype": recordType,
		}
		if assignment["id"] == "<nil>" {
			assignment["id"] = ""
		}
		charts, chartsOK := spec["charts"].([]any)
		if !chartsOK || len(charts) == 0 || len(charts) > 10 {
			return fmt.Errorf("detailPageReport requires an explicit charts array containing 1 to 10 items")
		}
		nativeCharts := make([]map[string]any, 0, len(charts))
		seenReports := map[string]bool{}
		for index, raw := range charts {
			chart, chartOK := raw.(map[string]any)
			if !chartOK {
				return fmt.Errorf("detailPageReport charts[%d] must be an object", index)
			}
			reportID := strings.TrimSpace(fmt.Sprint(firstAny(chart["reportId"], chart["reportid"], chart["report"])))
			if reportID == "" || reportID == "<nil>" {
				return fmt.Errorf("detailPageReport charts[%d] requires reportId", index)
			}
			if seenReports[reportID] {
				return fmt.Errorf("a report can only appear once in the same detailPageReport assignment: %s", reportID)
			}
			seenReports[reportID] = true
			filterMode := strings.ToLower(strings.TrimSpace(fmt.Sprint(chart["filterMode"])))
			if filterMode == "<nil>" {
				filterMode = ""
			}
			if filterMode != "" && filterMode != "none" && filterMode != "currentrecord" && filterMode != "current-record" {
				return fmt.Errorf("detailPageReport charts[%d] filterMode must be none or currentRecord", index)
			}
			currentRecord := filterMode == "currentrecord" || filterMode == "current-record"
			title := strings.TrimSpace(fmt.Sprint(firstAny(chart["title"], "")))
			if title == "<nil>" {
				title = ""
			}
			if utf8.RuneCountInString(title) > 50 {
				return fmt.Errorf("detailPageReport charts[%d] title supports at most 50 characters", index)
			}
			nativeCharts = append(nativeCharts, map[string]any{
				"detailid":                firstAny(chart["id"], chart["detailid"]),
				"reportid":                reportID,
				"reportname":              firstAny(chart["reportName"], chart["reportname"]),
				"title":                   title,
				"screening":               map[bool]string{true: object, false: "无"}[currentRecord],
				"isshow":                  firstAny(chart["showRefresh"], chart["isshow"], false),
				"sort":                    index,
				"whetherDisableScreening": !currentRecord,
			})
		}
		assignmentJSON, _ := json.Marshal(assignment)
		chartsJSON, _ := json.Marshal(nativeCharts)
		body = map[string]any{"data": string(assignmentJSON), "chartData": string(chartsJSON)}
	}
	var response map[string]any
	if err := postClassResponse(projectPath, cfg, endpoint.base, endpoint.path, body, &response); err != nil {
		return err
	}
	return printJSON(stdout, response)
}

func normalizeFieldTrackingResponse(object string, response map[string]any) map[string]any {
	fields := make([]map[string]any, 0)
	selectedCount := 0
	for _, row := range fieldTrackingRows(response) {
		fieldType := strings.ToUpper(strings.TrimSpace(fmt.Sprint(firstAny(row["schemefieldType"], row["schemefield_type"]))))
		selected := false
		switch value := firstAny(row["isTracked"], row["is_tracked"]).(type) {
		case bool:
			selected = value
		case string:
			selected = value == "1" || strings.EqualFold(value, "true")
		}
		if selected {
			selectedCount++
		}
		fields = append(fields, map[string]any{
			"id":            firstAny(row["id"], row["ID"]),
			"apiName":       firstAny(row["apiname"], row["apiName"], row["schemefieldName"]),
			"label":         firstAny(row["labelName"], row["label_name"], row["name"]),
			"fieldType":     fieldType,
			"trackingMode":  map[bool]string{true: "change-only", false: "old-and-new"}[fieldType == "J" || fieldType == "A" || fieldType == "IMG"],
			"selected":      selected,
			"systemManaged": false,
		})
	}
	return map[string]any{
		"projection":      "read-only-field-tracking",
		"object":          map[string]any{"apiName": object},
		"selectedCount":   selectedCount,
		"limit":           nil,
		"quotaEnforcedBy": "setup-service",
		"fields":          fields,
	}
}

func fieldTrackingRows(response map[string]any) []map[string]any {
	containers := []map[string]any{response}
	if data, ok := response["data"].(map[string]any); ok {
		containers = append(containers, data)
	}
	for _, container := range containers {
		for _, key := range []string{"fields", "fieldlist", "fieldList"} {
			if raw, ok := container[key].([]any); ok {
				if rows := fieldTrackingMaps(raw); len(rows) > 0 {
					return rows
				}
			}
		}
		rows := make([]map[string]any, 0)
		for _, key := range []string{"tracklist", "trackList", "typelist", "typeList"} {
			if raw, ok := container[key].([]any); ok {
				rows = append(rows, fieldTrackingMaps(raw)...)
			}
		}
		if len(rows) > 0 {
			return rows
		}
	}
	return nil
}

func fieldTrackingMaps(raw []any) []map[string]any {
	rows := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows
}

func callGeneric(ep endpoint, action string, resource string, args []string, stdout io.Writer, cwd string) error {
	return callGenericWithPrinter(ep, action, resource, args, stdout, cwd, postClass)
}

func callGenericRedacted(ep endpoint, action string, resource string, args []string, stdout io.Writer, cwd string) error {
	return callGenericWithPrinter(ep, action, resource, args, stdout, cwd, postClassRedacted)
}

func callGenericWithPrinter(ep endpoint, action string, resource string, args []string, stdout io.Writer, cwd string, printer func(io.Writer, string, config.Config, string, string, map[string]any) error) error {
	projectPath := firstArg(args, cwd)
	body := map[string]any{}
	if len(args) > 1 && args[1] != "" {
		parsed, err := jsonx.ParseEncodedObject(args[1], action+" "+resource)
		if err != nil {
			if action == "delete" {
				body = map[string]any{"id": args[1], resource + "id": args[1]}
			} else {
				return err
			}
		} else {
			body = parsed
		}
	}
	if action == "create" && resource == "role" {
		if _, supplied := body["roleId"]; supplied {
			return fmt.Errorf("role_explicit_id_requires_msapi: create roleId is supported only by the MSAPI provider")
		}
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	return printer(stdout, projectPath, cfg, ep.base, ep.path, body)
}

func isApiRegistrarRuntimeAction(action string) bool {
	switch action {
	case "debug", "test", "logs", "logDetail", "log-detail":
		return true
	default:
		return false
	}
}

func handleBrief(action string, args []string, stdout io.Writer, cwd string) error {
	if action != "get" {
		return fmt.Errorf("unsupported brief action: %s", action)
	}
	cfg, err := config.Load(firstArg(args, cwd))
	if err != nil {
		return err
	}
	var res map[string]any
	projectPath := firstArg(args, cwd)
	if err := postClassResponse(projectPath, cfg, "setup", "/api/customObject/newPage", map[string]any{"id": ""}, &res); err != nil {
		return err
	}
	if data, _ := res["data"].(map[string]any); data != nil {
		if list, ok := data["objList"]; ok {
			return printJSON(stdout, list)
		}
	}
	return printJSON(stdout, res)
}

func handleObject(action string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	switch action {
	case "get":
		return objectGet(args, stdout, cwd)
	case "create":
		return objectCreate(args, stdout, stderr, cwd)
	case "update":
		return objectUpdate(args, stdout, cwd)
	case "delete":
		if len(args) < 2 {
			return fmt.Errorf("cloudcc delete object <projectPath> <objid>")
		}
		cfg, err := config.Load(args[0])
		if err != nil {
			return err
		}
		return postClass(stdout, args[0], cfg, "setup", "/api/customObject/deleteLogic", map[string]any{"objid": args[1]})
	case "purge":
		return objectPurge(args, stdout, cwd)
	default:
		return fmt.Errorf("unsupported object action: %s", action)
	}
}

func objectGet(args []string, stdout io.Writer, cwd string) error {
	projectPath := firstArg(args, cwd)
	kind := ""
	if len(args) > 1 {
		kind = args[1]
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	if kind == "deleted" || kind == "recycle" || kind == "recycle-bin" {
		var res map[string]any
		if err := postClassResponse(projectPath, cfg, "setup", "/api/customObject/queryDeletedObjList", map[string]any{}, &res); err != nil {
			return err
		}
		return printJSON(stdout, res)
	}
	var out []map[string]any
	if kind == "" || kind == "chat" || kind == "standard" {
		var res map[string]any
		if err := postClassResponse(projectPath, cfg, "setup", "/api/customObject/standardObjList", map[string]any{}, &res); err != nil {
			return err
		}
		if list, ok := res["data"].([]any); ok {
			for _, item := range list {
				if m, _ := item.(map[string]any); m != nil {
					out = append(out, map[string]any{
						"id":              m["id"],
						"label":           firstAny(m["objname"], m["label"]),
						"objname":         m["label"],
						"objprefix":       m["objprefix"],
						"schemetableName": m["label"],
						"apiname":         m["label"],
					})
				}
			}
		}
	}
	if kind == "" || kind == "chat" || kind == "custom" {
		var res map[string]any
		if err := postClassResponse(projectPath, cfg, "setup", "/api/customObject/list", map[string]any{}, &res); err != nil {
			return err
		}
		if data, _ := res["data"].(map[string]any); data != nil {
			if list, ok := data["objList"].([]any); ok {
				for _, item := range list {
					if m, _ := item.(map[string]any); m != nil {
						out = append(out, map[string]any{
							"id":              m["id"],
							"label":           firstAny(m["objLabel"], m["label"]),
							"objname":         firstAny(m["schemetable_name"], m["objname"]),
							"objprefix":       m["prefix"],
							"schemetableName": m["schemetableName"],
							"apiname":         m["schemetableName"],
						})
					}
				}
			}
		}
	}
	if kind == "trigger" {
		var res map[string]any
		if err := postClassResponse(projectPath, cfg, "setup", "/api/trigger/newobjtrigger", map[string]any{}, &res); err != nil {
			return err
		}
		if data, _ := res["data"].(map[string]any); data != nil {
			if list, ok := data["targetObjList"].([]any); ok {
				for _, item := range list {
					if m, _ := item.(map[string]any); m != nil {
						out = append(out, m)
					}
				}
			}
		}
	}
	return printJSON(stdout, out)
}

func objectPurge(args []string, stdout io.Writer, cwd string) error {
	if len(args) < 2 {
		return fmt.Errorf("cloudcc purge object <projectPath> <objid> [--execute --approval CLOUDCC_OBJECT_PHYSICAL_DELETE_APPROVED]")
	}
	projectPath := firstArg(args, cwd)
	objID := strings.TrimSpace(args[1])
	if objID == "" {
		return fmt.Errorf("cloudcc purge object: objid is required")
	}
	execute, approval := destructiveFlags(args[2:])
	body := map[string]any{"objid": objID}
	if !execute {
		return printJSON(stdout, map[string]any{
			"dryRun":             true,
			"operation":          "customObjectPhysicalDelete",
			"endpoint":           "/api/customObject/deletePhysics",
			"objid":              objID,
			"approvalRequired":   "CLOUDCC_OBJECT_PHYSICAL_DELETE_APPROVED",
			"executeFlag":        "--execute",
			"requestBodyPreview": body,
			"warning":            "This physically deletes a logically deleted custom object through setup-svc and cannot be rolled back by deleteLogicCancel.",
		})
	}
	if approval != "CLOUDCC_OBJECT_PHYSICAL_DELETE_APPROVED" {
		return fmt.Errorf("cloudcc purge object requires --approval CLOUDCC_OBJECT_PHYSICAL_DELETE_APPROVED when --execute is used")
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	return postClass(stdout, projectPath, cfg, "setup", "/api/customObject/deletePhysics", body)
}

func objectCreate(args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	var accessable string
	var err error
	args, accessable, err = objectCreateAccessableFlag(args)
	if err != nil {
		return err
	}
	if len(args) < 3 {
		return fmt.Errorf("cloudcc create object <projectPath> <label> [nameLabel] <businessDescription> [--accessable <0|1|2>]")
	}
	projectPath, label := args[0], args[1]
	nameLabel, remarkSuffix := "", ""
	if len(args) == 3 {
		nameLabel = labelToSlug(label) + "_custom_object"
		remarkSuffix = args[2]
	} else {
		nameLabel = args[2]
		remarkSuffix = args[3]
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	profiles, err := loadProfileIDs(projectPath, cfg)
	if err != nil {
		return err
	}
	perms := make([]map[string]any, 0, len(profiles))
	for i, id := range profiles {
		perm := "1,1,1,1,0,0"
		if i == 0 {
			perm = "1,1,1,1,1,1"
		}
		perms = append(perms, map[string]any{"profileid": id, "permission": perm})
	}
	body := map[string]any{
		"iscreatperm":     "true",
		"profileFieldArr": perms,
		"nameLabel":       nameLabel,
		"obj": map[string]any{
			"label":           label,
			"schemetableName": nameLabel,
			"dataType":        "V",
			"showFormat":      "{yyyy}{mm}{dd}{000}",
			"beginIndex":      "0",
			"isquickcreated":  "false",
			"islbs":           "false",
			"isreportcreated": "false",
			"remark":          fmt.Sprintf("用于管理与「%s」相关的业务数据 %s", label, strings.TrimSpace(remarkSuffix)),
		},
	}
	if accessable != "" {
		body["obj"].(map[string]any)["accessable"] = accessable
	}
	fmt.Fprintln(stderr, "Creating, please wait...")
	return postClass(stdout, projectPath, cfg, "setup", "/api/customObject/saveButton", body)
}

func objectUpdate(args []string, stdout io.Writer, cwd string) error {
	if len(args) < 2 {
		return fmt.Errorf("cloudcc update object <projectPath> <encodedCustomObjectJSON>")
	}
	projectPath := firstArg(args, cwd)
	body, err := jsonx.ParseEncodedObject(args[1], "cloudcc update object")
	if err != nil {
		return err
	}
	objID := strings.TrimSpace(fmt.Sprint(firstAny(body["objid"], body["objId"], body["id"])))
	if objID == "" || objID == "<nil>" {
		return fmt.Errorf("cloudcc update object requires objid, objId, or id")
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	var editResponse map[string]any
	if err := postClassResponse(projectPath, cfg, "setup", "/api/customObject/editPage", map[string]any{"objid": objID}, &editResponse); err != nil {
		return err
	}
	return postClass(stdout, projectPath, cfg, "setup", "/api/customObject/saveButton", body)
}

func loadProfileIDs(projectPath string, cfg config.Config) ([]string, error) {
	var res map[string]any
	if err := postClassResponse(projectPath, cfg, "setup", "/api/customObject/newPage", map[string]any{"id": ""}, &res); err != nil {
		return nil, err
	}
	var ids []string
	if data, _ := res["data"].(map[string]any); data != nil {
		if list, ok := data["objList"].([]any); ok {
			for _, item := range list {
				if m, _ := item.(map[string]any); m != nil {
					if id := fmt.Sprint(m["id"]); id != "" && id != "<nil>" {
						ids = append(ids, id)
					}
				}
			}
		}
	}
	return ids, nil
}

func handleFieldsGet(args []string, stdout io.Writer, cwd string) error {
	if len(args) < 2 {
		return fmt.Errorf("cloudcc get fields <projectPath> <prefix>")
	}
	cfg, err := config.Load(args[0])
	if err != nil {
		return err
	}
	return postClass(stdout, args[0], cfg, "setup", "/api/fieldSetup/queryField", map[string]any{"prefix": args[1]})
}

func handleCodeResource(action string, resource string, dir string, apiName string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	if action != "create" && action != "publish" {
		if handled, err := horizontalCodeRemote(action, resource, args, stdout, cwd); handled || err != nil {
			return err
		}
	}
	switch action {
	case "create":
		return createJavaResource(dir, resource, args, stderr, cwd)
	case "publish":
		return publishJavaResource(dir, apiName, args, stdout, stderr, cwd)
	case "get", "pullList":
		projectPath := firstArg(args, cwd)
		cfg, err := config.Load(projectPath)
		if err != nil {
			return err
		}
		listPath := "/api/" + apiName + "/list"
		if action == "pullList" {
			listPath = "/api/" + apiName + "/detail"
		}
		body := map[string]any{}
		if len(args) > 1 {
			body["name"] = args[1]
		}
		return postClass(stdout, projectPath, cfg, "setup", listPath, body)
	case "detail", "pull":
		if len(args) < 2 {
			return fmt.Errorf("cloudcc %s %s <projectPath> <name>", action, resource)
		}
		cfg, err := config.Load(args[0])
		if err != nil {
			return err
		}
		return postClass(stdout, args[0], cfg, "setup", "/api/"+apiName+"/detail", map[string]any{"name": args[1]})
	case "delete":
		if len(args) < 2 {
			return fmt.Errorf("cloudcc delete %s <projectPath> <id>", resource)
		}
		cfg, err := config.Load(args[0])
		if err != nil {
			return err
		}
		return postClass(stdout, args[0], cfg, "setup", "/api/"+apiName+"/delete", map[string]any{"id": args[1]})
	default:
		return fmt.Errorf("unsupported %s action: %s", resource, action)
	}
}

func backendResourcePath(projectPath string, dir string, parts ...string) string {
	all := append([]string{projectPath, "backend", dir}, parts...)
	return filepath.Join(all...)
}

func handleTrigger(action string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	switch action {
	case "create":
		if len(args) == 1 && looksLikeTriggerSpec(args[0]) {
			return triggerSaveSpec(action, []string{cwd, args[0]}, stdout, cwd)
		}
		if len(args) > 1 && looksLikeTriggerSpec(args[1]) {
			return triggerSaveSpec(action, args, stdout, cwd)
		}
		return createTriggerResource(args, stderr, cwd)
	case "publish":
		return publishTrigger(args, stdout, stderr, cwd)
	case "get":
		return triggerList(args, stdout, cwd)
	case "detail", "pull", "pullList":
		return triggerDetail(args, stdout, cwd)
	case "delete":
		return triggerDelete(args, stdout, cwd)
	case "update", "save":
		return triggerSaveSpec(action, args, stdout, cwd)
	default:
		return fmt.Errorf("unsupported trigger action: %s", action)
	}
}

func createJavaResource(dir string, resource string, args []string, stderr io.Writer, cwd string) error {
	if len(args) < 1 {
		return fmt.Errorf("cloudcc create %s <name>", resource)
	}
	name := filepath.Base(args[0])
	target := backendResourcePath(cwd, dir, args[0])
	if err := os.MkdirAll(target, 0755); err != nil {
		return err
	}
	pkg := dir
	if dir == "schedule" {
		pkg = "schedule"
	}
	classSource := fmt.Sprintf("public class %s {\n    private final UserInfo userInfo;\n    private final CCService cs;\n    private final DevLogger logger;\n\n    public %s(UserInfo userInfo) {\n        this(userInfo, new CCService(userInfo));\n    }\n\n    public %s(UserInfo userInfo, CCService cs) {\n        this.userInfo = userInfo;\n        this.cs = cs;\n        this.logger = new DevLogger(userInfo);\n    }\n\n    public Object execute() {\n        logger.devLogInfo(\"%s.execute start\");\n        // TODO: implement business logic\n        return null;\n    }\n}", name, name, name, name)
	source := renderLocalClassSource(name, classSource)
	if resource == "timer" {
		source = fmt.Sprintf("package schedule.%s;\n\nimport com.cloudcc.core.*;\n\npublic class %s extends CCSchedule {\n    private final UserInfo userInfo;\n    private final DevLogger cclogger;\n\n    public %s() {\n        this.userInfo = new UserInfo();\n        this.cclogger = new DevLogger(userInfo);\n        // Before editing SOURCE, run: cloudcc capabilities highcode <projectPath> --resource timer\n        // @SOURCE_CONTENT_START\n        cclogger.devLogInfo(\"%s timer start\");\n        // TODO: implement schedule logic\n        // @SOURCE_CONTENT_END\n    }\n}\n", name, name, name, name)
	}
	if err := os.WriteFile(filepath.Join(target, name+".java"), []byte(source), 0644); err != nil {
		return err
	}
	test := fmt.Sprintf("package %s.%s;\n\npublic class %sTest {\n}\n", pkg, name, name)
	_ = os.WriteFile(filepath.Join(target, name+"Test.java"), []byte(test), 0644)
	_ = jsonx.WriteObjectFile(filepath.Join(target, "config.json"), map[string]any{"name": name, "version": highCodeDefaultVersion, "interface": true})
	fmt.Fprintf(stderr, "Created %s resource: %s\n", resource, target)
	if resource == "classes" || resource == "timer" {
		fmt.Fprintf(stderr, "Before editing SOURCE, run: cloudcc capabilities highcode <projectPath> --resource %s\n", resource)
	}
	return nil
}

func publishJavaResource(dir string, apiName string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	if len(args) < 1 {
		return fmt.Errorf("cloudcc publish <resource> <name>")
	}
	name := filepath.Base(args[0])
	projectPath := cwd
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" && !strings.HasPrefix(args[1], "--") {
		projectPath = args[1]
	}
	srcDir := backendResourcePath(projectPath, dir, args[0])
	sourceFile := filepath.Join(srcDir, name+".java")
	fullSource, err := os.ReadFile(sourceFile)
	if err != nil {
		return err
	}
	structureViolations, structureWarnings := javaSourceStructurePolicy(string(fullSource), name)
	if len(structureViolations) > 0 {
		return fmt.Errorf("timer source violates CloudCC policy: %s", strings.Join(structureViolations, "; "))
	}
	for _, warning := range structureWarnings {
		fmt.Fprintln(stderr, "CloudCC timer source warning:", warning)
	}
	source, err := readMarkedSource(sourceFile)
	if err != nil {
		return err
	}
	source = strings.TrimSpace(source)
	if violations := javaFragmentTypePolicyViolations(source, "timer"); len(violations) > 0 {
		return fmt.Errorf("timer source violates CloudCC policy: %s", strings.Join(violations, "; "))
	}
	formatResult, formatErr := formatJavaFileBeforePublish(sourceFile, "timer", args[0], projectPath)
	if formatErr != nil {
		_ = writeJSON(stdout, formatResult)
		return fmt.Errorf("timer source auto-format failed before publish: %w", formatErr)
	}
	source, err = readMarkedSource(sourceFile)
	if err != nil {
		return err
	}
	source = strings.TrimSpace(source)
	cfgContent, _ := jsonx.ReadObjectFile(filepath.Join(srcDir, "config.json"))
	if cfgContent == nil {
		cfgContent = map[string]any{}
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	if config.IsHorizontal(cfg) {
		return horizontalJavaPublish(projectPath, cfg, "timer", name, source, filepath.Join(srcDir, "config.json"), cfgContent, stdout, stderr)
	}
	timerID := strings.TrimSpace(fmt.Sprint(configID(cfgContent)))
	operationEdit := timerID != "" && timerID != "<nil>"
	var preSaveDetail map[string]any
	if operationEdit {
		preSaveDetail, _ = setupSvcDetail(projectPath, cfg, "/api/"+apiName+"/detail", timerID, "timer detail")
	}
	publishVersion := highCodePublishVersion(cfgContent, preSaveDetail, operationEdit)
	endpoint := "/api/" + apiName + "/save"
	body := map[string]any{
		"id":       configID(cfgContent),
		"name":     name,
		"source":   encodeJavaURLDecoderComponent(source),
		"folderId": "wgd",
	}
	putHighCodeVersion(body, publishVersion)
	remoteValidation, err := validateRemoteCustomCode(projectPath, cfg, "timer", name, "/api/"+apiName+"/validate", body)
	if err != nil {
		_ = writeJSON(stdout, map[string]any{"status": "blocked_remote_validation", "resource": "timer", "name": name, "remoteValidation": remoteValidation})
		return err
	}
	fmt.Fprintln(stderr, "Remote CloudCC timer validation passed; posting, please wait...")
	var saveResponse map[string]any
	if err := postClassResponse(projectPath, cfg, "setup", endpoint, body, &saveResponse); err != nil {
		return err
	}
	if message := cloudCCResponseFailure(saveResponse); message != "" {
		_ = writeJSON(stdout, map[string]any{"status": "publish_failed", "resource": "timer", "name": name, "remoteValidation": remoteValidation, "saveResponse": saveResponse})
		return responseFailureError("CloudCC timer save failed", saveResponse)
	}
	if id := recursiveFirstStringValue(saveResponse, "id"); id != "" {
		cfgContent["id"] = id
		savedVersion := publishVersion
		if detail, detailErr := setupSvcDetail(projectPath, cfg, "/api/"+apiName+"/detail", id, "timer detail"); detailErr == nil {
			if version := highCodeRecordVersion(detail); version != "" {
				savedVersion = version
			}
		}
		if savedVersion != "" {
			cfgContent["version"] = savedVersion
		}
		_ = jsonx.WriteObjectFile(filepath.Join(srcDir, "config.json"), cfgContent)
	}
	return writeJSON(stdout, map[string]any{"status": "published", "resource": "timer", "name": name, "localFormat": formatResult, "remoteValidation": remoteValidation, "saveResponse": saveResponse})
}

func publishClassResource(args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	name, opts, err := parseNamedClassDevOptions(args, cwd)
	if err != nil {
		return fmt.Errorf("cloudcc publish classes <name> [projectPath]: %w", err)
	}
	srcDir := backendResourcePath(opts.ProjectPath, "classes", name)
	sourceFile := filepath.Join(srcDir, name+".java")
	source, err := readMarkedSource(sourceFile)
	if err != nil {
		return err
	}
	source = strings.TrimSpace(source)
	structureViolations, structureWarnings := javaSourceStructurePolicy(source, name)
	if len(structureViolations) > 0 {
		validation := classValidationResult{
			Status:           "failed",
			ClassName:        name,
			SourceFile:       filepath.Join(srcDir, name+".java"),
			SourceSHA256:     sourceDigest(source),
			PolicyViolations: structureViolations,
			PolicyWarnings:   structureWarnings,
		}
		_ = writeJSON(stdout, map[string]any{"status": "blocked_local_validation", "validation": validation})
		return fmt.Errorf("class source violates CloudCC policy: %s", strings.Join(structureViolations, "; "))
	}
	formatResult, formatErr := formatJavaFileBeforePublish(sourceFile, "classes", name, opts.ProjectPath)
	if formatErr != nil {
		_ = writeJSON(stdout, formatResult)
		return fmt.Errorf("class source auto-format failed before publish: %w", formatErr)
	}
	source, err = readMarkedSource(sourceFile)
	if err != nil {
		return err
	}
	source = strings.TrimSpace(source)
	cfg, err := config.Load(opts.ProjectPath)
	if err != nil {
		return err
	}
	validation := classValidationResult{}
	if opts.ValidationEvidence != "" {
		b, readErr := os.ReadFile(opts.ValidationEvidence)
		if readErr != nil {
			return fmt.Errorf("cannot read validation evidence: %w", readErr)
		}
		if decodeErr := json.Unmarshal(b, &validation); decodeErr != nil {
			return fmt.Errorf("invalid validation evidence: %w", decodeErr)
		}
		if !validation.Valid || validation.ClassName != name || validation.SourceSHA256 != sourceDigest(source) {
			return fmt.Errorf("validation evidence is not passed or does not match the current %s source", name)
		}
	} else {
		validation, err = validateClass(name, opts)
		if err != nil {
			_ = writeJSON(stdout, map[string]any{"status": "blocked_local_validation", "validation": validation})
			return err
		}
	}
	cfgContent, _ := jsonx.ReadObjectFile(filepath.Join(srcDir, "config.json"))
	if cfgContent == nil {
		cfgContent = map[string]any{}
	}
	if config.IsHorizontal(cfg) {
		return horizontalJavaPublish(opts.ProjectPath, cfg, "classes", name, source, filepath.Join(srcDir, "config.json"), cfgContent, stdout, stderr)
	}
	publishURL, err := classPublishBaseURL(cfg)
	if err != nil {
		return err
	}
	accessToken := firstNonBlankString(strings.TrimSpace(os.Getenv("CLOUDCC_ACCESS_TOKEN")), config.String(cfg, "accessToken"))
	if accessToken == "" {
		return fmt.Errorf("CloudCC publish authentication is missing; configure CloudCCDev credentials or CLOUDCC_ACCESS_TOKEN")
	}
	classID := strings.TrimSpace(fmt.Sprint(configID(cfgContent)))
	if classID == "" {
		classID, err = lookupClassID(opts.ProjectPath, cfg, publishURL, name)
		if err != nil {
			return fmt.Errorf("cannot establish idempotent class publish target: %w", err)
		}
	}
	var preSaveDetail map[string]any
	if classID != "" {
		preSaveDetail, _ = classDetail(opts.ProjectPath, cfg, publishURL, classID)
	}
	publishVersion := highCodePublishVersion(cfgContent, preSaveDetail, classID != "")
	body := map[string]any{
		"id":       classID,
		"name":     name,
		"source":   encodeJavaURLDecoderComponent(source),
		"folderId": "wgd",
	}
	putHighCodeVersion(body, publishVersion)
	remoteValidation, err := validateRemoteCustomCodeWithBase(publishURL, accessToken, "classes", name, "/api/ccfag/validate", body)
	if err != nil {
		_ = writeJSON(stdout, map[string]any{"status": "blocked_remote_validation", "resource": "classes", "name": name, "localValidation": validation, "remoteValidation": remoteValidation})
		return err
	}
	endpoint := publishURL + "/api/ccfag/save"
	fmt.Fprintln(stderr, "Local and remote CloudCC class validation passed; publishing through the target gateway and reading back...")
	var saveResponse map[string]any
	if err := postClassAbsoluteResponse(opts.ProjectPath, cfg, endpoint, body, &saveResponse); err != nil {
		return err
	}
	if message := cloudCCResponseFailure(saveResponse); message != "" {
		_ = writeJSON(stdout, map[string]any{"status": "publish_failed", "validation": validation, "remoteValidation": remoteValidation, "saveResponse": saveResponse})
		return fmt.Errorf("CloudCC class save failed: %s", message)
	}
	classID = firstNonBlankString(
		responseDataString(saveResponse),
		recursiveStringValue(saveResponse, "id"),
		classID,
	)
	if classID == "" {
		_ = writeJSON(stdout, map[string]any{"status": "readback_failed", "validation": validation, "remoteValidation": remoteValidation, "saveResponse": saveResponse})
		return fmt.Errorf("class saved but response did not return the class id required for readback")
	}
	var detailResponse map[string]any
	if err := postClassAbsoluteResponse(opts.ProjectPath, cfg, publishURL+"/api/ccfag/detail", map[string]any{"id": classID}, &detailResponse); err != nil {
		return fmt.Errorf("class saved but readback failed: %w", err)
	}
	readbackSource := recursiveFirstStringValue(detailResponse, "source", "triggerSource", "sourcecode")
	if readbackSource == "" {
		_ = writeJSON(stdout, map[string]any{"status": "readback_failed", "validation": validation, "remoteValidation": remoteValidation, "saveResponse": saveResponse, "detailResponse": detailResponse})
		return fmt.Errorf("class saved but detail readback did not return source")
	}
	readbackDigest := sourceDigest(readbackSource)
	if readbackDigest != validation.SourceSHA256 {
		_ = writeJSON(stdout, map[string]any{"status": "readback_mismatch", "validation": validation, "remoteValidation": remoteValidation, "publishedSourceSha256": validation.SourceSHA256, "readbackSourceSha256": readbackDigest})
		return fmt.Errorf("class saved but readback source does not match the locally validated source")
	}
	cfgContent["id"] = classID
	savedVersion := firstNonBlankString(highCodeRecordVersion(detailResponse), publishVersion)
	if savedVersion != "" {
		cfgContent["version"] = savedVersion
	}
	if err := jsonx.WriteObjectFile(filepath.Join(srcDir, "config.json"), cfgContent); err != nil {
		return fmt.Errorf("class published but local config id could not be updated: %w", err)
	}
	return writeJSON(stdout, map[string]any{
		"status":               "published_and_verified",
		"className":            name,
		"publishGateway":       publishURL,
		"sourceSha256":         validation.SourceSHA256,
		"localFormat":          formatResult,
		"localValidation":      validation,
		"remoteValidation":     remoteValidation,
		"saveResponse":         saveResponse,
		"readbackSourceSha256": readbackDigest,
	})
}

const highCodeDefaultVersion = "3"

func highCodePublishVersion(cfgContent map[string]any, currentRecord any, operationEdit bool) string {
	if !operationEdit {
		return highCodeDefaultVersion
	}
	if version := highCodeRecordVersion(currentRecord); version != "" {
		return version
	}
	if currentRecord != nil {
		return "2"
	}
	return firstNonBlankString(anyString(cfgContent["version"]), anyString(cfgContent["Version"]))
}

func highCodeRecordVersion(record any) string {
	return recursiveFirstStringValue(record, "version")
}

func putHighCodeVersion(body map[string]any, version string) {
	version = strings.TrimSpace(version)
	if version != "" {
		body["version"] = version
	}
}

func setupSvcDetail(projectPath string, cfg config.Config, path string, id string, label string) (map[string]any, error) {
	var response map[string]any
	if err := postClassResponse(projectPath, cfg, "setup", path, map[string]any{"id": id}, &response); err != nil {
		return nil, err
	}
	if message := cloudCCResponseFailure(response); message != "" {
		return nil, fmt.Errorf("%s failed: %s", label, message)
	}
	return response, nil
}

func classDetail(projectPath string, cfg config.Config, setupURL string, id string) (map[string]any, error) {
	var response map[string]any
	if err := postClassAbsoluteResponse(projectPath, cfg, setupURL+"/api/ccfag/detail", map[string]any{"id": id}, &response); err != nil {
		return nil, err
	}
	if message := cloudCCResponseFailure(response); message != "" {
		return nil, fmt.Errorf("class detail failed: %s", message)
	}
	return response, nil
}

func lookupClassID(projectPath string, cfg config.Config, setupURL string, name string) (string, error) {
	var response map[string]any
	body := map[string]any{
		"sname": name, "fid": "", "shownum": "100", "showpage": "1",
		"rptcond": "lastmodifydate", "rptorder": "desc",
	}
	if err := postClassAbsoluteResponse(projectPath, cfg, setupURL+"/api/ccfag/list", body, &response); err != nil {
		return "", err
	}
	if message := cloudCCResponseFailure(response); message != "" {
		return "", fmt.Errorf("class list failed: %s", message)
	}
	data, _ := response["data"].(map[string]any)
	items, _ := data["list"].([]any)
	var matches []string
	for _, item := range items {
		record, _ := item.(map[string]any)
		recordName := recursiveFirstStringValue(record, "name", "apiname", "apiName")
		if strings.EqualFold(strings.TrimSpace(recordName), strings.TrimSpace(name)) {
			if id := recursiveStringValue(record, "id"); id != "" {
				matches = append(matches, id)
			}
		}
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("multiple existing classes named %s were returned; refusing to choose one", name)
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	return "", nil
}

func cloudCCResponseFailure(response map[string]any) string {
	for _, key := range []string{"success", "result"} {
		if value, exists := response[key]; exists {
			if value == false || strings.EqualFold(fmt.Sprint(value), "false") {
				return firstNonBlankString(recursiveStringValue(response, "returnInfo"), recursiveStringValue(response, "message"), recursiveStringValue(response, "msg"), key+"=false")
			}
		}
	}
	if code := firstNonBlankString(recursiveStringValue(response, "returnCode"), recursiveStringValue(response, "code")); code != "" && code != "200" && code != "1" && code != "0" {
		return firstNonBlankString(recursiveStringValue(response, "returnInfo"), recursiveStringValue(response, "message"), recursiveStringValue(response, "msg"), "code="+code)
	}
	return ""
}

func validateRemoteCustomCode(projectPath string, cfg config.Config, resource string, name string, path string, body map[string]any) (map[string]any, error) {
	if err := requireLightningRemote(cfg, "remote "+resource+" validation"); err != nil {
		return nil, err
	}
	base := strings.TrimRight(config.String(cfg, "setupSvc"), "/")
	accessToken := firstNonBlankString(strings.TrimSpace(os.Getenv("CLOUDCC_ACCESS_TOKEN")), config.String(cfg, "accessToken"))
	response, err := validateRemoteCustomCodeWithBase(base, accessToken, resource, name, path, body)
	if err == nil {
		return response, nil
	}
	refreshed, refreshErr := refreshConfigAfterAccessTokenError(projectPath, err)
	if refreshErr != nil {
		return response, refreshErr
	}
	if refreshed == nil {
		return response, err
	}
	base = strings.TrimRight(config.String(refreshed, "setupSvc"), "/")
	return validateRemoteCustomCodeWithBase(base, config.String(refreshed, "accessToken"), resource, name, path, body)
}

func validateRemoteCustomCodeWithBase(base string, accessToken string, resource string, name string, path string, body map[string]any) (map[string]any, error) {
	var response map[string]any
	if err := httpclient.New().PostClass(strings.TrimRight(base, "/")+path, body, accessToken, &response); err != nil {
		return response, err
	}
	if message := cloudCCResponseFailure(response); message != "" || !remoteValidationDataValid(response) {
		if message == "" {
			message = firstNonBlankString(recursiveStringValue(response, "message"), "validation failed")
		}
		return response, responseFailureError("Remote "+resource+" validation failed", response)
	}
	return response, nil
}

func remoteValidationDataValid(response map[string]any) bool {
	data, _ := response["data"].(map[string]any)
	if data == nil {
		return true
	}
	if value, exists := data["valid"]; exists {
		switch v := value.(type) {
		case bool:
			return v
		case string:
			return strings.EqualFold(strings.TrimSpace(v), "true")
		default:
			return strings.EqualFold(strings.TrimSpace(fmt.Sprint(v)), "true")
		}
	}
	return true
}

func responseFailureError(label string, response map[string]any) error {
	raw, _ := json.Marshal(response)
	message := firstNonBlankString(
		recursiveStringValue(response, "returnInfo"),
		recursiveStringValue(response, "message"),
		recursiveStringValue(response, "msg"),
		recursiveStringValue(response, "errormsg"),
		"unknown error",
	)
	return fmt.Errorf("%s: %s; responseBody=%s", label, message, string(raw))
}

func copyStringAnyMap(input map[string]any) map[string]any {
	out := make(map[string]any, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func responseDataString(response map[string]any) string {
	value, exists := response["data"]
	if !exists || value == nil {
		return ""
	}
	if _, nested := value.(map[string]any); nested {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func recursiveFirstStringValue(value any, keys ...string) string {
	for _, key := range keys {
		if found := recursiveStringValue(value, key); found != "" {
			return found
		}
	}
	return ""
}

func recursiveStringValue(value any, key string) string {
	switch typed := value.(type) {
	case map[string]any:
		if direct, exists := typed[key]; exists && direct != nil && fmt.Sprint(direct) != "<nil>" {
			if text, ok := direct.(string); ok {
				return text
			}
			if _, nested := direct.(map[string]any); !nested {
				return fmt.Sprint(direct)
			}
		}
		for _, childKey := range []string{"data", "body", "resultData", "trigger", "record", "item"} {
			if found := recursiveStringValue(typed[childKey], key); found != "" {
				return found
			}
		}
	case []any:
		for _, item := range typed {
			if found := recursiveStringValue(item, key); found != "" {
				return found
			}
		}
	}
	return ""
}

func handleScript(action string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	if action != "create" && action != "publish" {
		switch action {
		case "get", "pull", "pullList", "detail", "delete":
			return callDevConsoleScript(action, args, stdout, cwd)
		default:
			return fmt.Errorf("unsupported script action: %s", action)
		}
	}
	if len(args) < 1 || len(args) > 2 {
		return fmt.Errorf("cloudcc %s script <object/name> [projectPath]", action)
	}
	project := cwd
	if len(args) == 2 {
		project = args[1]
		if !filepath.IsAbs(project) {
			project = filepath.Join(cwd, project)
		}
	}
	dir, err := projectlayout.ScriptPath(project, args[0])
	if err != nil {
		return err
	}
	name := filepath.Base(dir)
	sourcePath := filepath.Join(dir, name+".js")
	if action == "create" {
		if _, err := os.Lstat(dir); err == nil {
			return fmt.Errorf("script already exists; create never overwrites an existing resource")
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
			return err
		}
		if err := os.Mkdir(dir, 0755); err != nil {
			return err
		}
		body := "function main($CCDK, obj) {\n    // TODO: implement client script\n}\n"
		if err := os.WriteFile(sourcePath, []byte(body), 0644); err != nil {
			return err
		}
		return jsonx.WriteObjectFile(filepath.Join(dir, "config.json"), map[string]any{"name": name})
	}
	// Validate leaf symlinks before reading source/config or loading authentication.
	root, err := projectlayout.ScriptRoot(project)
	if err != nil {
		return err
	}
	for _, leaf := range []string{name + ".js", "config.json"} {
		if _, err := projectlayout.SafePath(project, root+"/"+args[0]+"/"+leaf); err != nil {
			return err
		}
	}
	content, err := os.ReadFile(sourcePath)
	if err != nil {
		return err
	}
	bodyText, err := extractMainBody(string(content))
	if err != nil {
		return err
	}
	local, err := jsonx.ReadObjectFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return err
	}
	local["scriptContent"] = strings.TrimSpace(bodyText)
	cfg, err := config.Load(project)
	if err != nil {
		return err
	}
	var res map[string]any
	if err := postDevconsoleEnvelopeResponse(project, cfg, "/script/saveClientScript", local, func(next config.Config) map[string]any { return map[string]any(next) }, &res); err != nil {
		return err
	}
	return printJSON(stdout, res)
}

func callDevConsoleScript(action string, args []string, stdout io.Writer, cwd string) error {
	projectPath := firstArg(args, cwd)
	body := map[string]any{}
	if len(args) > 1 {
		parsed, err := jsonx.ParseEncodedObject(args[1], action+" script")
		if err == nil {
			body = parsed
		}
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	var res map[string]any
	if err := postDevconsoleEnvelopeResponse(projectPath, cfg, "/script/pageClientScript", body, func(next config.Config) map[string]any {
		return map[string]any(next)
	}, &res); err != nil {
		return err
	}
	return printJSON(stdout, res)
}

func handleHTML(action string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	switch action {
	case "create":
		if len(args) < 1 {
			return fmt.Errorf("cloudcc create html <apiName>")
		}
		apiName := args[0]
		target := filepath.Join(cwd, "html", apiName)
		if err := os.MkdirAll(target, 0755); err != nil {
			return err
		}
		_ = os.WriteFile(filepath.Join(target, "index.html"), []byte("<!doctype html>\n<html><body></body></html>\n"), 0644)
		return jsonx.WriteObjectFile(filepath.Join(target, "config.json"), map[string]any{"apiName": apiName, "htmlLabel": apiName})
	case "publish":
		if len(args) < 1 {
			return fmt.Errorf("cloudcc publish html <apiName> [projectPath]")
		}
		projectPath := cwd
		if len(args) > 1 {
			projectPath = args[1]
		}
		apiName := args[0]
		dir := filepath.Join(projectPath, "html", apiName)
		local, err := jsonx.ReadObjectFile(filepath.Join(dir, "config.json"))
		if err != nil {
			return err
		}
		html, err := os.ReadFile(filepath.Join(dir, "index.html"))
		if err != nil {
			return err
		}
		local["htmlContent"] = string(html)
		cfg, err := config.Load(projectPath)
		if err != nil {
			return err
		}
		if err := requireLightningRemote(cfg, "HTML component publish"); err != nil {
			return err
		}
		var res map[string]any
		if err := httpclient.New().PostRaw(baseURL(cfg)+"/devconsole/htmlComponent/saveHtmlComponent", local, map[string]string{"accessToken": config.String(cfg, "pluginToken")}, &res); err != nil {
			return err
		}
		return printJSON(stdout, res)
	default:
		return fmt.Errorf("unsupported html action: %s", action)
	}
}

func handleStaticResource(action string, args []string, stdout io.Writer, stderr io.Writer, cwd string) error {
	projectPath := cwd
	if action != "create" {
		projectPath = firstArg(args, cwd)
	}
	cfg, err := config.Load(projectPath)
	if err != nil {
		return err
	}
	if config.IsHorizontal(cfg) {
		return handleHorizontalStaticResource(action, args, projectPath, cfg, stdout)
	}
	switch action {
	case "create":
		if len(args) < 2 {
			return fmt.Errorf("cloudcc create staticResource <name> <filePath>")
		}
		body := map[string]any{"name": args[0], "filePath": args[1]}
		return postClass(stdout, cwd, cfg, "setup", "/api/staticResource/save", body)
	case "get":
		return callGeneric(endpoint{"setup", "/api/staticResource/list"}, action, "staticResource", args, stdout, cwd)
	case "detail":
		return callGeneric(endpoint{"setup", "/api/staticResource/detail"}, action, "staticResource", args, stdout, cwd)
	case "delete":
		return callGeneric(endpoint{"setup", "/api/staticResource/delete"}, action, "staticResource", args, stdout, cwd)
	case "count":
		return callGeneric(endpoint{"setup", "/api/staticResource/count"}, action, "staticResource", args, stdout, cwd)
	default:
		return fmt.Errorf("unsupported staticResource action: %s", action)
	}
}

func postClass(stdout io.Writer, projectPath string, cfg config.Config, base string, apiPath string, body map[string]any) error {
	var res map[string]any
	if err := postClassResponse(projectPath, cfg, base, apiPath, body, &res); err != nil {
		return err
	}
	return printJSON(stdout, res)
}

func postClassRedacted(stdout io.Writer, projectPath string, cfg config.Config, base string, apiPath string, body map[string]any) error {
	var res map[string]any
	if err := postClassResponse(projectPath, cfg, base, apiPath, body, &res); err != nil {
		return err
	}
	return printJSONNoHTMLEscape(stdout, redactApiRegistrarLogValue(res))
}

func postClassResponse(projectPath string, cfg config.Config, base string, apiPath string, body map[string]any, res *map[string]any) error {
	svc := postClassServiceBase(cfg, base)
	return postClassAbsoluteResponse(projectPath, cfg, svc+apiPath, body, res)
}

func postClassAbsoluteResponse(projectPath string, cfg config.Config, endpoint string, body map[string]any, res *map[string]any) error {
	if err := requireLightningRemote(cfg, "setup/api service request"); err != nil {
		return err
	}
	accessToken := firstNonBlankString(strings.TrimSpace(os.Getenv("CLOUDCC_ACCESS_TOKEN")), config.String(cfg, "accessToken"))
	if err := httpclient.New().PostClass(endpoint, body, accessToken, res); err != nil {
		if refreshed, refreshErr := refreshConfigAfterAccessTokenError(projectPath, err); refreshErr != nil {
			return refreshErr
		} else if refreshed != nil {
			cfg = refreshed
			accessToken = config.String(cfg, "accessToken")
			*res = nil
			return httpclient.New().PostClass(endpoint, body, accessToken, res)
		}
		return err
	}
	if msg := config.AccessTokenErrorMessage(*res); msg != "" {
		refreshed, refreshErr := refreshConfigAfterAccessTokenError(projectPath, msg)
		if refreshErr != nil {
			return refreshErr
		}
		if refreshed != nil {
			cfg = refreshed
			accessToken = config.String(cfg, "accessToken")
			*res = nil
			if err := httpclient.New().PostClass(endpoint, body, accessToken, res); err != nil {
				return err
			}
			if retryMsg := config.AccessTokenErrorMessage(*res); retryMsg != "" {
				_ = config.ClearCacheEntry(projectPath)
				return fmt.Errorf("CloudCC accessToken refresh succeeded but the target service still rejected the refreshed token: %s", retryMsg)
			}
		}
	}
	return nil
}

func postDevconsoleEnvelopeResponse(projectPath string, cfg config.Config, apiPath string, body map[string]any, header func(config.Config) map[string]any, res *map[string]any) error {
	if err := requireLightningRemote(cfg, "devconsole request"); err != nil {
		return err
	}
	endpoint := strings.TrimRight(baseURL(cfg), "/") + pageComponentDevDispatch(cfg) + apiPath
	if err := httpclient.New().PostEnvelope(endpoint, body, header(cfg), res); err != nil {
		if refreshed, refreshErr := refreshConfigAfterAccessTokenError(projectPath, err); refreshErr != nil {
			return refreshErr
		} else if refreshed != nil {
			cfg = refreshed
			endpoint = strings.TrimRight(baseURL(cfg), "/") + pageComponentDevDispatch(cfg) + apiPath
			*res = nil
			return httpclient.New().PostEnvelope(endpoint, body, header(cfg), res)
		}
		return err
	}
	if msg := config.AccessTokenErrorMessage(*res); msg != "" {
		refreshed, refreshErr := refreshConfigAfterAccessTokenError(projectPath, msg)
		if refreshErr != nil {
			return refreshErr
		}
		if refreshed != nil {
			cfg = refreshed
			endpoint = strings.TrimRight(baseURL(cfg), "/") + pageComponentDevDispatch(cfg) + apiPath
			*res = nil
			if err := httpclient.New().PostEnvelope(endpoint, body, header(cfg), res); err != nil {
				return err
			}
			if retryMsg := config.AccessTokenErrorMessage(*res); retryMsg != "" {
				_ = config.ClearCacheEntry(projectPath)
				return fmt.Errorf("CloudCC accessToken refresh succeeded but the target service still rejected the refreshed token: %s", retryMsg)
			}
		}
	}
	return nil
}

func postDevconsoleRawEnvelopeResponse(projectPath string, cfg config.Config, apiPath string, body map[string]any, header func(config.Config) map[string]any, res *map[string]any) error {
	if err := requireLightningRemote(cfg, "devconsole request"); err != nil {
		return err
	}
	endpoint := strings.TrimRight(baseURL(cfg), "/") + pageComponentDevDispatch(cfg) + apiPath
	envelope := map[string]any{"head": header(cfg), "body": body}
	if err := httpclient.New().PostRaw(endpoint, envelope, nil, res); err != nil {
		if refreshed, refreshErr := refreshConfigAfterAccessTokenError(projectPath, err); refreshErr != nil {
			return refreshErr
		} else if refreshed != nil {
			cfg = refreshed
			endpoint = strings.TrimRight(baseURL(cfg), "/") + pageComponentDevDispatch(cfg) + apiPath
			envelope = map[string]any{"head": header(cfg), "body": body}
			*res = nil
			return httpclient.New().PostRaw(endpoint, envelope, nil, res)
		}
		return err
	}
	if msg := config.AccessTokenErrorMessage(*res); msg != "" {
		refreshed, refreshErr := refreshConfigAfterAccessTokenError(projectPath, msg)
		if refreshErr != nil {
			return refreshErr
		}
		if refreshed != nil {
			cfg = refreshed
			endpoint = strings.TrimRight(baseURL(cfg), "/") + pageComponentDevDispatch(cfg) + apiPath
			envelope = map[string]any{"head": header(cfg), "body": body}
			*res = nil
			if err := httpclient.New().PostRaw(endpoint, envelope, nil, res); err != nil {
				return err
			}
			if retryMsg := config.AccessTokenErrorMessage(*res); retryMsg != "" {
				_ = config.ClearCacheEntry(projectPath)
				return fmt.Errorf("CloudCC accessToken refresh succeeded but the target service still rejected the refreshed token: %s", retryMsg)
			}
		}
	}
	return nil
}

func postClassServiceBase(cfg config.Config, base string) string {
	if base == "api" {
		return strings.TrimRight(config.String(cfg, "apiSvc"), "/")
	}
	return strings.TrimRight(config.String(cfg, "setupSvc"), "/")
}

func requireLightningRemote(cfg config.Config, capability string) error {
	if config.IsHorizontal(cfg) {
		return fmt.Errorf("%s is not yet supported for platformMode=horizontal; no Lightning setup-svc/api-svc fallback is allowed", capability)
	}
	return nil
}

func refreshConfigAfterAccessTokenError(projectPath string, tokenError any) (config.Config, error) {
	msg := config.AccessTokenErrorMessage(tokenError)
	if msg == "" {
		return nil, nil
	}
	if strings.TrimSpace(os.Getenv("CLOUDCC_ACCESS_TOKEN")) != "" {
		return nil, fmt.Errorf("CloudCC accessToken was rejected by the target service, but CLOUDCC_ACCESS_TOKEN is explicitly set so the CLI will not refresh it automatically: %s", msg)
	}
	refreshed, err := config.RefreshAccessToken(projectPath)
	if err != nil {
		return nil, fmt.Errorf("CloudCC accessToken was rejected by the target service (%s), and refresh through /api/cauth/token failed: %w", msg, err)
	}
	if config.String(refreshed, "accessToken") == "" {
		return nil, fmt.Errorf("CloudCC accessToken was rejected by the target service (%s), and refresh through /api/cauth/token did not return data.accessToken", msg)
	}
	return refreshed, nil
}

func destructiveFlags(args []string) (bool, string) {
	execute := false
	approval := ""
	for i := 0; i < len(args); i++ {
		arg := strings.TrimSpace(args[i])
		switch {
		case arg == "--execute":
			execute = true
		case arg == "--approval" && i+1 < len(args):
			i++
			approval = strings.TrimSpace(args[i])
		case strings.HasPrefix(arg, "--approval="):
			approval = strings.TrimSpace(strings.TrimPrefix(arg, "--approval="))
		}
	}
	return execute, approval
}

func objectCreateAccessableFlag(args []string) ([]string, string, error) {
	filtered := make([]string, 0, len(args))
	accessable := ""
	for i := 0; i < len(args); i++ {
		arg := strings.TrimSpace(args[i])
		switch {
		case arg == "--accessable":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("cloudcc create object --accessable requires one of 0, 1, or 2")
			}
			i++
			value, err := normalizeObjectCreateAccessable(args[i])
			if err != nil {
				return nil, "", err
			}
			accessable = value
		case strings.HasPrefix(arg, "--accessable="):
			value, err := normalizeObjectCreateAccessable(strings.TrimPrefix(arg, "--accessable="))
			if err != nil {
				return nil, "", err
			}
			accessable = value
		default:
			filtered = append(filtered, args[i])
		}
	}
	return filtered, accessable, nil
}

func normalizeObjectCreateAccessable(value string) (string, error) {
	value = strings.TrimSpace(value)
	switch value {
	case "0", "1", "2":
		return value, nil
	default:
		return "", fmt.Errorf("cloudcc create object --accessable only supports 0 (private), 1 (public read), or 2 (public read/write)")
	}
}

func readMarkedSource(file string) (string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	text := string(b)
	re := regexp.MustCompile(`(?s)//\s*@SOURCE_CONTENT_START\r?\n(.*?)\r?\n\s*//\s*@SOURCE_CONTENT_END`)
	if m := re.FindStringSubmatch(text); len(m) > 1 {
		return m[1], nil
	}
	return text, nil
}

func extractMainBody(content string) (string, error) {
	idx := strings.Index(content, "function main")
	if idx < 0 {
		return "", fmt.Errorf("no function main($CCDK, obj) found")
	}
	open := strings.Index(content[idx:], "{")
	if open < 0 {
		return "", fmt.Errorf("main function has no body")
	}
	start := idx + open + 1
	depth := 1
	inSingle, inDouble, inTemplate, escaped := false, false, false, false
	for i := start; i < len(content); i++ {
		ch := content[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inTemplate {
			if ch == '`' {
				inTemplate = false
			}
			continue
		}
		switch ch {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '`':
			inTemplate = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return content[start:i], nil
			}
		}
	}
	return "", fmt.Errorf("main function braces are not balanced")
}

func configID(data map[string]any) any {
	for _, key := range []string{"id", "devid", "devId"} {
		if v := data[key]; v != nil {
			value := strings.TrimSpace(fmt.Sprint(v))
			if value != "" && value != "<nil>" {
				return v
			}
		}
	}
	return ""
}

func baseURL(cfg config.Config) string {
	if v := config.String(cfg, "baseUrl"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://developer.apis.cloudcc.cn"
}

func printJSON(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

func printJSONNoHTMLEscape(w io.Writer, v any) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(v)
}

func firstArg(args []string, fallback string) string {
	if len(args) == 0 || args[0] == "" {
		return fallback
	}
	return args[0]
}

func firstAny(values ...any) any {
	for _, v := range values {
		if v != nil && fmt.Sprint(v) != "" && fmt.Sprint(v) != "<nil>" {
			return v
		}
	}
	return nil
}

func labelToSlug(label string) string {
	s := strings.ToLower(strings.TrimSpace(label))
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	if s == "" {
		return "custom_object"
	}
	return s
}
