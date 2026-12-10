# Go CLI: AWS Static Site Deployment Tool (optional)

> The two skills in this repo (`portfolio-studio`, `aws-site-deploy`) do **not** need this tool; the agent runs the AWS CLI directly. This is the original interactive command-line tool, kept for people who prefer to deploy by hand.

An interactive CLI that deploys a static website or a single-page app to AWS using S3 and CloudFront.

![Deploy SPA Demo](../deploy-spa-demo.gif)

## Features

- One-command deployment process
- Secure by default: private S3 bucket and CloudFront Origin Access Control
- Static websites and SPAs
- HTTPS enabled by default, caching headers set for you

## Run it

Needs Go 1.24 or later and AWS credentials (`aws configure`), with permissions for S3 (`CreateBucket`, `PutObject`, `PutBucketPolicy`), CloudFront (`CreateDistribution`, `CreateOriginAccessControl`) and IAM (`GetUser`).

```bash
git clone https://github.com/youssefframy/site-skills.git
cd site-skills
go mod download
go run main.go
```

The tool asks for the deployment type (static website or SPA), AWS profile, bucket name, website folder, CloudFront description and region. CloudFront takes 10-15 minutes to finish propagating.

## Non-interactive usage (flags)

Pass flags to skip the prompts (useful for scripts, CI and AI agents). With no flags the interactive prompts run as before.

```bash
# validate inputs only, no AWS calls
./aws-deploy --dry-run --bucket my-site-1a2b --path ./site --profile myprofile --region us-east-1

# deploy, then print one machine-readable line: DEPLOY_RESULT {"bucket":..,"distributionId":..,"url":..,"region":..}
./aws-deploy --yes --json --type static --bucket my-site-1a2b --path ./site --profile myprofile --region us-east-1

# push changes to an existing site: re-upload + CloudFront invalidation
./aws-deploy --redeploy --distribution-id E123ABC456 --bucket my-site-1a2b --path ./site --profile myprofile --region us-east-1
```

| Flag | Meaning | Default |
|---|---|---|
| `--type` | `static` or `spa` | `static` |
| `--profile` | AWS shared-config profile | `default` |
| `--bucket` | S3 bucket name (required) | |
| `--path` | folder with the website files (required, needs `index.html`) | |
| `--region` | AWS region | `us-east-1` |
| `--description` | CloudFront distribution description | `Distribution for <bucket>` |
| `--dry-run` | validate and print the plan, no AWS calls | |
| `--json` | print the `DEPLOY_RESULT` line on success | |
| `--redeploy` + `--distribution-id` | update an existing site | |

HTML files are uploaded with `Cache-Control: no-cache` so updates show immediately; other assets are cached for a year. Redeploys also invalidate `/*`. Extra permission for redeploys: `cloudfront:CreateInvalidation`.

macOS builds: `GOOS=darwin GOARCH=arm64 go build -o bin/aws-deploy-macos-arm64 .` (use `amd64` for Intel).

## What it does

1. Creates a private S3 bucket with public access blocked
2. Uploads your files with the right content types and caching headers
3. Creates a CloudFront distribution with Origin Access Control (plus custom error pages for SPAs)
4. Attaches a bucket policy so only that distribution can read the bucket

## Troubleshooting

| Problem | Fix |
|---|---|
| Access Denied | Check your AWS credentials and that the user has the permissions above |
| Bucket creation failed | Bucket names are global: pick a unique one, and check the region |
| Upload issues | Check the website folder path and file permissions |
| CloudFront errors | Wait 10-15 minutes for the distribution to deploy |
