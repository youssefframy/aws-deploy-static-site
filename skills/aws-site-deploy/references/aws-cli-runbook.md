# AWS CLI runbook: private S3 + CloudFront

You (the agent) run these commands yourself in the user's shell. There is no extra tool to install: only the AWS CLI v2 (`aws`). The result is the same private-S3 + CloudFront-with-HTTPS setup as a production static site: the bucket is never public, and only the CloudFront distribution can read it.

Commands are bash. On Windows PowerShell, set variables with `$B="..."` instead of `B=...` and write JSON files with the file tool rather than heredocs.

Run one command at a time, check it succeeded before the next, and on any error stop and report what was already created. Do not delete or retry-with-a-new-name silently.

## Your own AWS account
The site is deployed into the user's own AWS account, and that account is billed. Never use credentials or a profile that is not theirs. For a company site, use the company's account only with the account owner's approval.

If they have no account or no CLI login yet, walk them through it (never ask them to paste keys or passwords in chat):
1. Create an account at https://aws.amazon.com (requires an email and a payment card).
2. Do not use the root login for daily work. In the console create an administrator user with IAM Identity Center (recommended) or an IAM user with the permissions listed below.
3. Install AWS CLI v2 (https://aws.amazon.com/cli) and log in: `aws configure sso` for Identity Center, or `aws configure` for an IAM user's access key (typed in their own terminal).
4. Check: `aws sts get-caller-identity --profile <name>` prints their account id.

## 0. Inputs (ask the user, never assume)
- `PROFILE`: show `aws configure list-profiles`. Use whatever they choose.
- `REGION`: default `us-east-1`.
- `BUCKET`: suggest `<site-slug>-<4 random lowercase chars>` (3-63 chars, lowercase letters/digits/hyphens, globally unique).
- `SITE`: the folder to publish. It must contain `index.html` at its root (for a framework project that is the build output, such as `dist/`, `build/` or `out/`).
- `SPA`: `true` if the site uses client-side routing (React/Vue/Angular router, deep links like `/about` that have no file), else `false` (plain HTML pages).

```bash
PROFILE=...; REGION=us-east-1; BUCKET=...; SITE=./site; SPA=false
```
Every `aws` command below carries `--profile "$PROFILE" --region "$REGION"`.

## 1. Preflight (read-only, safe to run before consent)
```bash
aws --version                                   # not found: help install AWS CLI v2 (https://aws.amazon.com/cli), then `aws configure` or `aws configure sso`
test -f "$SITE/index.html" && echo ok           # must exist at the root of the site folder
ACCOUNT=$(aws sts get-caller-identity --profile "$PROFILE" --query Account --output text)   # expired SSO: `aws sso login --profile "$PROFILE"`
aws s3api head-bucket --bucket "$BUCKET" --profile "$PROFILE" 2>&1 | head -1
```
`head-bucket` reading: **404 Not Found** = name is free (good). **403 Forbidden** = taken by someone else, pick another. Success with no output = you already own it (stop and ask; probably a previous attempt).
Show the user the account id and ask them to confirm it is their own account (it will own the site and the bill). If they do not recognise it, stop.

## 2. Create (needs the user's explicit yes first)
Before asking, say what will be created: a private S3 bucket, a CloudFront origin access control, and a CloudFront distribution (HTTPS, free default `*.cloudfront.net` domain). Cost for a small site is typically cents a month or free tier.

**2.1 Private bucket**
```bash
# us-east-1:
aws s3api create-bucket --bucket "$BUCKET" --region us-east-1 --profile "$PROFILE"
# any other region (this flag is required there and rejected in us-east-1):
aws s3api create-bucket --bucket "$BUCKET" --region "$REGION" --profile "$PROFILE" \
  --create-bucket-configuration LocationConstraint="$REGION"

aws s3api put-public-access-block --bucket "$BUCKET" --profile "$PROFILE" \
  --public-access-block-configuration BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true
```

**2.2 Upload** (assets cached a year, HTML always revalidated so edits show up)
```bash
aws s3 sync "$SITE" "s3://$BUCKET" --profile "$PROFILE" --region "$REGION" \
  --exclude "*.html" --cache-control "public, max-age=31536000"
aws s3 sync "$SITE" "s3://$BUCKET" --profile "$PROFILE" --region "$REGION" \
  --exclude "*" --include "*.html" --cache-control "no-cache"
```
Content types are set automatically from file extensions.

**2.3 Origin access control**
```bash
OAC_ID=$(aws cloudfront create-origin-access-control --profile "$PROFILE" \
  --origin-access-control-config "Name=$BUCKET-oac,SigningProtocol=sigv4,SigningBehavior=always,OriginAccessControlOriginType=s3" \
  --query OriginAccessControl.Id --output text)
```

**2.4 Distribution.** Write this to a temp file (fill in the four ALL-CAPS values, `CallerReference` any unique string such as a timestamp), then create it. `658327ea-...` is AWS's managed "CachingOptimized" policy.
```json
{
  "CallerReference": "CALLER_REF",
  "Comment": "Static site: BUCKET",
  "Enabled": true,
  "IsIPV6Enabled": true,
  "DefaultRootObject": "index.html",
  "Origins": { "Quantity": 1, "Items": [ {
    "Id": "S3Origin",
    "DomainName": "BUCKET.s3.REGION.amazonaws.com",
    "OriginAccessControlId": "OAC_ID",
    "S3OriginConfig": { "OriginAccessIdentity": "" } } ] },
  "DefaultCacheBehavior": {
    "TargetOriginId": "S3Origin",
    "ViewerProtocolPolicy": "redirect-to-https",
    "Compress": true,
    "CachePolicyId": "658327ea-f89d-4fab-a63d-7e88639e58f6",
    "AllowedMethods": { "Quantity": 2, "Items": ["GET", "HEAD"] } },
  "CustomErrorResponses": { "Quantity": 1, "Items": [ {
    "ErrorCode": 403, "ResponseCode": "404", "ResponsePagePath": "/404.html", "ErrorCachingMinTTL": 60 } ] }
}
```
Drop the `CustomErrorResponses` block unless the site has a `404.html`. (S3 returns 403 for missing keys when the bucket is private; this maps it to a proper 404 page.)
**Single-page app (`SPA=true`):** instead replace `CustomErrorResponses` with this, so any deep link serves the app and the router takes over:
```json
"CustomErrorResponses": { "Quantity": 2, "Items": [
  { "ErrorCode": 403, "ResponseCode": "200", "ResponsePagePath": "/index.html", "ErrorCachingMinTTL": 15 },
  { "ErrorCode": 404, "ResponseCode": "200", "ResponsePagePath": "/index.html", "ErrorCachingMinTTL": 15 } ] }
```
```bash
read DIST_ID DIST_DOMAIN < <(aws cloudfront create-distribution --profile "$PROFILE" \
  --distribution-config file://dist.json --query 'Distribution.[Id,DomainName]' --output text)
```

**2.5 Let only this distribution read the bucket.** Temp file `policy.json`, with `BUCKET`, `ACCOUNT`, `DIST_ID` filled in:
```json
{ "Version": "2012-10-17", "Statement": [ {
  "Sid": "AllowCloudFrontRead",
  "Effect": "Allow",
  "Principal": { "Service": "cloudfront.amazonaws.com" },
  "Action": "s3:GetObject",
  "Resource": "arn:aws:s3:::BUCKET/*",
  "Condition": { "StringEquals": { "AWS:SourceArn": "arn:aws:cloudfront::ACCOUNT:distribution/DIST_ID" } } } ] }
```
```bash
aws s3api put-bucket-policy --bucket "$BUCKET" --policy file://policy.json --profile "$PROFILE"
```
Delete the temp files afterwards.

**2.6 Save state** next to (not inside) the site folder, so it is never uploaded: write `./.aws-site-deploy.json`
```json
{ "profile": "...", "region": "...", "bucket": "...", "accountId": "...", "distributionId": "...", "siteFolder": "./site", "spa": false, "url": "https://DIST_DOMAIN" }
```
Give the user `https://<DIST_DOMAIN>`. Propagation takes 5-15 minutes, so a 403/"Access denied" at first is normal. Optionally wait: `aws cloudfront wait distribution-deployed --id "$DIST_ID" --profile "$PROFILE"` (blocks up to ~15 min; offer rather than force).

## 3. Update an existing site (redeploy)
If `./.aws-site-deploy.json` exists, never run section 2 again (it would create a second bucket and distribution). Load the values from it, run the two `sync` commands from 2.2 (add `--delete` to remove files the user deleted), then:
```bash
aws cloudfront create-invalidation --distribution-id "$DIST_ID" --paths "/*" --profile "$PROFILE"
```
Changes are visible within a minute or two.

## Permissions the profile needs
S3: `CreateBucket`, `PutBucketPublicAccessBlock`, `PutObject`, `ListBucket`, `DeleteObject` (only with `--delete`), `PutBucketPolicy`. CloudFront: `CreateDistribution`, `CreateOriginAccessControl`, `CreateInvalidation`, `GetDistribution`. A typical developer/admin profile already has these.

## Troubleshooting
| Symptom | Cause / fix |
|---|---|
| `Unable to locate credentials` / token expired | `aws configure list-profiles`; `aws sso login --profile P` |
| `BucketAlreadyExists` | Name taken globally. New suffix. |
| `BucketAlreadyOwnedByYou` | A previous attempt created it. Ask the user whether to continue from step 2.2. |
| `IllegalLocationConstraintException` | Wrong create-bucket form for the region (see 2.1). |
| `AccessDenied` on any call | Profile lacks a permission above. |
| Site shows `AccessDenied` XML | Policy (2.5) missing or has the wrong distribution id/account; or propagation still running. |
| Old content after an edit | Run the invalidation in section 3 and hard-refresh. |
| Half-finished deploy | Report which of 2.1-2.5 succeeded and let the user decide. Do not clean up without asking. |

## Custom domain (separate task, not automated here)
Request an ACM certificate in `us-east-1`, add the domain as an alternate domain name (CNAME) plus that certificate on the distribution, then point DNS (Route 53 alias or CNAME) at the CloudFront domain. Offer to walk through it.

## Tear down (only if the user asks; irreversible)
Confirm the exact bucket and distribution first. Order: disable the distribution (`aws cloudfront get-distribution-config` -> set `Enabled=false` -> `update-distribution --if-match <ETag>`), wait until deployed, `delete-distribution --if-match`, delete the origin access control, `aws s3 rm s3://BUCKET --recursive`, `aws s3api delete-bucket`.
