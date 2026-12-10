# Site Skills

Two skills for [Kiro](https://kiro.dev) and [Claude Code](https://claude.com/claude-code): **build a portfolio or business website with an AI agent, then publish it on your own AWS account.**

![Demo: prompt, questions, 9 styles, local preview, publish to your own AWS](docs/demo.gif)

## Install

You need [Node.js](https://nodejs.org). Then run one command to install both skills:

```bash
npx skills add youssefframy/site-skills --skill portfolio-studio --skill aws-site-deploy -g
```

It asks which agents to install for. To skip the question, add `-a kiro-cli -a claude-code`. Then start a **new** agent session.

## Use it

Open your agent in an empty folder and say:

> *Build me a portfolio site.*  (or: *I run a bakery in Alexandria, make me a website.*)

1. **Answer a few questions** about you or your business. The agent only uses what you tell it; it never invents projects, numbers or reviews.
2. **Pick a style** from 9 designs (it shows a gallery and recommends two).
3. **Preview** the site in your browser at `http://localhost:8080`. Ask for changes until you like it.
4. **Say "put it online"** when you approve. The agent asks which AWS profile and region to use, shows you your AWS account id to confirm, and waits for your **yes** before creating anything. You get an `https://xxxx.cloudfront.net` link in 5-15 minutes.
5. **Update later** by asking for a change in the same folder. The agent re-uploads and refreshes the site; it never creates a second one.

Publishing needs an AWS account (see below). Building and previewing do not.

## The two skills

| Skill | What it does |
|---|---|
| **`portfolio-studio`** | Interview, 9 design styles, builds a static site, previews it locally. Hands off to `aws-site-deploy` when you want it online. |
| **`aws-site-deploy`** | Publishes **any** static folder (plain HTML, or a built React/Vue app in `dist/`) to your AWS account with a private S3 bucket and CloudFront over HTTPS. Also redeploys, and tears the site down when you ask. |

Install just one if you like. Use `aws-site-deploy` on its own with, for example, *"deploy the site in ./dist to AWS"*.

**Styles:** neo-brutalism, swiss-editorial, glass-dark, retro-terminal, bento-grid, warm-organic, y2k-vaporwave, claymorphism, zine-magazine.

## Set up AWS (only to publish)

<details>
<summary>Do this once</summary>

1. Create an account at [aws.amazon.com](https://aws.amazon.com) (email and payment card). Skip if you have one.
2. In the AWS console, create an administrator user with **IAM Identity Center** (recommended) or an IAM user. Don't use the root login day to day.
3. Install [AWS CLI v2](https://aws.amazon.com/cli/) and log in: `aws configure sso` (Identity Center) or `aws configure` (IAM user). Type keys only in your own terminal, never in the chat.
4. Check it works: `aws sts get-caller-identity --profile <your-profile>` prints your account id.

</details>

**Cost and safety:** the site lives in *your* account and you pay AWS directly, usually cents per month for a small site (set a budget alert in AWS Billing if you want a guardrail). The bucket is private; visitors reach the site only through CloudFront over HTTPS. For a custom domain (`yourname.com`) or to remove everything ("tear down my site"), just ask the agent; it confirms the exact resources before deleting anything.

## Manage the skills

```bash
npx skills list -g                 # what's installed
npx skills update -g               # get the latest versions
npx skills remove portfolio-studio -g   # remove one
```

Installed the old combined `portfolio-builder` skill? Run `npx skills remove portfolio-builder -g`, then install the two above.

## Troubleshooting

| Problem | Fix |
|---|---|
| The agent doesn't use the skill | Start a new session. Run `npx skills list -g` to confirm it's installed. Installed without `-g`? Then it exists only in the folder you ran the command in. |
| `npx: command not found` | Install Node.js from nodejs.org, or use the manual install below |
| "Unable to locate credentials" or an expired token | `aws sso login --profile <name>`, or re-run `aws configure` |
| "Bucket already exists" | Bucket names are global; let the agent pick a new suffix |
| "Access denied" right after publishing | CloudFront is still starting; wait up to 15 minutes |
| Changes don't show after an update | Hard-refresh the browser (Cmd/Ctrl+Shift+R) |
| Preview port is busy | The agent tries the next port (8081, 8082, ...) |

<details>
<summary>More: manual install, Kiro custom agents, telemetry</summary>

- **Manual install (no Node.js):**
  ```bash
  git clone https://github.com/youssefframy/site-skills.git
  cp -R site-skills/skills/portfolio-studio site-skills/skills/aws-site-deploy ~/.kiro/skills/     # Kiro
  cp -R site-skills/skills/portfolio-studio site-skills/skills/aws-site-deploy ~/.claude/skills/   # Claude Code
  ```
  Windows PowerShell: `Copy-Item -Recurse site-skills\skills\portfolio-studio,site-skills\skills\aws-site-deploy $HOME\.kiro\skills\`
- **Kiro custom agents:** Kiro's default agent loads installed skills automatically. A custom agent needs `"resources": ["skill://.kiro/skills/**/SKILL.md"]` in `.kiro/agents/<agent>.json`.
- **Telemetry:** the `skills` installer collects anonymous usage data. Opt out with `DISABLE_TELEMETRY=1`.
</details>

## Also in this repo

The original interactive [Go CLI](docs/go-cli.md) for deploying a static site to S3 + CloudFront by hand. The skills don't need it.

## Contributing and support

Pull requests are welcome. For bugs and feature requests, [open an issue](https://github.com/youssefframy/site-skills/issues).

## License

MIT
