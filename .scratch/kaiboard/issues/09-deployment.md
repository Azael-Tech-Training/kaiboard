# Ticket: Deployment Strategy

## Type: grilling

## Status: resolved

## Blocked by: 08

## Question

What is the deployment strategy for Kaiboard? We've decided on Docker + Railway or Fly.io. Now we need to decide:

- Which platform: Railway vs Fly.io?
- How to handle environment variables and secrets?
- How to set up the PostgreSQL database (managed service vs self-hosted)?
- What does the CI/CD pipeline look like (GitHub Actions)?
- How to handle deployments (auto-deploy on push? manual?)
- What about staging vs production environments?

## Answer

**Platform:**
- Railway (simple, Git-based deploys, managed PostgreSQL)

**Environment variables:**
- .env files for local development
- Railway's UI for production

**PostgreSQL:**
- Railway's managed PostgreSQL (integrated, no separate setup)

**CI/CD:**
- GitHub Actions for linting, testing, building
- Railway for auto-deploy on push

**Deployments:**
- Auto-deploy on push to main
- Preview deploys on PRs

**Environments:**
- Production only + preview deploys (no staging needed)