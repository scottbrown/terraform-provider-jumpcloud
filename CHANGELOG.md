## 0.2.0 (Unreleased)

BREAKING CHANGES:

* resource/jumpcloud_application: Create, read, update, delete and list now use the v1 `/api/applications` endpoint. The v2 API has no CRUD endpoints for SSO applications. ([#37](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/37))

ENHANCEMENTS:

* resource/jumpcloud_user_group: Add `email`, `member_query`, `member_query_exemptions`, `member_suggestions_notify` and `attributes` (`sudo`, `posix_groups`, `ldap_groups`, `radius_reply`, `samba_enabled`). ([#33](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/33))
* resource/jumpcloud_system_group: Add `email`, `member_query_exemptions`, `member_suggestions_notify` and `attributes`. ([#34](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/34))
* data-source/jumpcloud_user_group, data-source/jumpcloud_system_group: Add `email`, `member_query` (user group) and `member_suggestions_notify`.
* resource/jumpcloud_command: Add `description`, `time_to_live_seconds`, `schedule_year`, `files`, `command_runners`, `template` and `templating_required`. ([#35](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/35))
* data-source/jumpcloud_command: Add `description`.
* resource/jumpcloud_command_association: Document `password_manager_item` as a target type. ([#36](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/36))
* resource/jumpcloud_application: Add `config`, `description`, `beta`, `learn_more` and `color`. Removing `logo` now deletes the custom logo. ([#37](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/37))
* resource/jumpcloud_password_policy: Add `group_ids`. `precedence` is now applied with the `/passwordpolicies/precedence/set` endpoint. ([#38](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/38))

BUG FIXES:

* resource/jumpcloud_password_policy: Create and update now send the policy inside a `policy` object, as the API expects.
* resource/jumpcloud_user_group: An unset `description` no longer shows drift after refresh.
* resource/jumpcloud_user_group, resource/jumpcloud_system_group: An invalid `member_query` JSON value is now an error. It was silently ignored.

## 0.1.2 (December 4, 2026)

BUG FIXES:

* resource/jumpcloud_approval_flow: `visible_to` is now sent to the API as an array of group IDs, as the JumpCloud API expects. It was sent as an array of `{"id": ...}` objects.

## 0.1.1 (December 4, 2026)

BUG FIXES:

* provider: Resources deleted outside Terraform are now removed from state on refresh instead of failing with a 404 error. `client.IsNotFound` did not recognise the wrapped errors every client call returns.
* resource/jumpcloud_notification_channel: Setting `enabled = false` now disables the channel. The PATCH request omitted `false` values.
* resource/jumpcloud_authentication_policy: Setting `disabled = false` now re-enables the policy. The PATCH request omitted `false` values.

## 0.1.0 (December 4, 2026)

FEATURES:

* **New Provider:** `jumpcloud` — manage JumpCloud resources via the v2 API. Configure with `api_key`, `org_id`, and `base_url` or the matching `JUMPCLOUD_*` environment variables.
* **New Resource:** `jumpcloud_user_group`
* **New Resource:** `jumpcloud_user_group_membership`
* **New Resource:** `jumpcloud_approval_flow`
* **New Resource:** `jumpcloud_approval_flow_settings`
* **New Resource:** `jumpcloud_command`
* **New Resource:** `jumpcloud_command_association`
* **New Resource:** `jumpcloud_policy`
* **New Resource:** `jumpcloud_policy_association`
* **New Resource:** `jumpcloud_password_policy`
* **New Resource:** `jumpcloud_policy_group`
* **New Resource:** `jumpcloud_policy_group_membership`
* **New Resource:** `jumpcloud_policy_group_association`
* **New Resource:** `jumpcloud_software_app`
* **New Resource:** `jumpcloud_software_app_association`
* **New Resource:** `jumpcloud_scheduled_report`
* **New Resource:** `jumpcloud_notification_channel`
* **New Resource:** `jumpcloud_system_group`
* **New Resource:** `jumpcloud_system_group_membership`
* **New Resource:** `jumpcloud_ip_list`
* **New Resource:** `jumpcloud_authentication_policy`
* **New Resource:** `jumpcloud_role`
* **New Resource:** `jumpcloud_application`
* **New Resource:** `jumpcloud_application_association`
* **New Data Source:** `jumpcloud_user_group`
* **New Data Source:** `jumpcloud_approval_flow`
* **New Data Source:** `jumpcloud_command`
* **New Data Source:** `jumpcloud_policy`
* **New Data Source:** `jumpcloud_policy_template`
* **New Data Source:** `jumpcloud_password_policy`
* **New Data Source:** `jumpcloud_policy_group`
* **New Data Source:** `jumpcloud_software_app`
* **New Data Source:** `jumpcloud_scheduled_report`
* **New Data Source:** `jumpcloud_notification_channel`
* **New Data Source:** `jumpcloud_system_group`
* **New Data Source:** `jumpcloud_ip_list`
* **New Data Source:** `jumpcloud_authentication_policy`
* **New Data Source:** `jumpcloud_role`
* **New Data Source:** `jumpcloud_application`
