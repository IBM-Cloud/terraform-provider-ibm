// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package appconfiguration

import (
	"github.com/IBM/appconfiguration-go-admin-sdk/appconfigurationv1"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Field names of the API that only this package uses.
const (
	gitBranch     = "git_branch"
	gitConfigName = "git_config_name"
	gitFilePath   = "git_file_path"
	gitToken      = "git_token"
	gitUrl        = "git_url"
	lastSyncTime  = "last_sync_time"
)

const (
	snapshotResourceName  = "git config"
	snapshotResourcesName = "git_config"
)

var snapshotIdKeys = []string{GitConfigID}

// getFields returns the fields of a snapshot, as the user writes them (Input) or as the API returns them (Output).
// The API takes the ids of the collection and the environment, and returns their details as objects.
func getSnapshotFields(mode Mode) map[string]*schema.Schema {
	fields := Merge(
		GetAuditFields(snapshotResourceName),
		map[string]*schema.Schema{
			GitConfigID: mode.RequiredForceNew(NewString(
				"Git config id. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			gitConfigName: mode.Required(NewString(
				"Git config name. Allowed special characters are dot ( . ), hyphen( - ), underscore ( _ ) only.",
			)),
			gitUrl: mode.Required(NewString(
				"Git url used to connect to the git account, " +
					"for example `https://api.github.com/repos/{owner}/{repo_name}` for a personal account.",
			)),
			gitBranch: mode.Required(NewString(
				"Branch to which the configuration is written. Give the branch name only, without slashes at the start or the end. " +
					"The branch must exist in the repository.",
			)),
			gitFilePath: mode.Required(NewString(
				"Path of the file to which the configuration is written. It must contain the file name with a `json` extension. " +
					"Do not use slashes at the start or the end.",
			)),
			lastSyncTime: AsComputed(NewString("Latest time when the snapshot was synced to git.")),
			Collection: AsComputed(NewObject("Details of the collection.", map[string]*schema.Schema{
				Name:         AsComputed(NewString("Collection name.")),
				CollectionID: AsComputed(NewString("Collection Id.")),
			})),
			Environment: AsComputed(NewObject("Details of the environment.", map[string]*schema.Schema{
				Name:          AsComputed(NewString("Environment name.")),
				EnvironmentID: AsComputed(NewString("Environment Id.")),
				ColorCode:     AsComputed(NewString("Color code of the environment.")),
			})),
		},
	)
	if mode == Input {
		fields[CollectionID] = AsRequired(NewString("Collection Id."))
		fields[EnvironmentID] = AsRequired(NewString("Environment Id."))
		fields[gitToken] = AsRequired(NewString(
			"Git token, with enough permission to write and update the file. It is never returned by the API.",
		))
		fields[gitToken].Sensitive = true
	}
	return fields
}

// ResourceIBMAppConfigSnapshot returns the `ibm_app_config_snapshot` resource.
func ResourceIBMAppConfigSnapshot() *schema.Resource {
	return NewResource("Snapshot", snapshotIdKeys, getSnapshotFields(Input), Calls{
		Create: createSnapshot,
		Get:    getSnapshot,
		Update: updateSnapshot,
		Delete: deleteSnapshot,
	})
}

func createSnapshot(c *Call) (any, error) {
	// All the fields of a git config are required, so the options are filled from the schema.
	options := &appconfigurationv1.CreateGitconfigOptions{}
	if err := c.Fill(ForRead, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.CreateGitconfigWithContext(c.Ctx, options)
	return result, err
}

func getSnapshot(c *Call) (any, *core.DetailedResponse, error) {
	return c.Client.GetGitconfigWithContext(c.Ctx, c.Client.NewGetGitconfigOptions(c.IDs[0]))
}

func updateSnapshot(c *Call) (any, error) {
	options := c.Client.NewUpdateGitconfigOptions(c.IDs[0])
	if err := c.Fill(ForUpdate, options); err != nil {
		return nil, err
	}
	result, _, err := c.Client.UpdateGitconfigWithContext(c.Ctx, options)
	return result, err
}

func deleteSnapshot(c *Call) (*core.DetailedResponse, error) {
	return c.Client.DeleteGitconfigWithContext(c.Ctx, c.Client.NewDeleteGitconfigOptions(c.IDs[0]))
}
