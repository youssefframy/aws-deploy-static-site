---
name: portfolio-studio
description: Interviews a person or business about who they are, lets them pick a visual style (neo-brutalism, Swiss editorial, glassmorphism, retro terminal, bento grid, warm organic, Y2K, claymorphism, zine), builds a complete static portfolio or personal-brand website, and previews it locally in the browser. Use this skill whenever the user wants a portfolio, personal website, personal brand page, business or freelancer landing page, "link in bio" site, online CV or resume site, or says things like "I need a website for my bakery/agency/consulting" or "make me look good online" - even if they never say "portfolio" or name a design style. When the user wants the finished site published on AWS, hand off to the aws-site-deploy skill.
---

# Portfolio Studio

Turn a conversation into a finished website on the user's own machine: interview, pick a style, build, preview.
The result is plain HTML/CSS with no build step, so it can be hosted anywhere. Putting it online on AWS is the job of the companion skill **aws-site-deploy**; this skill never runs AWS commands.

## Principles

- **Real content only.** A portfolio's value is that it is true and specific. Never invent projects, clients, numbers, testimonials or bios. If something is missing, omit that section or ask. No lorem ipsum, no "Your Name Here".
- **Ask in small batches.** People get tired after about five questions. Ask 3-5 at a time, let them answer loosely, and infer the rest. Offer to read a pasted CV, LinkedIn "About", or existing site instead of re-asking.
- **Preview first, publish second.** Always show the site locally and get approval before suggesting to put it online.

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
  index.html      # single page with anchor sections
  styles.css
  script.js       # optional, tiny (nav toggle, reveal); the site must work without it
  assets/         # copied user images, resume.pdf, favicon.svg
```

Copy the user's real images and files into `assets/` and reference them with relative paths. Compress or note oversized images (over ~500 KB). Use Google Fonts via `<link>` as the style file specifies. Keep it to one page unless they ask for more; if they do, every page is a plain `.html` file with links between them.

### 4. Preview locally
Nothing goes online until the user has seen the site and approved it. First walk the checklist at the end of `references/sections.md`, then serve the site from the user's own machine and open it:

```bash
cd portfolio-site && python3 -m http.server 8080      # run in the background; try 8081, 8082... if the port is busy
open http://localhost:8080                             # macOS; use xdg-open on Linux, start on Windows
```
If `python3` is missing, use `npx serve -l 8080`. A local server (rather than opening the file directly) behaves like real hosting: paths, fonts and 404 pages work the same way as after deploy.

Tell the user what to look at and suggest the browser's responsive mode for phone width. Edit files and have them refresh to iterate; offer to try a different style, since swapping is cheap. When they approve, stop the background server.

### 5. Put it online (optional)
After they approve the preview, ask whether they want it online. Publishing is handled by the **aws-site-deploy** skill, which puts the folder on the user's *own* AWS account (private S3 bucket + CloudFront, HTTPS) and asks for consent before creating anything.

- **Yes, and the skill is available:** use it on `./portfolio-site` (a plain static site, not an SPA). Suggest the bucket name prefix `<brand-slug>-portfolio`.
- **Yes, but the skill is not installed:** tell them to run `npx skills add youssefframy/aws-deploy-static-site --skill aws-site-deploy -g`, then start a new session and ask again. Do not improvise AWS commands yourself.
- **Not now:** the finished site stays in `portfolio-site/`. It is plain HTML, so any static host works later.

### 6. Updating later
Make the edit, preview again and get approval. If `./.aws-site-deploy.json` exists, the site is already deployed: hand the redeploy to **aws-site-deploy** (it re-uploads and refreshes the cache; it must not create a second site).

## Notes
- A contact form needs a backend, which this skill does not create. Use `mailto:`, a calendar link, or a WhatsApp link instead and say so if they ask for a form.
- Do not add operational claims the user did not give (closed days, pickup or delivery, shipping, guarantees). Leave them out or ask.
- Do not add links, handles or status badges the user did not give either: no guessed profile URLs (derive nothing from other links) and no "Open to work" or "Available for hire" stickers. Ask, or leave them out.
