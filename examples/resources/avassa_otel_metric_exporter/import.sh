#!/usr/bin/env bash
# Import an OpenTelemetry metric exporter.
# The import identifier is the tenant name and the exporter name separated by a slash.
terraform import avassa_otel_metric_exporter.example my-tenant/metrics
