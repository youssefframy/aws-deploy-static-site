# Claymorphism

Soft, puffy, inflated shapes in pastel colours, as if modelled from clay. Friendly and approachable; works for education, apps, kids' products and warm startups.

## Tokens
```css
:root{
  --bg:#EEF0FF; --ink:#2A2547; --muted:#6A668C;
  --clay-1:#FFB3C7; --clay-2:#B8E0FF; --clay-3:#FFE08A; --clay-4:#C9F2C7; --accent:#6C5CE7;
  --radius:32px; --radius-sm:20px;
  --clay-shadow:12px 12px 24px rgba(108,92,231,.18),-8px -8px 20px rgba(255,255,255,.9),inset -6px -6px 12px rgba(0,0,0,.06),inset 6px 6px 12px rgba(255,255,255,.7);
  --font-display:"Baloo 2","Nunito",system-ui,sans-serif; --font-body:"Nunito",system-ui,sans-serif;
}
```
Fonts: `Baloo 2` 600-800 headings, `Nunito` 400-700 body.

## Layout rules
- Big rounded cards and pills; generous padding (2rem) and gaps (1.5rem).
- Each card gets one pastel from the clay set; text stays `--ink` for contrast.
- Hero: oversized headline, a clay "blob" or 3D-ish shape built from stacked radial gradients/border-radius.
- Buttons are fat pills that look pressed on `:active`.

## Signature components
```css
body{background:var(--bg);color:var(--ink);font-family:var(--font-body)}
.clay{background:var(--clay-2);border-radius:var(--radius);box-shadow:var(--clay-shadow);padding:2rem}
.clay.pink{background:var(--clay-1)}.clay.yellow{background:var(--clay-3)}.clay.green{background:var(--clay-4)}
.btn{background:var(--accent);color:#fff;border:0;border-radius:999px;padding:1rem 1.8rem;font:700 1rem var(--font-display);box-shadow:var(--clay-shadow)}
.btn:active{box-shadow:inset 6px 6px 12px rgba(0,0,0,.2),inset -6px -6px 12px rgba(255,255,255,.2)}
.blob{width:220px;aspect-ratio:1;border-radius:50% 45% 55% 50%;background:radial-gradient(circle at 30% 30%,#fff9,transparent 40%),var(--clay-1);box-shadow:var(--clay-shadow)}
```

## Do
- Keep `#fff` text only on `--accent` (check 4.5:1); `--ink` on pastels.
- Gentle hover: `transform:translateY(-3px)`.

## Don't
- Don't use thin borders or sharp corners; no dark mode mixing.
- Don't overload the page with blobs (max 2).

## RTL / Arabic
`"Baloo Bhaijaan 2"` is the Arabic companion to Baloo; use it for headings, `"Tajawal"` for body.
