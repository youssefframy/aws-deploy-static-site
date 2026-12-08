# Page blueprints and quality bar

Build one `index.html` with these sections in order, dropping any the user gave no material for. The style file decides how they look; this file decides what they contain.

## Sections
1. **Header/nav**: brand or name + anchor links to the sections that exist + one primary action button (the goal from the interview). Collapses to a simple menu or stacked links under 640px.
2. **Hero**: concrete headline, one supporting sentence, primary and secondary action, photo/logo if provided. Above the fold at 375px.
3. **Proof strip** (optional): 3-5 real logos, numbers or one-line credentials.
4. **Work** (personal) or **Services** (business): 3-6 cards. Personal: title, one-line outcome, tags, link. Business: name, what is included, price-from if given.
5. **About**: 2 short paragraphs max. Who they are, what they care about, what working with them is like. Photo if provided.
6. **Process** (business, optional): 3-4 numbered steps.
7. **Testimonials** (only if real, with permission): quote, name, role.
8. **Contact**: primary action repeated, email/phone/WhatsApp/booking link, socials, location if local. No fake form.
9. **Footer**: name, year, one line. Resume download link if a PDF was provided.

## HTML requirements
- `<html lang="..">` correct, `dir="rtl"` for RTL languages; `<meta name="viewport">`.
- `<title>` "Name - what they do" and a 150-160 character `<meta name="description">`.
- Open Graph + Twitter tags (`og:title`, `og:description`, `og:type`). `og:image` only if a real image exists, referenced with a relative path (the CloudFront URL is not known before deploy).
- One `<h1>`; `<header>`, `<nav>`, `<main>`, `<section aria-labelledby>`, `<footer>`.
- Inline SVG or `assets/favicon.svg` favicon (a monogram in the accent colour is fine).
- Every `<img>` has meaningful `alt` (empty `alt=""` only for decoration) and `width`/`height`; below-the-fold images `loading="lazy"`.
- External links to other sites: `rel="noopener"`.

## CSS and JS requirements
- Mobile first; breakpoints around 640px and 1024px; no horizontal scroll at 375px.
- Define the style's tokens as CSS custom properties on `:root`; do not scatter hex values.
- Body text at least 16px; contrast at least 4.5:1 for text (check accent-on-background pairs, especially in the neo-brutalism, y2k and claymorphism styles).
- Visible `:focus-visible` outlines; respect `prefers-reduced-motion` for any animation.
- The site must be fully readable with JS off. JS is only for small enhancements.
- No frameworks, no build step, no CDN scripts. Fonts via Google Fonts `<link>` only, with a system-font fallback stack.

## Pre-show checklist
- [ ] Every claim, number, name and link came from the user
- [ ] No placeholder text, no empty sections, no dead `#` links (except in-page anchors that exist)
- [ ] Looks right at 375, 768, 1280px
- [ ] Heading order is logical; keyboard can reach every link and button
- [ ] Contrast OK; focus visible
- [ ] Title, description, OG tags, favicon present
- [ ] Images in `assets/` and referenced relatively; none over ~500 KB unnoticed
- [ ] `index.html` is at the root of `portfolio-site/`
