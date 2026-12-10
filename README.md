# Portfolio Builder + AWS Static Site Deployment

> This repo has two parts. **Start with the [Portfolio Builder skill](#portfolio-builder-skill-step-by-step-guide)** if you want a website for yourself or your business. The Go CLI further down is the optional, lower-level deployment tool.

## Portfolio Builder skill: step-by-step guide

Tell your AI agent about yourself or your business, pick a design, preview the site on your own computer, and publish it on **your own AWS account** (private S3 bucket + CloudFront, HTTPS). No coding needed.

### Before you start
| You need | Why |
|---|---|
| An AI coding agent: [Kiro](https://kiro.dev) or [Claude Code](https://claude.com/claude-code) | It runs the skill |
| An AWS account of your own | The site and its (small) bill live there |
| [AWS CLI v2](https://aws.amazon.com/cli/) logged in to that account | The agent uses it to deploy |
| [Node.js](https://nodejs.org) (includes `npx`) | Installs the skill; also runs the local preview (or use `python3`, preinstalled on macOS/Linux) |

### Step 1. Get an AWS account (skip if you have one)
1. Sign up at [aws.amazon.com](https://aws.amazon.com) (email + payment card).
2. Don't use the root login day to day. In the AWS console create an administrator user with **IAM Identity Center** (recommended) or an IAM user.

### Step 2. Install the AWS CLI and log in
1. Install AWS CLI v2 from the link above.
2. Log in: `aws configure sso` (Identity Center) or `aws configure` (IAM user). Type keys only in your own terminal, never in a chat with the agent.
3. Check it works: `aws sts get-caller-identity --profile <your-profile>` should print your account id.

### Step 3. Install the skill
One command, using the [`skills`](https://github.com/vercel-labs/skills) installer:
```bash
npx skills add youssefframy/aws-deploy-static-site --skill portfolio-builder -g
```
- `-g` installs it once for all your projects (one copy in `~/.agents/skills/`, linked into each agent's skills folder). Without it, the skill is installed into the current folder (`.kiro/skills/`, `.claude/skills/` and a `skills-lock.json`), which you probably don't want inside your website folder.
- `--skill portfolio-builder` installs only the skill, not the Go tool in this repo.
- Choose your agent with `-a kiro-cli` and/or `-a claude-code`. Add `-y` to skip the prompts.

Start a new agent session afterwards so it picks the skill up.

Later: `npx skills list -g` shows what's installed, `npx skills update` gets the latest version, `npx skills remove portfolio-builder` removes it.

<details>
<summary>Notes: Kiro custom agents, telemetry, installing without Node.js</summary>

- **Kiro custom agents:** Kiro's default agent loads installed skills automatically. A custom agent needs `"resources": ["skill://.kiro/skills/**/SKILL.md"]` in `.kiro/agents/<agent>.json`.
- **Telemetry:** the `skills` installer collects anonymous usage data. Opt out with `DISABLE_TELEMETRY=1`.
- **Manual install (no Node.js):**
  ```bash
  git clone https://github.com/youssefframy/aws-deploy-static-site.git
  cp -R aws-deploy-static-site/skills/portfolio-builder ~/.kiro/skills/     # Kiro
  cp -R aws-deploy-static-site/skills/portfolio-builder ~/.claude/skills/   # Claude Code
  ```
  Windows PowerShell: `Copy-Item -Recurse aws-deploy-static-site\skills\portfolio-builder $HOME\.kiro\skills\`
</details>

### Step 4. Ask for your site
Open your agent in an empty folder and say something like:
- *"Build me a portfolio site and deploy it."*
- *"I run a bakery in Alexandria, make me a website."*

### Step 5. Answer the interview
The agent asks a few questions at a time: personal brand or business, your name/brand and what you do, what visitors should do, your projects or services, proof (clients, results, reviews), contact details and socials. Have your photo, logo or CV file paths ready. It only uses what you tell it and never invents projects, numbers or testimonials.

### Step 6. Pick a style
The agent opens a gallery (`skills/portfolio-builder/assets/style-gallery.html`) and recommends two styles for you:

| Style | Feels like |
|---|---|
| neo-brutalism | loud, thick borders, hard shadows |
| swiss-editorial | calm grid, big type, white space |
| glass-dark | dark, glowing, frosted panels |
| retro-terminal | green-on-black command line |
| bento-grid | modular rounded tiles |
| warm-organic | soft serif, earthy, friendly |
| y2k-vaporwave | chrome, pastel-neon, playful |
| claymorphism | puffy 3D pastel shapes |
| zine-magazine | collage, cut-out type |

### Step 7. Preview on your computer
The agent builds the site into `portfolio-site/`, starts a local server and opens `http://localhost:8080` in your browser. Nothing is online yet and AWS is not touched. Ask for changes ("bigger headline", "try the zine style", "add my GitHub") and refresh until you like it, then say you approve.

### Step 8. Choose how to deploy
After you approve, the agent offers:
1. **Deploy it for me**: the agent runs the AWS commands with your profile.
2. **I'll do it myself**: it gives you the exact commands (your bucket name and region filled in) to run whenever you want.
3. **Not now**: the site stays in `portfolio-site/`.

### Step 9. Deploy (option 1)
The agent will:
1. Ask which **AWS profile** and **region** to use (default `us-east-1`) and suggest a unique **bucket name**.
2. Run read-only checks and show your **AWS account id**. Confirm it is your own account.
3. Tell you what it will create and wait for your **yes**: a private S3 bucket, a CloudFront distribution with HTTPS, and the access rule that lets only CloudFront read the bucket.
4. Run the commands one by one, stopping at the first error.
5. Give you the `https://xxxx.cloudfront.net` link and save `.portfolio-deploy.json` (so it knows your site later).

CloudFront takes **5-15 minutes** to go live; an "access denied" page at first is normal.

### Step 10. Update the site later
Open the same folder and ask *"update my portfolio, add this new project"*. The agent previews the change locally, then re-uploads the files and clears the CloudFront cache. It won't create a second site.

### Cost, safety and clean-up
- The bucket is private (public access blocked). Visitors only reach the site through CloudFront over HTTPS.
- You pay AWS directly. A small portfolio typically costs cents per month; set a budget alert in AWS Billing if you want a guardrail.
- Custom domain (`yourname.com`)? Ask the agent; it needs a free ACM certificate and a DNS record, and is a separate step from the first deploy.
- To remove everything, ask *"tear down my portfolio"*. The agent confirms the exact bucket and distribution before deleting anything.

### Troubleshooting
| Problem | Fix |
|---|---|
| Agent doesn't use the skill | Start a new session. Run `npx skills list` to confirm it's installed, or check that `~/.kiro/skills/portfolio-builder` (or `~/.claude/skills/portfolio-builder`) contains `SKILL.md`. Installed without `-g`? Then it only exists in the folder you ran the command in. |
| `npx: command not found` | Install Node.js from nodejs.org, or use the manual install in Step 3 |
| "Unable to locate credentials" / token expired | `aws sso login --profile <name>`, or re-run `aws configure` |
| "Bucket already exists" | Bucket names are global; let the agent pick a new suffix |
| Site shows "Access denied" right after deploy | Wait up to 15 minutes |
| Changes don't show after an update | Hard-refresh the browser (Cmd/Ctrl+Shift+R) |
| Preview port busy | The agent tries the next port (8081, 8082...) |

---

## Go CLI: AWS Static Site Deployment Tool

A powerful CLI tool that simplifies the deployment of static websites and Single Page Applications (SPAs) to AWS using S3 and CloudFront.

![Deploy SPA Demo](deploy-spa-demo.gif)

## Features

- 🚀 One-command deployment process
- 🔒 Secure by default with CloudFront Origin Access Control
- 📱 Support for both static websites and SPAs
- 💨 Optimal caching configuration
- 🌐 HTTPS enabled by default
- 🎯 Interactive CLI interface

## Quick Start

### Option 1: Pre-built Binary

1. Download the latest release for your platform (Operating System):

   - [Windows (64-bit)](https://github.com/youssefframy/aws-deploy-static-site/releases/latest/download/aws-deploy-win-x64.exe)
   - [macOS (64-bit)](https://github.com/youssefframy/aws-deploy-static-site/releases/latest/download/aws-deploy-macos-x64)
   - [Linux (64-bit)](https://github.com/youssefframy/aws-deploy-static-site/releases/latest/download/aws-deploy-linux-x64)

2. Configure AWS credentials using one of these methods:

   - AWS CLI: `aws configure`
   - Environment variables:
     ```bash
     export AWS_ACCESS_KEY_ID="your_access_key"
     export AWS_SECRET_ACCESS_KEY="your_secret_key"
     ```
   - IAM role (if running on AWS infrastructure)

3. Run the executable and follow the interactive prompts

### Option 2: Run Directly from Source

#### Prerequisites

- Go 1.24 or later
- AWS credentials configured
- Required AWS permissions:
  - S3: CreateBucket, PutObject, PutBucketPolicy
  - CloudFront: CreateDistribution, CreateOriginAccessControl
  - IAM: GetUser

#### Installation & Usage

1. Install Go (if not already installed):

   - Download from [golang.org/dl](https://golang.org/dl)
   - Verify installation: `go version`

2. Clone and run the project:

```bash
# Clone the repository
git clone https://github.com/youssefframy/aws-deploy-static-site.git
cd aws-deploy-static-site

# Install dependencies
go mod tidy
go mod download

# Run directly with Go
go run main.go
```

## Usage Guide

The tool provides an interactive CLI interface that will guide you through the deployment process:

1. Select deployment type:

   - Static Website (Basic)
   - Single Page Application (SPA)

2. Configure deployment settings:

   - AWS Profile (optional)
   - S3 Bucket Name
   - Website Files Location
   - CloudFront Distribution Description
   - AWS Region

3. Wait for deployment completion (typically 10-15 minutes for CloudFront propagation)

## Architecture

The deployment process:

1. Creates a private S3 bucket
2. Configures website hosting settings
3. Uploads your static files with optimal caching headers
4. Creates a CloudFront distribution with Origin Access Control
5. Configures security policies and routing rules

## Security Features

- ✅ Private S3 bucket with public access blocked
- ✅ CloudFront Origin Access Control (OAC)
- ✅ HTTPS-only access
- ✅ Secure IAM policies
- ✅ Custom error handling for SPAs

## Troubleshooting

Common issues and solutions:

1. **Access Denied**

   - Verify AWS credentials are configured correctly
   - Ensure IAM user has required permissions

2. **Bucket Creation Failed**

   - Check if bucket name is globally unique
   - Verify selected region supports all services

3. **Upload Issues**

   - Confirm website folder path is correct
   - Check file permissions

4. **CloudFront Errors**
   - Allow 10-15 minutes for distribution deployment
   - Verify domain name resolution

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

For bugs and feature requests, please [open an issue](https://github.com/youssefframy/aws-deploy-static-site/issues).
