# Bento grid

Everything lives in rounded tiles of different sizes arranged on a tight grid, like a bento box or an Apple feature page. Great when the person has many small, varied facts.

## Tokens
```css
:root{
  --bg:#F2F2F0; --tile:#FFFFFF; --ink:#111113; --muted:#6C6C72; --line:rgba(0,0,0,.06);
  --accent:#3B6CFF; --tint-1:#E8EEFF; --tint-2:#FFEFD9; --tint-3:#E4F7EC; --tint-4:#FBE7F0;
  --radius:28px; --gap:14px; --shadow:0 1px 2px rgba(0,0,0,.04),0 8px 24px rgba(0,0,0,.05);
  --font:"Inter",system-ui,sans-serif; --font-display:"Inter Tight","Inter",sans-serif;
}
```
Dark variant: `--bg:#0B0B0D; --tile:#161619; --ink:#F4F4F6; --muted:#9A9AA2; --line:rgba(255,255,255,.08)`.

## Layout rules
- Grid: `grid-template-columns:repeat(4,1fr)` desktop, `repeat(2,1fr)` tablet, 1 column phone; `grid-auto-rows:minmax(160px,auto);gap:var(--gap)`.
- Tile spans: hero tile `span 2 / span 2`, photo tile `span 1 / span 2`, project tiles 1x1 or 2x1. Re-flow with `grid-auto-flow:dense`.
- Typical mix: intro (2x2), photo, role/location, 3-4 project tiles, skills, stats, socials, contact (2x1).
- Each tile contains ONE idea: a number, a project, a skill list, a link.
- Pastel tints to group tiles by type; keep at most four tints.

## Signature components
```css
.grid{display:grid;grid-template-columns:repeat(4,1fr);grid-auto-rows:minmax(160px,auto);grid-auto-flow:dense;gap:var(--gap);max-width:1100px;margin:auto;padding:var(--gap)}
.tile{background:var(--tile);border-radius:var(--radius);padding:1.4rem;box-shadow:var(--shadow);border:1px solid var(--line);overflow:hidden;display:flex;flex-direction:column;justify-content:space-between}
.tile.big{grid-column:span 2;grid-row:span 2}.tile.wide{grid-column:span 2}
.stat{font:700 clamp(2.5rem,6vw,4rem)/1 var(--font-display)}
@media(max-width:900px){.grid{grid-template-columns:repeat(2,1fr)}}
@media(max-width:560px){.grid{grid-template-columns:1fr}.tile.big,.tile.wide{grid-column:auto;grid-row:auto}}
```

## Do
- Make tiles clickable as a whole (`<a>` wrapping content) with a hover lift `transform:translateY(-2px)`.
- Only show stats the user supplied.

## Don't
- Don't fill every tile; an empty-looking spare tile is better than a filler one.
- No more than one accent-filled tile per row.

## RTL / Arabic
Grid mirrors with `dir="rtl"`; use `"IBM Plex Sans Arabic"`.
