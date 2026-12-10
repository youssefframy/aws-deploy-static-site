# Zine / magazine

Printed-matter energy: paper texture, cut-out type, mixed fonts, tape, halftone, overlapping photos, deliberate imperfection. For photographers, writers, indie brands and creative studios who want personality.

## Tokens
```css
:root{
  --paper:#F3EEE3; --ink:#161513; --red:#E4361F; --blue:#1D3FFF; --yellow:#FFD60A; --grey:#BDB7A8;
  --font-display:"Anton","Bebas Neue",Impact,sans-serif; --font-serif:"Playfair Display","Georgia",serif; --font-body:"Work Sans",system-ui,sans-serif; --font-type:"Special Elite","Courier New",monospace;
  --border:2px solid var(--ink);
}
```

## Layout rules
- Paper background with subtle noise via inline SVG `feTurbulence` data-URI at about 6% opacity.
- Masthead-style header: brand name huge in `--font-display`, a tagline strip with issue number and date ("Issue 01 / 2026") ONLY if the user is happy with that framing.
- Layouts break the grid on purpose: overlapping images with `margin:-2rem`, slight rotations (-2deg to 2deg), pull-quotes in serif italic, drop caps.
- Section titles as cut-out letters: each word on a `--ink` or `--yellow` block with different rotation.
- Photos in black-and-white with a one-colour duotone overlay (`mix-blend-mode:multiply` on a coloured block).
- "Tape" pieces: small translucent rectangles at image corners (CSS pseudo-elements).

## Signature components
```css
body{background:var(--paper);color:var(--ink);font:17px/1.6 var(--font-body)}
.masthead{font:clamp(4rem,16vw,12rem)/.85 var(--font-display);text-transform:uppercase;border-bottom:var(--border)}
.cutout{display:inline-block;background:var(--ink);color:var(--paper);padding:.1em .3em;transform:rotate(-2deg);font-family:var(--font-display);text-transform:uppercase}
.cutout.y{background:var(--yellow);color:var(--ink);transform:rotate(1.5deg)}
.tape::after{content:"";position:absolute;top:-12px;left:30%;width:90px;height:26px;background:rgba(255,214,10,.65);transform:rotate(-4deg)}
.pull{font:italic 2rem/1.2 var(--font-serif);border-top:var(--border);border-bottom:var(--border);padding:1rem 0}
```

## Do
- Keep body paragraphs in a single clean column and in `--font-body`; the chaos lives in headings and images.
- Stack to one column on phones and drop rotations above 1deg.

## Don't
- No more than three typefaces per screen; no rotated body text.
- Don't let overlaps hide text or links.

## RTL / Arabic
Use `"Reem Kufi"` for display and `"Noto Naskh Arabic"` for body; avoid italics for Arabic (use weight/size for emphasis).
