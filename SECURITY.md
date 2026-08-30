# Security

## Reporting

Report a vulnerability through GitHub's private advisory form on this repository. Do not open a public issue. Expect a first reply within a week.

## What this repository does about security

- Every dependency is scanned weekly by Dependabot, and Go dependencies are checked against the vulnerability database on every push.
- Every commit is scanned for secrets, and the Kubernetes and Terraform under `deploy/` is scanned for misconfiguration.
- Containers run as a non root user, with a read only root filesystem and every capability dropped.
- The gateway and the scorer refuse any request without a known API key, and keys are compared in constant time.
- Terraform refuses to open administrative access to the whole internet.

## What it deliberately does not do

The API keys are a shared secret, not per device identity. A real fleet needs a certificate per device so one stolen key does not let an attacker write as any vehicle. That belongs in the platform before real vehicles connect to it, and it is not built here.
