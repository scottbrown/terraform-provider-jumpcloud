## 0.6.0 (Unreleased)

FEATURES:

* **New Resource:** `jumpcloud_user_group_association` — gives a user group access to a system, system group, Active Directory, Google Workspace or Microsoft 365 directory, LDAP or RADIUS server, application, IdP routing policy or password manager item. ([#23](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/23))
* **New Resource:** `jumpcloud_user_association` — gives one user the same access directly, without a user group. On a `system` or `system_group` target, the optional `sudo` block sets administrator permissions; changing it replaces the association. ([#25](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/25))

BUG FIXES:

* resource/jumpcloud_command_association, resource/jumpcloud_policy_association, resource/jumpcloud_policy_group_association, resource/jumpcloud_software_app_association, resource/jumpcloud_application_association, resource/jumpcloud_user_group_membership, resource/jumpcloud_system_group_membership, resource/jumpcloud_policy_group_membership: Refresh no longer removes an existing association or membership from state, which made the next plan add it again. The provider now reads the `to` object in each entry that JumpCloud returns, and reads every page of the list, not only the first 10 entries.

## 0.5.1 (December 18, 2026)

BUG FIXES:

* resource/jumpcloud_policy: Applying a custom MDM policy no longer fails with `Provider produced inconsistent result after apply`, and no longer plans a change on every run, when the payload is not in the exact form JumpCloud stores. JumpCloud puts the property list on one line and sets the profile's own `PayloadIdentifier` to `com.jumpcloud.mdm.custom-policy.<PayloadUUID>`. The provider now compares `values` by content: JSON by its values, and a base64-encoded XML property list by its settings, leaving out that `PayloadIdentifier`. State keeps the value from the configuration.

## 0.5.0 (December 14, 2026)

FEATURES:

* **New Resource:** `jumpcloud_user` — a JumpCloud user (v1 system user), with identity, organization, contact, access and security settings, custom attributes, addresses and phone numbers. A password is set through the write-only `password_wo` and is sent only on create and when `password_wo_version` changes, so it is never stored in state (Terraform 1.11 or later). Removing an optional string or list from the configuration clears it in JumpCloud; the booleans, `unix_uid`, `unix_guid` and `state` keep the value JumpCloud holds when they are left out. ([#21](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/21))
* **New Data Source:** `jumpcloud_user`, looked up by `id`, `username` or `email`. The username and email match ignores case. ([#21](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/21))

BUG FIXES:

* resource/jumpcloud_policy: Creating a policy no longer fails with `Parameter (body) failed schema validation: must be object`. The provider sent the template as a string; JumpCloud takes an object holding the template ID.
* resource/jumpcloud_application: A logo set in JumpCloud no longer plans an update when the configuration has no `logo` block. JumpCloud assigns the logo URL on upload, so `logo` now shows the value JumpCloud holds when it is left out.

## 0.4.1 (December 8, 2026)

NOTES:

* resource/jumpcloud_user_group: Custom attributes are shown only when the resource has an `attributes` block. Without one they are still kept on update, but they do not appear in state.

ENHANCEMENTS:

* resource/jumpcloud_user_group: Add `attributes.custom_attributes`, a map of the group's string-valued custom attributes. When it is left out, it shows the values JumpCloud holds and keeps them. ([#80](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/80))

BUG FIXES:

* resource/jumpcloud_user_group: An update no longer removes the custom attributes of a group. The provider did not model them, so the `attributes` object it sent left them out. It now reads the group before an update and carries them over, including those whose value is not a string. ([#80](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/80))

## 0.4.0 (December 8, 2026)

NOTES:

* resource/jumpcloud_user_group, resource/jumpcloud_system_group: After upgrading, a group that already has a member query, member query exemptions, an email or attributes in JumpCloud, and whose configuration does not set them, shows a plan that removes them. Add the attributes to the configuration before you apply. `terraform plan` shows the values JumpCloud holds.

ENHANCEMENTS:

* resource/jumpcloud_user_group: Add `email`, `member_query`, `member_query_exemptions`, `member_suggestions_notify` and `attributes` (`sudo`, `posix_groups`, `ldap_groups`, `radius_reply`, `samba_enabled`). ([#33](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/33))
* resource/jumpcloud_system_group: Add `email`, `member_query_exemptions`, `member_suggestions_notify` and `attributes`. ([#34](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/34))
* data-source/jumpcloud_user_group, data-source/jumpcloud_system_group: Add `email` and `member_suggestions_notify`. The user group data source also gains `member_query`.
* data-source/jumpcloud_application: Add `description`, `beta`, `learn_more`, `color` and `config`, the connector settings as a JSON object. ([#37](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/37))
* resource/jumpcloud_command: Add `description`, `time_to_live_seconds`, `schedule_year`, `files` and `command_runners`. Each keeps the value JumpCloud holds when it is left out of the configuration. ([#35](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/35))
* data-source/jumpcloud_command: Add `description`. ([#35](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/35))
* resource/jumpcloud_command_association: Document `password_manager_item` as a target type. The resource already accepted it. ([#36](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/36))

BUG FIXES:

* resource/jumpcloud_user_group: Reading a group whose member query is a `Search` no longer drops its `searchFilters`. The client did not model the field.
* resource/jumpcloud_user_group: An unset `description` no longer shows drift after refresh.
* resource/jumpcloud_user_group, resource/jumpcloud_system_group: An invalid `member_query` JSON value is now an error. It was silently ignored.

## 0.3.0 (December 8, 2026)

FEATURES:

* **New Resource:** `jumpcloud_automation_variable` — the value behind a `{{name}}` placeholder in a templated command. A secret is set through the write-only `value_wo`, so it is never stored in state (Terraform 1.11 or later). Uses an API that JumpCloud has not published. ([#71](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/71))
* **New Resource:** `jumpcloud_automation_variable_association` — binds an automation variable to a command. ([#71](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/71))
* **New Data Source:** `jumpcloud_automation_variable` ([#71](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/71))

ENHANCEMENTS:

* resource/jumpcloud_command: Add `templating_required` and `template`, so that a command whose script uses `{{name}}` placeholders can be managed. `templating_required` is sent on every create and update, and both attributes keep the value JumpCloud holds when they are left out of the configuration. ([#69](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/69))
* data-source/jumpcloud_command: Add `templating_required` and `template`. ([#69](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/69))

## 0.2.0 (December 8, 2026)

BREAKING CHANGES:

* resource/jumpcloud_approval_flow: `fixed_duration` is now a string holding the ISO 8601 duration (for example `"PT1H"`), not a boolean. Replace `fixed_duration = true` with the duration you want and remove `fixed_duration = false`. Existing state is upgraded automatically and the real duration is read from JumpCloud on the next refresh. ([#64](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/64))

ENHANCEMENTS:

* resource/jumpcloud_approval_flow: Add `ttl_config`, `multi_select_durations` and `approvers`. Each keeps the value JumpCloud holds when it is left out of the configuration. ([#64](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/64))

BUG FIXES:

* resource/jumpcloud_approval_flow: Creating or updating a flow no longer sets its duration to one day. The provider sent a hard-coded `P1D` whenever `fixed_duration` was true, which lengthened time-limited access on any edit. ([#64](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/64))
* resource/jumpcloud_approval_flow: An update no longer drops the approvers, Slack DM setting, Slack configuration and device-level permission of a flow. The provider now reads the flow and sends those values back unchanged. ([#64](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/64))
* resource/jumpcloud_approval_flow: Creating a flow without `approver_requirement` or `category` no longer fails with an unknown value after apply.
* resource/jumpcloud_user_group: Reading or importing a group whose member query is a `Filter` list no longer fails with an unmarshalling error. The API returns each filter as a string; the client decoded them as objects. ([#63](https://github.com/scottbrown/terraform-provider-jumpcloud/issues/63))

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
