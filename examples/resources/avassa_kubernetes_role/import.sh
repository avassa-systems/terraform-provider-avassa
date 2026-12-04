#!/usr/bin/env bash
# Import a Kubernetes role.
# The import identifier is the kubernetes mount name and the role name separated by a slash.
terraform import avassa_kubernetes_role.example my-kubernetes/my-role
