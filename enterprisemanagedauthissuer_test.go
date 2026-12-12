// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package kernel_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/kernel/kernel-go-sdk"
	"github.com/kernel/kernel-go-sdk/internal/testutil"
	"github.com/kernel/kernel-go-sdk/option"
)

func TestEnterpriseManagedAuthIssuerNewWithOptionalParams(t *testing.T) {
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
	_, err := client.EnterpriseManagedAuth.Issuers.New(context.TODO(), kernel.EnterpriseManagedAuthIssuerNewParams{
		IssuerKind:           kernel.EnterpriseManagedAuthIssuerKindClaude,
		IssuerURL:            "x",
		Name:                 "x",
		ProjectScopeMode:     kernel.EnterpriseManagedAuthProjectScopeModeSelectedProject,
		AdminPolicyOptions:   []string{"string"},
		AllowedClientIDs:     []string{"x"},
		Enabled:              kernel.Bool(true),
		JitProjectAutoCreate: kernel.Bool(true),
		MemberPolicyOptions:  []string{"string"},
		SelectedProjectID:    kernel.String("selected_project_id"),
		SSO: kernel.EnterpriseManagedAuthSSOConfigParam{
			SSOConnectionID:     "x",
			SAMLNameQualifier:   kernel.String("saml_name_qualifier"),
			SAMLNameidFormat:    kernel.String("saml_nameid_format"),
			SAMLSpNameQualifier: kernel.String("saml_sp_name_qualifier"),
		},
	})
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEnterpriseManagedAuthIssuerGet(t *testing.T) {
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
	_, err := client.EnterpriseManagedAuth.Issuers.Get(context.TODO(), "id")
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEnterpriseManagedAuthIssuerUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.EnterpriseManagedAuth.Issuers.Update(
		context.TODO(),
		"id",
		kernel.EnterpriseManagedAuthIssuerUpdateParams{
			ExpectedVersion:      1,
			AdminPolicyOptions:   []string{"string"},
			AllowedClientIDs:     []string{"x"},
			Enabled:              kernel.Bool(true),
			JitProjectAutoCreate: kernel.Bool(true),
			MemberPolicyOptions:  []string{"string"},
			Name:                 kernel.String("x"),
			ProjectScopeMode:     kernel.EnterpriseManagedAuthProjectScopeModeSelectedProject,
			SelectedProjectID:    kernel.String("selected_project_id"),
			SSO: kernel.EnterpriseManagedAuthSSOConfigParam{
				SSOConnectionID:     "x",
				SAMLNameQualifier:   kernel.String("saml_name_qualifier"),
				SAMLNameidFormat:    kernel.String("saml_nameid_format"),
				SAMLSpNameQualifier: kernel.String("saml_sp_name_qualifier"),
			},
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

func TestEnterpriseManagedAuthIssuerListWithOptionalParams(t *testing.T) {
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
	_, err := client.EnterpriseManagedAuth.Issuers.List(context.TODO(), kernel.EnterpriseManagedAuthIssuerListParams{
		Limit:  kernel.Int(1),
		Offset: kernel.Int(0),
	})
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestEnterpriseManagedAuthIssuerDelete(t *testing.T) {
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
	err := client.EnterpriseManagedAuth.Issuers.Delete(context.TODO(), "id")
	if err != nil {
		var apierr *kernel.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
