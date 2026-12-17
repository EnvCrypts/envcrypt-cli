# CI/CD and Service Roles

EnvCrypt uses **Service Roles** to securely inject secrets into CI/CD pipelines (such as GitHub Actions) using dedicated machine identities and OIDC (OpenID Connect).

This allows your CI/CD runner to authenticate without needing a long-lived user password, relying instead on short-lived OIDC tokens and a specific service role private key.

## Concept

A Service Role represents a machine identity (e.g., your GitHub Actions workflow). To allow a pipeline to pull secrets:
1. You create a Service Role bound to a repository and branch (the "Principal").
2. You grant this Service Role access to a specific Project and Environment.
3. In your CI/CD pipeline, the runner authenticates using its GitHub OIDC token and the Service Role's private key.

## Step 1: Create a Service Role

As an admin, create a service role for your repository.

```bash
envcrypt service-role create \
  --repo acme/billing-backend \
  --branch main \
  --name sp-billing-backend
```
*Note: Make sure to save the output private key! It is only shown once.*

If you leave out `--repo` or `--branch`, the CLI suggests the ones from your current Git context.

The service role is identified by its **principal**, which matches the subject of the GitHub OIDC token: `repo:acme/billing-backend:ref:refs/heads/main`.

## Step 2: Grant Access

Grant the new service role access to the project and environment it needs to pull. A service role can access one environment, so create one per branch you deploy from. Only the person who created a service role can grant it.

```bash
envcrypt service-role grant \
  --service-role repo:acme/billing-backend:ref:refs/heads/main \
  --project billing-service \
  --env prod
```

## Step 3: Setup CI/CD (GitHub Actions Example)

Add the Service Role Private Key you saved in Step 1 as a GitHub Repository Secret (e.g., `ENVCRYPT_SERVICE_ROLE_PRIVATE_KEY`).
Your CI pipeline will use the `envcrypt ci login` command to authenticate and pull secrets.

Here is an example workflow incorporating the steps:

```yaml
name: Deploy
on:
  push:
    branches: [ "main" ]

jobs:
  deploy:
    runs-on: ubuntu-latest
    permissions:
      id-token: write # Required for OIDC token fetching
      contents: read
    
    steps:
      - name: Checkout
        uses: actions/checkout@v4

      - name: Install EnvCrypt CLI
        run: |
          curl -fsSL https://envcrypt.vijayvenkatj.in/install.sh | bash

      - name: Get GitHub OIDC Token
        id: oidc
        uses: actions/github-script@v7
        with:
          script: |
            const token = await core.getIDToken('envcrypts/envcrypt')
            core.setOutput('token', token)

      - name: Pull Environment Variables
        env:
          ENVCRYPT_SERVICE_ROLE_PRIVATE_KEY: ${{ secrets.ENVCRYPT_SERVICE_ROLE_PRIVATE_KEY }}
          OIDC_TOKEN: ${{ steps.oidc.outputs.token }}
        run: |
          envcrypt ci login \
            --oidc-token "$OIDC_TOKEN" \
            --env prod \
            --output .env

      - name: Build and Deploy (Using Secrets)
        run: |
          # The secrets are automatically injected into $GITHUB_ENV and available to subsequent steps!
          # You can also use the generated .env file directly if needed.
          make deploy
```

> **Note**: The `envcrypt ci login` command specifically requires the `--oidc-token` and `--env` flags, and expects the `ENVCRYPT_SERVICE_ROLE_PRIVATE_KEY` environment variable to be set in the runner's context. If you host your own server, also set `ENVCRYPT_API_BASE_URL`.
