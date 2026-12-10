# Site Skills

A growing collection of **agent skills** that work with any coding agent or AI harness that supports the open [Agent Skills](https://github.com/vercel-labs/skills) format (a folder with a `SKILL.md`): Claude Code, Kiro and many more. Practical, tested workflows that teach your agent how to do a job properly, with best practices built in. Install only the ones you need.

![Demo: prompt, questions, 9 styles, local preview, publish to your own AWS](docs/demo.gif)

![Demo: prompt, questions, 9 styles, local preview, publish to your own AWS](docs/demo.gif)

## Install

You need [Node.js](https://nodejs.org). Then:

```bash
# see what's available
npx skills add youssefframy/site-skills --list

# install one or more skills
npx skills add youssefframy/site-skills --skill portfolio-studio --skill aws-site-deploy -g

# or install everything
npx skills add youssefframy/site-skills --skill '*' -g
```

The installer detects your agents and asks which to install for. To choose yourself, add `-a <agent>` (for example `-a claude-code -a kiro-cli`), or `-a '*'` for every supported agent. [Full list of supported agents](https://github.com/vercel-labs/skills#supported-agents). Then start a **new** agent session and just ask for what you want; the agent picks the right skill.

## Skills

| Skill | What it does | Try saying |
|---|---|---|
| **[`portfolio-studio`](skills/portfolio-studio)** | Interviews you, offers 9 design styles, builds a static portfolio or business site, previews it locally. | *"Build me a portfolio site."* |
| **[`aws-site-deploy`](skills/aws-site-deploy)** | Publishes any static site to **your own AWS account** (private S3 bucket + CloudFront over HTTPS). Also redeploys, sets up the account, and tears down. | *"Deploy the site in ./dist to AWS."* |

More skills will be added here over time. Each one is independent: install, update and remove them separately.

### Featured workflow: from idea to live site

1. **Answer a few questions** about you or your business (nothing is invented).
2. **Pick a style** from 9 designs: neo-brutalism, swiss-editorial, glass-dark, retro-terminal, bento-grid, warm-organic, y2k-vaporwave, claymorphism, zine-magazine.
3. **Preview** at `http://localhost:8080` and ask for changes.
4. **Say "put it online."** The agent asks for your AWS profile and region, shows your AWS account id, and waits for your **yes** before creating anything. You get an `https://xxxx.cloudfront.net` link in 5-15 minutes.
5. **Update later** in the same folder: it re-uploads and refreshes, never creating a second site.

Publishing needs an AWS account; building and previewing do not.

<details>
<summary>Set up AWS (once, only to publish)</summary>

1. Create an account at [aws.amazon.com](https://aws.amazon.com) (email and payment card), if you don't have one.
2. In the AWS console, create an administrator user with **IAM Identity Center** (recommended) or an IAM user. Don't use the root login day to day.
3. Install [AWS CLI v2](https://aws.amazon.com/cli/) and log in: `aws configure sso` or `aws configure`. Type keys only in your own terminal, never in the chat.
4. Check it works: `aws sts get-caller-identity --profile <your-profile>` prints your account id.

The site lives in *your* account and you pay AWS directly, usually cents per month for a small site. The bucket is private; visitors reach it only through CloudFront over HTTPS.
</details>

## How the skills are built

Every skill follows the same practices, so you can trust them and copy the pattern:

- **Ask before acting.** Anything that creates, changes or deletes real resources shows the exact plan and waits for an explicit yes.
- **Your account, your data.** Nothing is hosted by us; skills never assume a profile, account or region.
- **Real content only.** No invented facts, links, numbers or reviews.
- **Short instructions, details on demand.** `SKILL.md` stays small; long material lives in `references/` and `assets/`.
- **Tested.** Each skill ships `evals/` with prompts and graders that check behavior, not just output.

## Add a skill

Skills live in `skills/<name>/`:

```
skills/<name>/
  SKILL.md        # frontmatter: name + description (say when to use it), then the steps
  references/     # optional: longer docs the agent reads when needed
  assets/         # optional: templates, files used in the output
  evals/          # optional but expected: test prompts and graders
```

Put the trigger conditions in the `description` (the agent decides from it), keep `SKILL.md` focused, add an eval, then open a pull request.

## Manage the skills

```bash
npx skills list -g                    # what's installed
npx skills update -g                  # get the latest versions
npx skills remove portfolio-studio -g # remove one
```

Installed the old combined `portfolio-builder` skill? Run `npx skills remove portfolio-builder -g`, then install the skills above.

## Troubleshooting

| Problem | Fix |
|---|---|
| The agent doesn't use a skill | Start a new session. Run `npx skills list -g` to confirm it's installed. Installed without `-g`? Then it exists only in the folder you ran the command in. |
| `npx: command not found` | Install Node.js from nodejs.org, or use the manual install below |
| "Unable to locate credentials" or an expired token | `aws sso login --profile <name>`, or re-run `aws configure` |
| "Bucket already exists" | Bucket names are global; let the agent pick a new suffix |
| "Access denied" right after publishing | CloudFront is still starting; wait up to 15 minutes |
| Changes don't show after an update | Hard-refresh the browser (Cmd/Ctrl+Shift+R) |

<details>
<summary>More: manual install, agent-specific notes, telemetry</summary>

- **Manual install (no Node.js):**
  ```bash
  git clone https://github.com/youssefframy/site-skills.git
  cp -R site-skills/skills/* <your-agent's-skills-folder>/
  ```
  The folder depends on your agent, for example `~/.claude/skills/` (Claude Code) or `~/.kiro/skills/` (Kiro). An agent with no skills support can still use one: give it a skill's `SKILL.md` and ask it to follow the steps.
- **Kiro custom agents:** Kiro's default agent loads installed skills automatically. A custom agent needs `"resources": ["skill://.kiro/skills/**/SKILL.md"]` in `.kiro/agents/<agent>.json`.
- **Telemetry:** the `skills` installer collects anonymous usage data. Opt out with `DISABLE_TELEMETRY=1`.
</details>

## Also in this repo

The original interactive [Go CLI](docs/go-cli.md) for deploying a static site to S3 + CloudFront by hand. The skills don't need it.

## Contributing and support

Pull requests are welcome. For bugs and feature requests, [open an issue](https://github.com/youssefframy/site-skills/issues).

## License

MIT
