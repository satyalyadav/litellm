# litellm_customer Resource

Manages a LiteLLM customer (end-user) through the proxy's `/customer/*` management endpoints. Customers represent external end-users whose spend, rate limits, model allowlists, and object permissions you track and enforce independently of internal LiteLLM users and teams.

## Example Usage

### Customer with a Reusable Budget

```hcl
resource "litellm_budget" "enterprise_tier" {
  budget_id       = "enterprise-customer-tier"
  max_budget      = 500.0
  soft_budget     = 400.0
  tpm_limit       = 100000
  rpm_limit       = 500
  budget_duration = "30d"
}

resource "litellm_customer" "acme" {
  user_id              = "acme-prod-customer"
  alias                = "Acme Production"
  blocked              = false
  allowed_model_region = "us"
  default_model        = "gpt-4o"
  models               = ["gpt-4o", "claude-3-5-sonnet"]
  budget_id            = litellm_budget.enterprise_tier.budget_id
}
```

### Customer with Inline Budget and Object Permissions

```hcl
resource "litellm_customer" "beta_customer" {
  user_id         = "beta-customer-1"
  alias           = "Beta Customer"
  max_budget      = 100.0
  soft_budget     = 80.0
  tpm_limit       = 50000
  rpm_limit       = 100
  budget_duration = "30d"
  models          = ["gpt-4o"]
  object_permission = jsonencode({
    mcp_servers = ["mcp-server-1"]
  })
}
```

## Argument Reference

* `user_id` - (Required, ForceNew) Unique identifier for the customer (end-user).
* `alias` - (Optional) Human-friendly alias for the customer.
* `blocked` - (Optional) Whether to block requests for this customer. Defaults to `false`.
* `allowed_model_region` - (Optional) Restrict requests to models in the specified region (`"eu"` or `"us"`).
* `default_model` - (Optional) Default model to use if no equivalent model exists in the allowed region.
* `models` - (Optional) List of models this customer is allowed to call. Setting an empty list clears the allowlist on update.
* `object_permission` - (Optional) JSON object string of customer-specific object permissions (such as `mcp_servers`, `mcp_access_groups`, `vector_stores`, and `agents`).
* `budget_id` - (Optional, Computed) ID of an existing `litellm_budget` to attach to this customer. Conflicts with inline budget fields. Use an external `litellm_budget` when you want to update rate limits or budget duration in place without recreating the customer.
* `max_budget` - (Optional) Maximum budget in USD for this customer. Conflicts with `budget_id`.
* `soft_budget` - (Optional, ForceNew) Soft budget in USD that triggers alerts without blocking requests. Conflicts with `budget_id`.
* `max_parallel_requests` - (Optional, ForceNew) Maximum concurrent requests allowed for this customer. Conflicts with `budget_id`.
* `tpm_limit` - (Optional, ForceNew) Maximum tokens per minute allowed for this customer. Conflicts with `budget_id`.
* `rpm_limit` - (Optional, ForceNew) Maximum requests per minute allowed for this customer. Conflicts with `budget_id`.
* `tpd_limit` - (Optional, ForceNew) Maximum tokens per day allowed for this customer. Conflicts with `budget_id`.
* `budget_duration` - (Optional, ForceNew) Budget reset period (for example, `"1h"`, `"1d"`, or `"30d"`). Conflicts with `budget_id`.
* `model_max_budget` - (Optional, ForceNew) JSON object string of per-model max budget configuration. Conflicts with `budget_id`.
* `model_tpm_limit` - (Optional, ForceNew) JSON object string of per-model TPM limits. Conflicts with `budget_id`.
* `model_rpm_limit` - (Optional, ForceNew) JSON object string of per-model RPM limits. Conflicts with `budget_id`.

## Attribute Reference

In addition to the arguments above, the following attributes are exported:

* `id` - The customer's `user_id`.
* `spend` - Current spend in USD for this customer.
* `budget_id` - Server-assigned or attached budget ID for this customer.
* `budget_reset_at` - Datetime when the customer's budget resets.
* `object_permission_id` - Server-assigned identifier for the customer's object permissions.

## Import

Existing customers can be imported using their `user_id`:

```bash
terraform import litellm_customer.acme acme-prod-customer
```
