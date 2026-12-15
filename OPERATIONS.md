# Operational Infrastructure Decisions

This document records the current infrastructure choices for CekAman and the conditions that would justify changing them. The goal is to keep the deployed system understandable while its workload and operating needs are still small.

## Current deployment

| Concern | Current choice | Responsibility |
| --- | --- | --- |
| Web app and Go API | Vercel | Serve the frontend and API deployments. |
| Primary data | Supabase PostgreSQL | Source of truth for entities, reports, users, and disputes. |
| Cache, rate limits, and sessions | Upstash Redis | Temporary state only; PostgreSQL remains authoritative. |
| User sign-in | Google OAuth 2.0 | Identity provider; CekAman stores application roles and sessions. |
| Dispute abuse protection | Google reCAPTCHA v2 | Verify submissions before the API accepts them. |

Keep provider credentials in the corresponding Vercel project's environment variables. Never commit credentials or copy their values into documentation. Use separate production and non-production configuration where practical.

## Deferred components

### Keycloak: defer

Google OAuth is sufficient for the current sign-in flow. Keycloak would add another service to deploy, secure, upgrade, and back up without solving a current requirement.

Revisit Keycloak or another identity platform if CekAman needs multiple identity providers, organization-managed single sign-on, centralized user provisioning, or a shared identity service for several applications. Adding it would require a migration plan for existing accounts and sessions.

### Grafana: defer

Use Vercel deployment/runtime logs and the managed database and Redis dashboards for current operational checks. The API exposes `/healthz` for process liveness and `/readyz` for database and Redis readiness.

Add Grafana when the team needs persistent dashboards, alerting, or cross-service correlation that the provider dashboards do not cover. Grafana is a visualization and alerting layer; first choose and configure the metrics and log sources it will query. Avoid operating a self-hosted Grafana instance until someone owns its upgrades, access control, storage, and alerts.

### Kubernetes: defer

The current application is a web app and one Go API backed by managed PostgreSQL and Redis. Kubernetes would add cluster, networking, deployment, and on-call work without a present need for those controls.

Reassess Kubernetes if the system grows into multiple independently scaled services or workers, needs custom scheduling or networking, or requires deployment controls the current platform cannot provide. Compare that operational cost with simpler container hosting before migrating.

## Review checklist

Revisit these decisions when a concrete requirement appears:

- A customer or organization requires SSO, managed identities, or another identity provider.
- Production needs actionable alerts, retained metrics, or logs correlated across services.
- Workload scale or deployment constraints require independent services, workers, or container orchestration.
- The current managed service limits, availability, data retention, or cost no longer fit the product.

Until then, keep the architecture as a modular monolith and review `/healthz`, `/readyz`, and provider logs when diagnosing an outage.
