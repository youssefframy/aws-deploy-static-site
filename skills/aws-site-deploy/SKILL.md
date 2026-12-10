---
name: aws-site-deploy
description: Publishes a static website folder (plain HTML/CSS/JS, or built single-page-app output such as dist/ or build/) to the user's own AWS account using a private S3 bucket and CloudFront with HTTPS, by running the AWS CLI itself, and can later redeploy changes, set up the account, or tear the site down. Use this skill whenever the user wants to deploy, host, publish, put online, or "ship" a static site, portfolio or landing page on AWS, S3 or CloudFront, wants to update a site they deployed before, or asks how to host a website on AWS cheaply - even if they never mention S3 or CloudFront.
---

# AWS Site Deploy

Put a folder of static files on the internet, in the **user's own AWS account**, with a private S3 bucket behind CloudFront (HTTPS, free `*.cloudfront.net` address). You run the AWS CLI commands yourself from `references/aws-cli-runbook.md`; there is nothing to install except the AWS CLI.

## Principles

- **Their account, their bill.** Never use a profile or credentials that are not the user's. The account that receives the site also receives the (usually cents-per-month) bill, so the user must recognise the account id before anything is created.
- **Consent before cost.** Read-only checks are free to run any time. Creating resources needs an explicit yes after you list what will be created.
- **Stop on error.** Run commands one at a time. If one fails, stop, say what already exists, and let the user decide. The runbook never deletes anything without being asked.
- **Credentials stay in their terminal.** Never ask the user to paste access keys or passwords into chat, and never write them into files.

## Workflow

### 1. Find the site
Ask which folder to publish if it is not obvious. It must contain `index.html` at its root. If it is a source project (it has `package.json` and no ready `index.html`), find the build output (`dist/`, `build/`, `out/`), and offer to run their build command first; do not run builds without their OK. Ask whether it uses client-side routing (a single-page app); that changes the error handling in the CloudFront config.

### 2. Choose how to deploy
Say in two sentences that the site will live in their own AWS account and that cost is theirs, then offer:
1. **Deploy it for me:** you run the runbook with their AWS profile (steps 3-5).
2. **I'll run it myself:** give them the runbook commands with their bucket, region and folder filled in (offer to save them as `DEPLOY.md`), so they can run them whenever they want.
3. **Not now.**

### 3. Account and profile
Read the "Your own AWS account" section of the runbook if they have no AWS account or no logged-in CLI, and walk them through it. Otherwise ask for their **AWS profile** (show `aws configure list-profiles`) and **region** (default `us-east-1`). Never assume either.

### 4. Preflight, then consent
Run the read-only preflight (runbook section 1). It prints the AWS account id: ask the user to confirm it is their own. Then say exactly what will be created (a private S3 bucket, a CloudFront distribution with HTTPS, an origin access control, a bucket policy) and get a yes. Suggest a bucket name: `<site-slug>-<4 random lowercase chars>`.

### 5. Deploy
Run runbook section 2 in order. Save `./.aws-site-deploy.json` (outside the site folder, so it is never uploaded) and give them the `https://....cloudfront.net` URL. CloudFront takes 5-15 minutes to go live, so "access denied" at first is normal.

### 6. Later requests
- **Update a deployed site:** if `./.aws-site-deploy.json` exists, never run the create steps again, because that would make a second bucket and distribution. Use runbook section 3 (re-upload, then invalidate the cache).
- **Custom domain:** a separate task; the runbook has the outline.
- **Tear down:** only when asked, after confirming the exact bucket and distribution; follow the runbook's teardown section.

## Notes
- If the AWS CLI is missing or not logged in, walk them through installing it and `aws configure` or `aws configure sso`.
- If a command fails, use the troubleshooting table in the runbook and tell the user plainly what happened. Do not silently switch to a different method.
- This skill only publishes files that already exist. To design and write a portfolio or business site first, the companion skill is **portfolio-studio**.
