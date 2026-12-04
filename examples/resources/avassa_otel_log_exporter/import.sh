#!/usr/bin/env bash
# Import an OpenTelemetry log exporter.
# The import identifier is the tenant name and the exporter name separated by a slash.
terraform import avassa_otel_log_exporter.example my-tenant/container-logs
