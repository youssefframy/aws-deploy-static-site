# Retro terminal

The page is a shell session. Monospace everywhere, phosphor colours on near-black, prompts and commands as navigation. Ideal for engineers; keep it readable and fast.

## Tokens
```css
:root{
  --bg:#0A0F0A; --panel:#0F160F; --fg:#B8F5B8; --dim:#6FA56F; --accent:#39FF14; --warn:#FFB000; --rule:#1E2E1E;
  --font:"JetBrains Mono","IBM Plex Mono",ui-monospace,Menlo,monospace; --radius:4px;
}
```
All text `var(--font)`, 15-16px, line-height 1.6. Headings are not bigger so much as prefixed: `# About`, `$ ls projects/`.
Amber variant: `--fg:#FFD27A; --accent:#FFB000`.

## Layout rules
- One centred column, max 900px, inside a "window" with a title bar (three dots optional).
- Nav as commands: `[about] [projects] [contact]` or `ls`-style list.
- Hero is a typed intro: `$ whoami` then name and role, `$ cat tagline.txt`.
- Projects as `drwxr-xr-x` style rows or `cat`-style blocks with a `> link` line.
- Optional CSS blinking cursor (disabled with `prefers-reduced-motion`). No JS typewriter required; if used, render the final text in HTML so the page works without JS.

## Signature components
```css
body{background:var(--bg);color:var(--fg);font-family:var(--font)}
.win{background:var(--panel);border:1px solid var(--rule);border-radius:var(--radius);max-width:900px;margin:2rem auto;padding:1.5rem}
.prompt::before{content:"$ ";color:var(--accent)}
.cursor::after{content:"▍";color:var(--accent);animation:blink 1s steps(1) infinite}
@keyframes blink{50%{opacity:0}}
@media (prefers-reduced-motion:reduce){.cursor::after{animation:none}}
a{color:var(--accent);text-decoration:none;border-bottom:1px dashed var(--accent)}
a:hover,a:focus-visible{background:var(--accent);color:var(--bg)}
```

## Do
- Keep real semantic HTML underneath (headings, lists, `<nav>`); the terminal look is only styling.
- Use `--dim` for secondary text; check contrast on `--panel`.

## Don't
- No scanline/CRT overlay that lowers legibility; if used, 3% opacity max.
- Don't hide content behind fake commands the user must type.

## RTL / Arabic
Monospace Arabic is poor. For RTL, keep code-like labels LTR (`dir="ltr"` on prompts) and set paragraphs in `"IBM Plex Sans Arabic"`.
