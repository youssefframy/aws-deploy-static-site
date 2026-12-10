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
