package site

import (
	"context"
	"strconv"

	"go.laravel.com/db"
)

// maxTopicsToRequireCompletion is Wizard#max_topics_to_require_completion.
const maxTopicsToRequireCompletion = 15

// BypassWizardCheck is the side effect of Wizard#requires_completion? that
// SiteSerializer#include_wizard_required? triggers for every visitor: a
// site with more than 15 topics stores bypass_wizard_check = true (a
// SiteSetting write, data type bool) so the check is skipped from then on.
// It runs only while the wizard is enabled and not bypassed.
func BypassWizardCheck(ctx context.Context) error {
	n, err := db.SelectOne[int](ctx, `select count(*) from (select 1 from topics where topics.deleted_at is null
		limit `+strconv.Itoa(maxTopicsToRequireCompletion+1)+`) subquery_for_count`)
	if err != nil || n <= maxTopicsToRequireCompletion {
		return err
	}
	res, err := db.Exec(ctx, `update site_settings set value = 't', updated_at = now() where name = 'bypass_wizard_check'`)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows > 0 {
		return nil
	}
	_, err = db.Exec(ctx, `insert into site_settings (name, data_type, value, created_at, updated_at)
		values ('bypass_wizard_check', 5, 't', now(), now())`)
	return err
}
