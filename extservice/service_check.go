/*
 * Copyright 2024 steadybit GmbH. All rights reserved.
 */

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2024 Steadybit GmbH

package extservice

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
	"github.com/steadybit/extension-stackstate/config"
)

type ServiceStatusCheckAction struct{}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[ServiceStatusCheckState]           = (*ServiceStatusCheckAction)(nil)
	_ action_kit_sdk.ActionWithStatus[ServiceStatusCheckState] = (*ServiceStatusCheckAction)(nil)
)

type ServiceStatusCheckState struct {
	ServiceId          string
	ServiceName        string
	ClusterName        string
	End                time.Time
	ExpectedStatus     string
	StatusCheckMode    string
	StatusCheckSuccess bool
	FailEarly          bool
	// DeviationTitle remembers the first observed deviation in 'All the time' + fail-at-end mode
	// (FailEarly = false) so it can be reported once the step ends.
	DeviationTitle string
	// LastApiError remembers the last transient API error (transport error, 429 or 5xx) tolerated in
	// 'At least once' mode or without an expected status, so a failing check can name it.
	LastApiError string
	// ApiFailing is true while the latest poll ended in a tolerated API error. A tolerated error is reported (pod
	// log and run log) when such a run of failing polls starts or when its error text changes, not on every poll.
	ApiFailing bool
	// ApiAnswered is true once a poll got an answer from StackState. A check that ends without a single answer
	// fails, also without an expected status.
	ApiAnswered bool
}

type GetSnapshotApi interface {
	GetServiceSnapshot(ctx context.Context, serviceId string) (*resty.Response, ViewSnapshotResponseWrapper, error)
}

func NewServiceStatusCheckAction() action_kit_sdk.Action[ServiceStatusCheckState] {
	return &ServiceStatusCheckAction{}
}

func (m *ServiceStatusCheckAction) NewEmptyState() ServiceStatusCheckState {
	return ServiceStatusCheckState{}
}

func (m *ServiceStatusCheckAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.check", serviceTargetType),
		Label:       "StackState service",
		Description: "Collects the service status and optionally verifies that it matches the expected status.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(serviceIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType:          serviceTargetType,
			QuantityRestriction: extutil.Ptr(action_kit_api.QuantityRestrictionAll),
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label:       "Service name",
					Description: new("Find service by cluster, namespace and service"),
					Query:       "k8s.cluster-name=\"\" AND k8s.namespace=\"\" AND k8s.service.name=\"\"",
				},
			}),
		}),
		Technology: new("StackState"),

		Kind:        action_kit_api.Check,
		TimeControl: action_kit_api.TimeControlInternal,
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:         "duration",
				Label:        "Duration",
				Description:  new(""),
				Type:         action_kit_api.ActionParameterTypeDuration,
				DefaultValue: new("30s"),
				Order:        new(1),
				Required:     new(true),
			},
			{
				Name:        "expectedStatus",
				Label:       "Expected status",
				Description: new(""),
				Type:        action_kit_api.ActionParameterTypeString,
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "Clear",
						Value: "CLEAR",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Deviating",
						Value: "DEVIATING",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Critical",
						Value: "CRITICAL",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Unknown",
						Value: "UNKNOWN",
					},
				}),
				Required: new(false),
				Order:    new(2),
			},
			{
				Name:         "statusCheckMode",
				Label:        "Check mode",
				Description:  new("Should the step succeed if the expected status is observed at least once or all the time?"),
				Type:         action_kit_api.ActionParameterTypeString,
				DefaultValue: new(statusCheckModeAllTheTime),
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "All the time",
						Value: statusCheckModeAllTheTime,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "At least once",
						Value: statusCheckModeAtLeastOnce,
					},
				}),
				Required: new(true),
				Order:    new(4),
			},
			{
				Name:         "failEarly",
				Label:        "Fail early",
				Description:  new("If enabled, the check fails as soon as a deviating status is observed. If disabled, the check keeps collecting events for the whole duration and only fails at the end of the step. Only affects the \"All the time\" mode; \"At least once\" can only be evaluated at the end of the step."),
				Type:         action_kit_api.ActionParameterTypeBoolean,
				DefaultValue: new("true"),
				Required:     new(false),
				Order:        new(5),
			},
		},
		Widgets: new([]action_kit_api.Widget{
			action_kit_api.StateOverTimeWidget{
				Type:  action_kit_api.ComSteadybitWidgetStateOverTime,
				Title: "StackState service status",
				Identity: action_kit_api.StateOverTimeWidgetIdentityConfig{
					From: attributeServiceId,
				},
				Label: action_kit_api.StateOverTimeWidgetLabelConfig{
					From: attributeK8ServiceName,
				},
				State: action_kit_api.StateOverTimeWidgetStateConfig{
					From: attributeState,
				},
				Tooltip: action_kit_api.StateOverTimeWidgetTooltipConfig{
					From: attributeTooltip,
				},
				Url: new(action_kit_api.StateOverTimeWidgetUrlConfig{
					From: new(attributeUrl),
				}),
				Value: new(action_kit_api.StateOverTimeWidgetValueConfig{
					Hide: new(true),
				}),
			},
		}),
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("1s"),
		}),
	}
}

