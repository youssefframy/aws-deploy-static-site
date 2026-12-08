# Neo-brutalism

Loud, honest, tactile. Thick black outlines, hard offset shadows, flat saturated colour, oversized type, slightly rotated stickers. It should feel confident and a bit playful, never polished-corporate.

## Tokens
```css
:root{
  --bg:#FFF6E5; --ink:#111; --paper:#fff;
  --accent:#FF5C8A; --accent-2:#FFD23F; --accent-3:#4D7CFE; --accent-4:#2DD4A7;
  --border:3px solid var(--ink); --shadow:6px 6px 0 var(--ink); --shadow-hover:2px 2px 0 var(--ink);
  --radius:0; --space:clamp(1rem,3vw,2rem);
  --font-display:"Space Grotesk",system-ui,sans-serif; --font-body:"Space Grotesk",system-ui,sans-serif;
}
```
Fonts: `Space Grotesk` 500/700 (or `Archivo Black` for headings). Heading sizes `clamp(2.5rem,8vw,6rem)`, weight 700, tight line-height 0.95, optional `text-transform:uppercase`.
If the user gave a brand colour, use it as `--accent` and keep the others as supporting flats.

## Layout rules
- Chunky blocks stacked with visible gaps; sections separated by a 3px rule or a full-width colour band.
- Cards: white or flat colour fill, `border:var(--border)`, `box-shadow:var(--shadow)`.
- Alternate section backgrounds between `--bg`, `--accent-2`, `--accent-3`; keep text black (or white on `--accent-3`).
- Marquee ribbon of skills/services between hero and work (CSS-only, paused for `prefers-reduced-motion`).

## Signature components
```css
.card{background:var(--paper);border:var(--border);box-shadow:var(--shadow);padding:var(--space);transition:transform .12s,box-shadow .12s}
.card:hover{transform:translate(4px,4px);box-shadow:var(--shadow-hover)}
.btn{display:inline-block;background:var(--accent);color:var(--ink);border:var(--border);box-shadow:var(--shadow);padding:.8rem 1.4rem;font-weight:700;text-decoration:none}
.btn:active{transform:translate(6px,6px);box-shadow:none}
.sticker{display:inline-block;background:var(--accent-2);border:var(--border);padding:.25rem .7rem;transform:rotate(-3deg);font-weight:700}
```

## Do
- One loud idea per section; big headline, short copy.
- Rotate stickers/tags a few degrees, max 3 per page.
- Keep a strong focus outline: `outline:4px solid var(--accent-3);outline-offset:3px`.

## Don't
- No gradients, blur, soft shadows or rounded corners.
- Don't put black text on `--accent-3` blue (fails contrast); use white there.
- Avoid more than 4 flat colours per screen.

## RTL / Arabic
`Space Grotesk` has no Arabic. Add `"Cairo","Tajawal"` to the font stack and drop `uppercase`; mirror shadows with `--shadow:-6px 6px 0 var(--ink)`.
