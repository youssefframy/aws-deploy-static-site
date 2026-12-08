---
name: portfolio-builder
description: Interviews a person or business about who they are, lets them pick a visual style (neo-brutalism, Swiss editorial, glassmorphism, retro terminal, bento grid, warm organic, Y2K, claymorphism, zine), builds a complete static portfolio or personal-brand website, and deploys it live on AWS (private S3 + CloudFront, HTTPS) by running the AWS CLI itself. Use this skill whenever the user wants a portfolio, personal website, personal brand page, business or freelancer landing page, "link in bio" site, online CV or resume site, or says things like "put me online", "I need a website for my bakery/agency/consulting", "make me look good online", or "deploy my site to AWS" - even if they never say "portfolio" or name a design style.
---

# Portfolio Builder

Turn a conversation into a live website: interview, pick a style, build, preview, deploy to AWS.
The result is plain HTML/CSS (no build step), served privately from S3 through CloudFront over HTTPS.

## Principles

- **Real content only.** A portfolio's value is that it is true and specific. Never invent projects, clients, numbers, testimonials or bios. If something is missing, omit that section or ask. No lorem ipsum, no "Your Name Here".
- **Ask in small batches.** People get tired after about five questions. Ask 3-5 at a time, let them answer loosely, and infer the rest. Offer to read a pasted CV, LinkedIn "About", or existing site instead of re-asking.
- **Preview first, deploy second.** Always show the site locally and get approval before talking about AWS. Deploying creates billable resources in *their own* AWS account, so deploy only after an explicit yes and say what will be created.

## Workflow

### 1. Interview
Read `references/interview.md` for the question bank and the personal-vs-business branches. Start by finding out which they are (a person branding themselves, or a business/studio/product) and what the site must achieve (get hired, get clients, get bookings, get introductions). Collect: name/brand, one-line positioning, audience, 3-6 projects or services with a link or image where possible, proof (clients, numbers, testimonials), contact and socials, and any assets (photo, logo, CV PDF) with their file paths.
Summarize what you understood in a short list and get a quick confirmation before designing.

### 2. Pick a style
Open `assets/style-gallery.html` for the user (`open` on macOS, `xdg-open` on Linux) so they can see all nine styles, and list them with their one-liners:

| Style | Feels like | Good for |
|---|---|---|
| `neo-brutalism` | loud, thick borders, hard shadows, bold colour | designers, agencies, creators, anyone memorable |
| `swiss-editorial` | calm grid, big type, lots of white space | consultants, architects, writers, senior professionals |
| `glass-dark` | dark, glowing, frosted panels | developers, AI/SaaS founders, product people |
| `retro-terminal` | monospace, green-on-black, command-line | engineers, security, open-source maintainers |
| `bento-grid` | modular rounded tiles, dashboard feel | multi-skilled people with lots of small facts |
| `warm-organic` | soft serif, earthy palette, friendly | food, wellness, craft, coaches, local businesses |
| `y2k-vaporwave` | chrome, gradients, playful nostalgia | musicians, streetwear, creative studios |
| `claymorphism` | puffy 3D pastel shapes | kids/education, apps, friendly startups |
| `zine-magazine` | collage, cut-out type, editorial chaos | photographers, writers, indie brands |

Recommend two that fit their audience and tone, say why in one line each, and let them choose. If they have no preference, pick your top recommendation and say so. Ask for an accent colour or brand colour if they have one; otherwise use the style's default palette.

### 3. Build
Read the chosen `references/styles/<style>.md` (only that one: it holds the design tokens, fonts, layout rules and signature components) and `references/sections.md` (the page blueprints and quality bar). Write the site to `./portfolio-site/`:

```
portfolio-site/
  index.html      # single page with anchor sections; deployed as a "static" site
  styles.css
  script.js       # optional, tiny (nav toggle, reveal); the site must work without it
  assets/         # copied user images, resume.pdf, favicon.svg
```

Copy the user's real images and files into `assets/` and reference them with relative paths. Compress or note oversized images (over ~500 KB). Use Google Fonts via `<link>` as the style file specifies. Keep it to one page unless they ask for more; if they do, every page is a plain `.html` file with links between them.

### 4. Preview locally
Nothing touches AWS until the user has seen the site and approved it. First walk the checklist at the end of `references/sections.md`, then serve the site from the user's own machine and open it:

```bash
cd portfolio-site && python3 -m http.server 8080      # run in the background; try 8081, 8082... if the port is busy
open http://localhost:8080                             # macOS; use xdg-open on Linux, start on Windows
```
If `python3` is missing, use `npx serve -l 8080`. A local server (rather than opening the file directly) behaves like real hosting: paths, fonts and 404 pages work the same way as after deploy.

Tell the user what to look at and suggest the browser's responsive mode for phone width. Edit files and have them refresh to iterate; offer to try a different style, since swapping is cheap. When they approve, stop the background server.

### 5. Choose how to deploy
Ask this only after they approved the preview. Say in two sentences that the site will live in **their own AWS account** and any cost (usually cents a month) is theirs, then offer:
1. **Deploy it for me**: you run `references/deploy.md` with their AWS profile (step 6).
2. **I'll deploy it myself**: give them the commands from `references/deploy.md` with their bucket, region and folder already filled in (and save them as `DEPLOY.md` in the project if they like), so they can run them whenever they want.
3. **Not now**: the finished site stays in `portfolio-site/`; deploying later is just asking again.

If they have no AWS account or no configured profile yet, use the "Your own AWS account" section of `deploy.md` to get them set up before option 1 or 2.

### 6. Deploy to AWS (their account)
There is no tool to install: you run the AWS CLI commands in `references/deploy.md` yourself, in the user's shell, one at a time.

1. Ask for their **AWS profile** (show options with `aws configure list-profiles`) and **region** (default `us-east-1`). Never assume a profile or reuse anyone else's.
2. Suggest a globally unique **bucket name**: `<brand-slug>-portfolio-<4 random lowercase chars>`.
3. Run the read-only preflight (deploy.md section 1). It prints the AWS account id: ask the user to confirm that is their own account, because that account owns the site and receives the bill.
4. Say what will be created (private S3 bucket, CloudFront distribution with HTTPS, access control) and get a yes. Creating resources costs money, so this consent is separate from approving the design.
5. Run deploy.md section 2 in order. Stop at the first error and report exactly what already exists.
6. Save `./.portfolio-deploy.json` (outside the site folder) and give them the `https://....cloudfront.net` URL. CloudFront takes 5-15 minutes to propagate, so "access denied" at first is normal. A custom domain is a follow-up task (deploy.md has the outline).

### 7. Updating later
Preview locally again, then, if `./.portfolio-deploy.json` exists, a change is a redeploy (deploy.md section 3: re-sync files, invalidate the cache), never a second deploy; that would create a duplicate bucket and distribution.

## Notes
- If the AWS CLI is missing or not logged in, walk the user through installing it and `aws configure` / `aws configure sso` yourself. Never ask them to paste access keys into chat, and never write keys into the site folder.
- If a command fails, read the error, use the troubleshooting table in deploy.md, and tell the user plainly what happened. Do not silently switch to a different method.
- A contact form needs a backend, which this skill does not create. Use `mailto:`, a calendar link, or a WhatsApp link instead and say so if they ask for a form.
- Do not add operational claims the user did not give (closed days, pickup or delivery, shipping, guarantees). Leave them out or ask.
