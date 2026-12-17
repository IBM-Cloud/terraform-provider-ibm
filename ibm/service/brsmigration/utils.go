// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package brsmigration

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func getBrsInstance(d *schema.ResourceData, parts ...string) string {
	if v, ok := d.GetOk("brs_instance"); ok && v.(string) != "" {
		return v.(string)
	}
	if v, ok := d.GetOk("brs_crn"); ok && v.(string) != "" {
		return v.(string)
	}
	for _, part := range parts {
		if strings.HasPrefix(part, "crn:") {
			return part
		}
	}
	if len(parts) >= 3 {
		return parts[0]
	}
	return ""
}

// brsMigrationInstanceAndID returns the BRS instance and the migration ID of an
// ibm_brs_migration resource. Every migration call needs both, but the resource
// ID is the bare migration ID. The instance is taken from brs_crn, which is the
// CRN of the BRS instance backing the migration; on import (when brs_crn is not
// yet in state) the ID may be given as "<brs_instance>/<migration_id>" instead.
func brsMigrationInstanceAndID(d *schema.ResourceData) (brsInstance string, migrationID string, err error) {
	id := d.Id()
	if i := strings.LastIndex(id, "/"); i >= 0 {
		return id[:i], id[i+1:], nil
	}
	if v, ok := d.GetOk("brs_crn"); ok && v.(string) != "" {
		return v.(string), id, nil
	}
	return "", "", fmt.Errorf("cannot determine the BRS instance for migration %q: import it as <brs_instance>/<migration_id>", id)
}

// splitBrsID splits a resource ID of the form "<brs_instance>/<a>/<b>[/<c>]" into
// n trailing components plus the BRS instance. The BRS instance may itself be a
// CRN, which contains a "/" ("a/<account_id>"), so the ID is split from the right
// rather than on every "/".
func splitBrsID(id string, n int) (brsInstance string, rest []string, err error) {
	parts := strings.Split(id, "/")
	if len(parts) < n+1 {
		return "", nil, fmt.Errorf("the given id %q must be of the form <brs_instance>%s", id, strings.Repeat("/<id>", n))
	}
	cut := len(parts) - n
	return strings.Join(parts[:cut], "/"), parts[cut:], nil
}