func (m *ServiceStatusCheckAction) Prepare(_ context.Context, state *ServiceStatusCheckState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	serviceId := request.Target.Attributes[attributeServiceId]
	if len(serviceId) == 0 {
		return nil, new(extension_kit.ToError("Target is missing the \"stackstate.service.id\" attribute", nil))
	}

	duration := request.Config["duration"].(float64)
	end := time.Now().Add(time.Millisecond * time.Duration(duration))

	var expectedStatus string
	if request.Config["expectedStatus"] != nil {
		expectedStatus = fmt.Sprintf("%v", request.Config["expectedStatus"])
	}
	var statusCheckMode = statusCheckModeAllTheTime
	if request.Config["statusCheckMode"] != nil {
		statusCheckMode = fmt.Sprintf("%v", request.Config["statusCheckMode"])
	}

	state.ServiceId = serviceId[0]
	state.ServiceName = request.Target.Attributes[attributeK8ServiceName][0]
	state.ClusterName = request.Target.Attributes[attributeK8ClusterName][0]
	state.End = end
	state.ExpectedStatus = expectedStatus
	state.StatusCheckMode = statusCheckMode
	state.StatusCheckSuccess = state.StatusCheckMode == statusCheckModeAllTheTime
	// Default to failing early to preserve the previous behavior for experiments that don't set this parameter.
	state.FailEarly = true
	if request.Config["failEarly"] != nil {
		state.FailEarly = extutil.ToBool(request.Config["failEarly"])
	}

	return nil, nil
}

func (m *ServiceStatusCheckAction) Start(ctx context.Context, state *ServiceStatusCheckState) (*action_kit_api.StartResult, error) {
	statusResult, err := MonitorStatusCheckStatus(ctx, state, Client)
	if statusResult == nil {
		return nil, err
	}
	return &action_kit_api.StartResult{
		Artifacts: statusResult.Artifacts,
		Error:     statusResult.Error,
		Messages:  statusResult.Messages,
		Metrics:   statusResult.Metrics,
	}, err
}

func (m *ServiceStatusCheckAction) Status(ctx context.Context, state *ServiceStatusCheckState) (*action_kit_api.StatusResult, error) {
	return MonitorStatusCheckStatus(ctx, state, Client)
}

