# Warm organic

Soft, human, trustworthy. Cream paper, earthy colours, an expressive serif for headlines, rounded shapes, natural photography. For makers, wellness, food, coaching and local businesses.

## Tokens
```css
:root{
  --bg:#FBF5EA; --surface:#FFFFFF; --ink:#2B2118; --muted:#7A6A5A;
  --accent:#C2603A; --accent-2:#6B8F71; --sand:#F0E3CC; --line:#E6D8C0;
  --radius:24px; --radius-pill:999px;
  --font-display:"Fraunces","Georgia",serif; --font-body:"DM Sans",system-ui,sans-serif;
}
```
Fonts: `Fraunces` 500-700 (soft, optical size) for headings, `DM Sans` 400-500 body. Body 18px, line-height 1.7. h1 `clamp(2.6rem,6vw,5rem)` sentence case.

## Layout rules
- Single comfortable column up to 1000px; two-column hero with a large rounded photo (`border-radius:var(--radius)` or an organic blob via `border-radius:60% 40% 55% 45% / 50% 55% 45% 50%`).
- Section bands alternate `--bg` and `--sand`; a soft wavy SVG divider between some.
- Services as rounded cards with a small hand-drawn style icon or emoji-free text numeral.
- Testimonials in large serif italics with a thin `--accent` rule.
- Warm photography: ask for real photos; if none, use typography and colour blocks rather than stock.

## Signature components
```css
body{background:var(--bg);color:var(--ink);font:18px/1.7 var(--font-body)}
h1,h2,h3{font-family:var(--font-display);font-weight:600;line-height:1.1}
.card{background:var(--surface);border:1px solid var(--line);border-radius:var(--radius);padding:1.75rem;box-shadow:0 6px 20px rgba(80,50,20,.06)}
.btn{background:var(--accent);color:#fff;border-radius:var(--radius-pill);padding:.9rem 1.7rem;font-weight:500;text-decoration:none}
.btn.alt{background:transparent;color:var(--ink);border:1.5px solid var(--ink)}
.quote{font:italic 1.5rem/1.4 var(--font-display);border-left:3px solid var(--accent);padding-left:1.2rem}
```

## Do
- Check `#fff` on `--accent` contrast (about 4.6:1) before changing the accent.
- Show opening hours, address and a phone/WhatsApp link prominently for local businesses.

## Don't
- No harsh black borders, neon, or glassy effects.
- Avoid stock-photo smiles; use none rather than fake ones.

## RTL / Arabic
Pair headings with `"Amiri"` or `"Noto Naskh Arabic"` and body with `"Tajawal"`.
