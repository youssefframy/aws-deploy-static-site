# Y2K / vaporwave

Playful early-web nostalgia: chrome and glossy gradients, pastel-neon palette, pixel/bubble type, stickers and stars. Fun first, but keep it legible.

## Tokens
```css
:root{
  --bg1:#FDE7FF; --bg2:#D9F2FF; --ink:#1B1033; --pink:#FF4FD8; --cyan:#27E0FF; --lime:#C6FF3D; --violet:#7A4DFF;
  --chrome:linear-gradient(180deg,#fff 0%,#cfd8ff 45%,#9aa7e8 55%,#e9eeff 100%);
  --radius:18px; --border:2px solid var(--ink);
  --font-display:"Bungee","Rubik Mono One",system-ui,sans-serif; --font-body:"Space Grotesk",system-ui,sans-serif; --font-pixel:"VT323",monospace;
}
```

## Layout rules
- Background: `linear-gradient(160deg,var(--bg1),var(--bg2))` with scattered CSS/SVG stars (4-point sparkles) and a faint grid floor at the bottom of the hero (`repeating-linear-gradient` in perspective).
- Window-style cards with a gradient title bar and three little buttons, like retro OS windows.
- Headline in display font with chrome text: `background:var(--chrome);-webkit-background-clip:text;color:transparent;-webkit-text-stroke:2px var(--ink)`.
- Stickers/badges rotated a few degrees; a scrolling "marquee" strip is allowed (CSS only, paused under reduced motion).

## Signature components
```css
.window{background:#fff;border:var(--border);border-radius:var(--radius);box-shadow:6px 6px 0 var(--violet);overflow:hidden}
.window .bar{background:linear-gradient(90deg,var(--pink),var(--cyan));padding:.4rem .8rem;font:1rem var(--font-pixel);color:var(--ink);border-bottom:var(--border)}
.btn{background:var(--lime);border:var(--border);border-radius:999px;padding:.7rem 1.4rem;font:700 1rem var(--font-body);box-shadow:3px 3px 0 var(--ink)}
.sparkle{position:absolute;width:24px;height:24px;background:var(--cyan);clip-path:polygon(50% 0,60% 40%,100% 50%,60% 60%,50% 100%,40% 60%,0 50%,40% 40%)}
```

## Do
- Keep body copy `--ink` on white/pale panels, not on saturated backgrounds.
- Limit decoration to the hero and section dividers.

## Don't
- No autoplay audio, cursor trails or flashing elements.
- Don't use cyan or lime for text on light backgrounds.

## RTL / Arabic
Display fonts lack Arabic; use `"Rubik"` (supports Arabic) for headings in RTL.