func MonitorStatusCheckStatus(ctx context.Context, state *ServiceStatusCheckState, api GetSnapshotApi) (*action_kit_api.StatusResult, error) {
	now := time.Now()
	completed := now.After(state.End)
	component, err, transient := loadServiceComponent(ctx, state, api)
	if err != nil {
		// A transient error is a poll without an observation where a later poll can still pass the check: in
		// 'At least once' mode, or without an expected status. Anything else, like a 4xx (wrong credentials or
		// service id) or any error in 'All the time' mode, fails the check at once.
		tolerated := transient && (len(state.ExpectedStatus) == 0 || state.StatusCheckMode == statusCheckModeAtLeastOnce)
		if !tolerated {
			return nil, err
		}
		errorText := apiErrorText(err)
		var messages *action_kit_api.Messages
		if !state.ApiFailing || errorText != state.LastApiError {
			log.Warn().Str("serviceId", state.ServiceId).Str("serviceName", state.ServiceName).
				Msgf("StackState API error, skipping this poll of the service status: %s", errorText)
			messages = &action_kit_api.Messages{{
				Level:   new(action_kit_api.Warn),
				Message: fmt.Sprintf("StackState API error, skipping this poll of service \"%s\" (ID %s): %s", state.ServiceName, state.ServiceId, errorText),
			}}
		}
		state.ApiFailing = true
		state.LastApiError = errorText
		var checkError *action_kit_api.ActionKitError
		if completed && !state.ApiAnswered {
			checkError = new(action_kit_api.ActionKitError{
				Title: fmt.Sprintf("StackState never answered during the check of service \"%s\" (ID %s)",
					state.ServiceName,
					state.ServiceId),
				Detail: new("Last API error: " + state.LastApiError),
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		} else if completed && len(state.ExpectedStatus) > 0 && !state.StatusCheckSuccess {
			checkError = new(action_kit_api.ActionKitError{
				Title:  fmt.Sprintf("Service (ID %s) didn't have status \"%s\" at least once", state.ServiceId, state.ExpectedStatus),
				Detail: new("Last API error: " + state.LastApiError),
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		}
		return &action_kit_api.StatusResult{Completed: completed, Error: checkError, Messages: messages}, nil
	}
	state.ApiAnswered = true
	state.ApiFailing = false

	var checkError *action_kit_api.ActionKitError
	if len(state.ExpectedStatus) > 0 {
		componentHealthState := component.State.HealthState
		if state.StatusCheckMode == statusCheckModeAllTheTime {
			if componentHealthState != state.ExpectedStatus {
				if state.FailEarly {
					// Fail as soon as a deviating status is observed (present tense - it is deviating now).
					checkError = new(action_kit_api.ActionKitError{
						Title: fmt.Sprintf("Service \"%s\" (ID %s) has status \"%s\" whereas \"%s\" is expected",
							component.Name,
							state.ServiceId,
							componentHealthState,
							state.ExpectedStatus),
						Status: extutil.Ptr(action_kit_api.Failed),
					})
				} else if state.DeviationTitle == "" {
					// Remember the first deviation to report at the end (past tense - it may have recovered).
					state.DeviationTitle = fmt.Sprintf("Service \"%s\" (ID %s) had status \"%s\" whereas \"%s\" is expected",
						component.Name,
						state.ServiceId,
						componentHealthState,
						state.ExpectedStatus)
				}
			}
			if !state.FailEarly && completed && state.DeviationTitle != "" {
				checkError = new(action_kit_api.ActionKitError{
					Title:  state.DeviationTitle,
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		} else if state.StatusCheckMode == statusCheckModeAtLeastOnce {
			if componentHealthState == state.ExpectedStatus {
				state.StatusCheckSuccess = true
			}
			if completed && !state.StatusCheckSuccess {
				title := fmt.Sprintf("Service \"%s\" (ID %s) didn't have status \"%s\" at least once",
					component.Name,
					state.ServiceId,
					state.ExpectedStatus)
				checkError = new(action_kit_api.ActionKitError{
					Title:  title,
					Status: extutil.Ptr(action_kit_api.Failed),
				})
				if state.LastApiError != "" {
					checkError.Detail = new("Some polls failed. Last API error: " + state.LastApiError)
				}
			}
		}
	}

	return &action_kit_api.StatusResult{
		Completed: completed,
		Error:     checkError,
		Metrics: &[]action_kit_api.Metric{
			*toMetric(component, now),
		},
	}, nil
}

// loadServiceComponent returns the service's component, or an error and whether it is transient: a transport
// error, 429 or 5xx may pass with the next poll, a 4xx or a missing component won't.
func loadServiceComponent(ctx context.Context, state *ServiceStatusCheckState, api GetSnapshotApi) (*Component, *extension_kit.ExtensionError, bool) {
	res, stackStateResponse, err := api.GetServiceSnapshot(ctx, state.ServiceId)
	if err != nil {
		return nil, new(extension_kit.ToError(fmt.Sprintf("Failed to retrieve service states from StackState for service ID %s", state.ServiceId), err)), true
	}
	if !res.IsSuccess() {
		transient := res.StatusCode() == http.StatusTooManyRequests || res.StatusCode() >= 500
		return nil, new(extension_kit.ExtensionError{Title: fmt.Sprintf("StackState API responded with unexpected status code %d while retrieving service states for service ID %s", res.StatusCode(), state.ServiceId), Detail: new(fmt.Sprintf("Full response: %v", errorBody(res)))}), transient
	}
	if len(stackStateResponse.ViewSnapshotResponse.Components) == 0 {
		return nil, new(extension_kit.ToError(fmt.Sprintf("StackState returned no components for service ID %s", state.ServiceId), nil)), false
	}
	return &stackStateResponse.ViewSnapshotResponse.Components[0], nil, false
}

// maxErrorBody caps the response body in an error: a proxy in front of the API may answer with a full HTML page.
const maxErrorBody = 1024

func errorBody(res *resty.Response) string {
	body := strings.TrimSpace(res.String())
	if len(body) > maxErrorBody {
		body = body[:maxErrorBody] + "…(truncated)"
	}
	return body
}

// apiErrorText is the error's title and, for a transport error, its cause.
func apiErrorText(err *extension_kit.ExtensionError) string {
	if err.Detail != nil && *err.Detail != "" {
		return err.Title + ": " + *err.Detail
	}
	return err.Title
}

func toMetric(service *Component, now time.Time) *action_kit_api.Metric {
	var tooltip string
	var state string

	tooltip = fmt.Sprintf("Service status is: %s", service.State.HealthState)
	if service.State.HealthState == "UNKNOWN" {
		state = "warn"
	} else if service.State.HealthState == "CLEAR" {
		state = "success"
	} else if service.State.HealthState == "DEVIATING" {
		state = "warn"
	} else if service.State.HealthState == "CRITICAL" {
		state = "danger"
	}

	uiBaseUrl := config.Config.ApiBaseUrl
	if len(uiBaseUrl) >= 3 {
		uiBaseUrl = uiBaseUrl[:len(uiBaseUrl)-3]
	}

	serviceUrl := ""
	if len(service.Identifiers) > 0 {
		serviceUrl = fmt.Sprintf("%s/#/components/%s", uiBaseUrl, url.QueryEscape(service.Identifiers[0]))
	}

	return new(action_kit_api.Metric{
		Name: new("stackstate_service_status"),
		Metric: map[string]string{
			attributeServiceId:     strconv.Itoa(service.Id),
			attributeK8ServiceName: service.Name,
			attributeState:         state,
			attributeTooltip:       tooltip,
			attributeUrl:           serviceUrl,
		},
		Timestamp: now,
		Value:     0,
	})
}
