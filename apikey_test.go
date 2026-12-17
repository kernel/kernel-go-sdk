// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package kernel_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/kernel/kernel-go-sdk"
	"github.com/kernel/kernel-go-sdk/internal/testutil"
	"github.com/kernel/kernel-go-sdk/option"
)

func TestAPIKeyNewWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := kernel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.APIKeys.New(context.TODO(), kernel.APIKeyNewParams{
		Name:         "staging",
		DaysToExpire: kernel.Int(30),
		ExpiresAt:    kernel.Time(time.Now()),
		Policy: kernel.APIKeyNewParamsPolicy{
			Statements: []kernel.APIKeyNewParamsPolicyStatement{{
				Action:   "browsers:use",
				Resource: "projects/proj_abc123/browsers/br_abc123",
				Condition: kernel.APIKeyNewParamsPolicyStatementCondition{
					Key:      "source_ip",
					Operator: "in",
					Values:   []string{"203.0.113.0/24"},
				},
			}},
		},
		ProjectID:        kernel.String("proj_abc123"),
		ServiceAccountID: kernel.String("x"),
	})
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAPIKeyGetWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := kernel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.APIKeys.Get(
		context.TODO(),
		"id",
		kernel.APIKeyGetParams{
			IncludeDeleted: kernel.Bool(true),
		},
	)
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAPIKeyUpdateWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := kernel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.APIKeys.Update(
		context.TODO(),
		"id",
		kernel.APIKeyUpdateParams{
			Name: kernel.String("new-api-name"),
			Policy: kernel.APIKeyUpdateParamsPolicy{
				Statements: []kernel.APIKeyUpdateParamsPolicyStatement{{
					Action:   "browsers:use",
					Resource: "projects/proj_abc123/browsers/br_abc123",
					Condition: kernel.APIKeyUpdateParamsPolicyStatementCondition{
						Key:      "source_ip",
						Operator: "in",
						Values:   []string{"203.0.113.0/24"},
					},
				}},
			},
			SourceNetworks: []string{"203.0.113.0/24", "2001:db8::/32"},
		},
	)
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAPIKeyListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := kernel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.APIKeys.List(context.TODO(), kernel.APIKeyListParams{
		CreatedBy:          kernel.String("created_by"),
		IncludeDeleted:     kernel.Bool(true),
		Limit:              kernel.Int(100),
		Name:               kernel.String("name"),
		Offset:             kernel.Int(0),
		PrincipalType:      kernel.APIKeyListParamsPrincipalTypeUser,
		ProjectID:          kernel.String("project_id"),
		Query:              kernel.String("query"),
		ServiceAccountID:   kernel.String("service_account_id"),
		SortBy:             kernel.APIKeyListParamsSortByCreatedAt,
		SortDirection:      kernel.APIKeyListParamsSortDirectionAsc,
		SourceIPRestricted: kernel.Bool(true),
		Status:             kernel.APIKeyListParamsStatusActive,
	})
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAPIKeyDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := kernel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	err := client.APIKeys.Delete(context.TODO(), "id")
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAPIKeyRotateWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := kernel.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.APIKeys.Rotate(
		context.TODO(),
		"id",
		kernel.APIKeyRotateParams{
			DaysToExpire: kernel.Int(30),
			ExpireInDays: kernel.Int(7),
		},
	)
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
