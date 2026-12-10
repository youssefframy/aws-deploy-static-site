# Swiss / minimal editorial

Calm authority. A strict grid, generous white space, big confident type, one accent colour used sparingly. Content does the talking.

## Tokens
```css
:root{
  --bg:#FAFAF7; --ink:#141414; --muted:#6B6B66; --rule:#DADAD3; --accent:#E63B1F;
  --font-display:"Inter Tight","Helvetica Neue",Arial,sans-serif; --font-body:"Inter",system-ui,sans-serif;
  --maxw:1200px; --gutter:clamp(1.25rem,4vw,3rem); --radius:0;
}
```
Fonts: `Inter Tight` 600/700 headings, `Inter` 400/500 body. h1 `clamp(3rem,9vw,8rem)`, letter-spacing `-0.03em`, line-height 0.95. Body 17-18px, line-height 1.6, max 65ch.

## Layout rules
- 12-column CSS grid (`display:grid;grid-template-columns:repeat(12,1fr);gap:var(--gutter)`). Section labels sit in columns 1-3, content in 4-12 on desktop; stacked on mobile.
- Hairline rules (`1px solid var(--rule)`) between sections instead of boxes.
- Numbered index (01, 02, 03) for work items, set in `--muted` tabular numerals.
- Images full-bleed or on the grid, no borders, no shadows, no rounding.
- White space is the decoration: 8-12rem between major sections on desktop.

## Signature components
```css
.label{font:500 .8rem/1 var(--font-body);letter-spacing:.08em;text-transform:uppercase;color:var(--muted)}
.work-item{display:grid;grid-template-columns:4rem 1fr auto;gap:var(--gutter);padding:1.5rem 0;border-top:1px solid var(--rule)}
.work-item:hover h3{color:var(--accent)}
a.link{color:inherit;text-decoration:underline;text-underline-offset:.25em;text-decoration-thickness:1px}
.btn{background:var(--ink);color:var(--bg);padding:.9rem 1.5rem;text-decoration:none}
.btn:hover{background:var(--accent)}
```

## Do
- Use the accent only for links, hover states and one hero detail.
- Align everything to the grid; left-align text.
- Let the h1 be huge and the copy short.

## Don't
- No icons-in-circles, gradients, shadows, emoji or decorative illustrations.
- Don't centre-align paragraphs.

## RTL / Arabic
Use `"IBM Plex Sans Arabic"` for body and headings; flip grid order via `dir="rtl"` (grid mirrors automatically).
