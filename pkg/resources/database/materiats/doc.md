Manage a [Materia TS](https://www.clever.cloud/developers/doc/addons/materia-ts/) add-on, time series stored on Warp 10.

Materia TS is in preview: its API may still change before it becomes generally available, and the add-on may not be enabled on every account.

The add-on comes with a read and a write token the platform manages and renews (`read_token`, `write_token`). Each `token` block creates one more, with its own kind, label filters and expiration.

The quotas, `max_active_series` and `max_points_per_day`, are checked at plan time against the bounds the API publishes. Only the owner of a personal space, or an `ADMIN` or `MANAGER` of the organisation, can change them.

## Example

```terraform
resource "clevercloud_materia_timeseries" "metrics" {
  name               = "metrics"
  max_active_series  = 50000
  max_points_per_day = 864000

  token {
    name   = "grafana"
    kind   = "READ"
    labels = { env = "prod" }
  }

  token {
    name        = "collector"
    kind        = "WRITE"
    description = "OpenTelemetry collector of the prod cluster"
    labels      = { env = "prod" }
    tags        = ["otel"]
    expires_at  = "2027-06-30T00:00:00Z"
  }
}
```

## Import

Import this resource with its real ID (`ts_xxx`), the value of its `id` attribute. The add-on ID (`addon_xxx`) is refused. The tokens already on the add-on are not imported: the `token` blocks of the configuration are created on the next apply.
