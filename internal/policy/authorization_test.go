package policy_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

type releaseAuthorization struct {
	Schema                int    `json:"schema"`
	State                 string `json:"state"`
	Repository            string `json:"repository"`
	Tag                   string `json:"tag"`
	BaseMain              string `json:"base_main"`
	UserChoice            string `json:"user_choice"`
	AuthorizationPR       bool   `json:"authorization_pr"`
	MergeAuthorizationPR  bool   `json:"merge_authorization_pr"`
	PushTag               bool   `json:"push_tag"`
	CreateDraft           bool   `json:"create_draft"`
	ManualPublish         bool   `json:"manual_publish"`
	ManualPublishRequires string `json:"manual_publish_requires"`
}

func validateReleaseAuthorization(data string) error {
	var receipt releaseAuthorization
	if err := json.Unmarshal([]byte(data), &receipt); err != nil {
		return err
	}
	want := releaseAuthorization{
		Schema: 1, State: "user_authorized",
		Repository: "otrumb/abi-evolution-oracle", Tag: "v0.1.1",
		BaseMain:        "1e09bc0e3efbb0c854a1ca55165531ca9a3c6883",
		UserChoice:      "Phat hanh ca hai",
		AuthorizationPR: true, MergeAuthorizationPR: true, PushTag: true,
		CreateDraft: true, ManualPublish: true,
		ManualPublishRequires: "draft_assets_verified",
	}
	if receipt != want {
		return fmt.Errorf("v0.1.1 publication authorization missing or outside approved scope")
	}
	return nil
}

func Test_Release_authorization_requires_version_specific_user_approval(t *testing.T) {
	data := readFile(t, filepath.Join(repositoryRoot(t), "docs", "publication-authorization-v0.1.1.json"))
	if err := validateReleaseAuthorization(data); err != nil {
		t.Fatal(err)
	}
}

func Test_Release_authorization_rejects_missing_or_changed_approval(t *testing.T) {
	data := readFile(t, filepath.Join(repositoryRoot(t), "docs", "publication-authorization-v0.1.1.json"))
	cases := []struct{ name, old, replacement string }{
		{"schema", `"schema": 1`, `"schema": 2`},
		{"state", "user_authorized", "pending"},
		{"repository", "otrumb/abi-evolution-oracle", "other/abi-evolution-oracle"},
		{"tag", "v0.1.1", "v0.1.2"},
		{"base", "1e09bc0e3efbb0c854a1ca55165531ca9a3c6883", "unknown"},
		{"choice", "Phat hanh ca hai", "prepare only"},
		{"authorization PR", `"authorization_pr": true`, `"authorization_pr": false`},
		{"merge", `"merge_authorization_pr": true`, `"merge_authorization_pr": false`},
		{"tag push", `"push_tag": true`, `"push_tag": false`},
		{"draft", `"create_draft": true`, `"create_draft": false`},
		{"publish", `"manual_publish": true`, `"manual_publish": false`},
		{"asset review", "draft_assets_verified", "none"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := strings.Replace(data, tc.old, tc.replacement, 1)
			if changed == data {
				t.Fatal("mutation did not change receipt")
			}
			if err := validateReleaseAuthorization(changed); err == nil {
				t.Fatal("changed authorization accepted")
			}
		})
	}
	for _, missing := range []string{"", "{}", "null", readFile(t, filepath.Join(repositoryRoot(t), "docs", "publication-authorization.json"))} {
		if err := validateReleaseAuthorization(missing); err == nil {
			t.Fatal("missing or historical authorization accepted")
		}
	}
}
