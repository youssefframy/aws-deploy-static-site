# Glassmorphism, dark

Deep dark canvas, soft glowing colour blobs behind frosted translucent panels. Modern product feel. Use restraint: glass is only readable when contrast is controlled.

## Tokens
```css
:root{
  --bg:#07070D; --text:#EDEDF5; --muted:#A3A3B8;
  --glass:rgba(255,255,255,.06); --glass-border:rgba(255,255,255,.14);
  --accent:#7C5CFF; --accent-2:#22D3EE; --glow:rgba(124,92,255,.35);
  --radius:20px; --blur:18px;
  --font-display:"Sora","Inter",system-ui,sans-serif; --font-body:"Inter",system-ui,sans-serif;
}
```
Fonts: `Sora` 600/700 headings, `Inter` body. Gradient text is allowed for ONE headline word only: `background:linear-gradient(90deg,var(--accent),var(--accent-2));-webkit-background-clip:text;color:transparent`.

## Layout rules
- Fixed background layer of 2-3 large blurred radial blobs (`position:fixed;inset:0;z-index:-1`), static (no animation) unless `prefers-reduced-motion:no-preference`.
- Content in panels: `.glass` cards with 1px translucent border, centred max-width 1100px.
- Generous padding (2rem+), 16-24px radius, soft layered shadow.

## Signature components
```css
body{background:var(--bg);color:var(--text)}
.blobs{position:fixed;inset:0;z-index:-1;background:
  radial-gradient(40vmax 40vmax at 15% 10%,var(--glow),transparent 60%),
  radial-gradient(35vmax 35vmax at 85% 30%,rgba(34,211,238,.22),transparent 60%)}
.glass{background:var(--glass);border:1px solid var(--glass-border);border-radius:var(--radius);
  -webkit-backdrop-filter:blur(var(--blur));backdrop-filter:blur(var(--blur));padding:2rem;
  box-shadow:0 10px 40px rgba(0,0,0,.4)}
.btn{background:linear-gradient(135deg,var(--accent),var(--accent-2));color:#07070D;font-weight:600;border:0;border-radius:999px;padding:.85rem 1.5rem}
.tag{border:1px solid var(--glass-border);border-radius:999px;padding:.2rem .7rem;color:var(--muted);font-size:.85rem}
```

## Do
- Keep body text `--text` on glass over a dark base so contrast stays above 4.5:1.
- Provide `@supports not (backdrop-filter:blur(1px)){.glass{background:#14141f}}`.

## Don't
- No glow on every element, no pulsing, no neon on body copy.
- Don't stack glass on glass more than once.

## RTL / Arabic
Pair with `"Cairo"` or `"IBM Plex Sans Arabic"`.
