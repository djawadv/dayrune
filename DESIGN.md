# Day Rune: Design System

Pomodoro timer and task app for the desktop, built with Wails.
Visual references live in `design/` (see "Source of truth" at the end).

## 1. Principles

1. **Quiet surfaces, one accent.** Everything is a theme surface. The accent colour appears only on the timer ring, primary actions, checked states and focus rings.
2. **The timer is the hero.** Big, tabular digits in a clean ring. Nothing decorative competes with it. There is no glow on the ring.
3. **Themes are data, not code.** Every colour comes from a CSS variable. Switching theme changes variables only.
4. **Motion explains change.** Animate what changed (a check, a tick, a switch of theme), never idle decoration.
5. **Dark by default.** Default theme: Catppuccin Mocha with mauve accent.

## 2. Typography

Font: **Inter** (bundle the variable font files in the app, never load from a CDN). Weights used: 400, 500, 600, 700.

| Role | Size / weight | Notes |
|---|---|---|
| Timer digits | 68px / 600 | `letter-spacing: -0.03em`, `font-variant-numeric: tabular-nums` |
| Screen title | 22px / 600 | `letter-spacing: -0.01em` |
| Stat number | 26px / 600 | `letter-spacing: -0.02em` |
| Section title | 17px / 600 | e.g. "Today" |
| Body, rows, buttons | 14px / 500 (labels) or 400 | line-height 1.4 |
| Group label | 13px / 600 | colour `--text-2` |
| Secondary, captions | 13px / 400 | colour `--text-2` |
| Chart labels | 12px / 400 | colour `--text-2` |

Sentence case everywhere. No all-caps labels.

## 3. Colour tokens

Semantic tokens (use these names in code):

| Token | Role |
|---|---|
| `--crust` | App background behind the panel, sidebar |
| `--base` | Main panel surface |
| `--mantle` | Inset cards, grouped settings, inputs rows |
| `--surface-0` | Borders, dividers, active nav item, ring track |
| `--surface-1` | Segmented active item, bar track, progress track |
| `--surface-2` | Toggle off, checkbox outline |
| `--text` | Primary text |
| `--text-2` | Secondary text |
| `--accent` | Primary accent |
| `--accent-2` | Second accent (ring gradient start/end) |
| `--accent-3` | Third accent (ring gradient middle) |
| `--ok` / `--warn` / `--danger` | Status colours |

### Theme values

```css
:root, [data-theme="catppuccin-mocha"] {
  --crust:#11111B; --base:#1E1E2E; --mantle:#181825;
  --surface-0:#313244; --surface-1:#45475A; --surface-2:#585B70;
  --text:#CDD6F4; --text-2:#A6ADC8;
  --accent:#CBA6F7; --accent-2:#B4BEFE; --accent-3:#F5C2E7;
  --ok:#A6E3A1; --warn:#F9E2AF; --danger:#F38BA8;
}
[data-theme="catppuccin-macchiato"] {
  --crust:#181926; --base:#24273A; --mantle:#1E2030;
  --surface-0:#363A4F; --surface-1:#494D64; --surface-2:#5B6078;
  --text:#CAD3F5; --text-2:#A5ADCB;
  --accent:#C6A0F6; --accent-2:#B7BDF8; --accent-3:#F5BDE6;
  --ok:#A6DA95; --warn:#EED49F; --danger:#ED8796;
}
[data-theme="catppuccin-frappe"] {
  --crust:#232634; --base:#303446; --mantle:#292C3C;
  --surface-0:#414559; --surface-1:#51576D; --surface-2:#626880;
  --text:#C6D0F5; --text-2:#A5ADCE;
  --accent:#CA9EE6; --accent-2:#BABBF1; --accent-3:#F4B8E4;
  --ok:#A6D189; --warn:#E5C890; --danger:#E78284;
}
[data-theme="catppuccin-latte"] {
  --crust:#DCE0E8; --base:#EFF1F5; --mantle:#E6E9EF;
  --surface-0:#CCD0DA; --surface-1:#BCC0CC; --surface-2:#ACB0BE;
  --text:#4C4F69; --text-2:#6C6F85;
  --accent:#8839EF; --accent-2:#7287FD; --accent-3:#EA76CB;
  --ok:#40A02B; --warn:#DF8E1D; --danger:#D20F39;
}
[data-theme="gruvbox"] {
  --crust:#1D2021; --base:#282828; --mantle:#232323;
  --surface-0:#3C3836; --surface-1:#504945; --surface-2:#665C54;
  --text:#EBDBB2; --text-2:#A89984;
  --accent:#FE8019; --accent-2:#FABD2F; --accent-3:#D79921;
  --ok:#B8BB26; --warn:#FABD2F; --danger:#FB4934;
}
[data-theme="nord"] {
  --crust:#242933; --base:#2E3440; --mantle:#292E39;
  --surface-0:#3B4252; --surface-1:#434C5E; --surface-2:#4C566A;
  --text:#ECEFF4; --text-2:#9DA7B8;
  --accent:#88C0D0; --accent-2:#81A1C1; --accent-3:#B48EAD;
  --ok:#A3BE8C; --warn:#EBCB8B; --danger:#BF616A;
}
[data-theme="everforest"] {
  --crust:#232A2E; --base:#2D353B; --mantle:#272E33;
  --surface-0:#343F44; --surface-1:#3D484D; --surface-2:#475258;
  --text:#D3C6AA; --text-2:#9DA9A0;
  --accent:#A7C080; --accent-2:#83C092; --accent-3:#DBBC7F;
  --ok:#A7C080; --warn:#DBBC7F; --danger:#E67E80;
}
[data-theme="rose-pine"] {
  --crust:#16141F; --base:#191724; --mantle:#1F1D2E;
  --surface-0:#26233A; --surface-1:#403D52; --surface-2:#524F67;
  --text:#E0DEF4; --text-2:#908CAA;
  --accent:#C4A7E7; --accent-2:#9CCFD8; --accent-3:#EBBCBA;
  --ok:#9CCFD8; --warn:#F6C177; --danger:#EB6F92;
}
[data-theme="tokyo-night"] {
  --crust:#16161E; --base:#1A1B26; --mantle:#1F2335;
  --surface-0:#292E42; --surface-1:#3B4261; --surface-2:#545C7E;
  --text:#C0CAF5; --text-2:#9AA5CE;
  --accent:#7AA2F7; --accent-2:#BB9AF7; --accent-3:#7DCFFF;
  --ok:#9ECE6A; --warn:#E0AF68; --danger:#F7768E;
}
```

Catppuccin accent choices (user setting): mauve `#CBA6F7`, blue `#89B4FA`, pink `#F5C2E7`, peach `#FAB387`, green `#A6E3A1`, teal `#94E2D5`. Changing the accent overrides `--accent`; `--accent-2` and `--accent-3` stay as the theme defines.

Rules:
- Text on `--accent` fills uses `--base`.
- Body text must reach 4.5:1 against its surface. Check `--text-2` on `--base` and `--mantle` in every theme before shipping.
- Never hard-code a hex in a component. Tokens only.

## 4. Layout, spacing, radius

- Window: 1040×680 default, minimum 880×600.
- Structure: sidebar (208px, sits on `--crust`) + main panel (margin 12px on top, right and bottom; `--base`; 1px `--surface-0` border; radius 16; padding 28px 32px).
- Spacing scale: 4, 8, 12, 16, 20, 24, 32.
- Row height: 48px (tasks, settings). Min touch target: 36px for compact controls, 44px for primary ones.
- Radius: panel 16, grouped cards 14, buttons and segmented items 8 to 10, inputs 8, bars 6, heatmap tiles 3, pills and dots fully round.
- Borders: 1px `--surface-0`. No drop shadows anywhere.

## 5. Components

**Sidebar.** Brand row (rune glyph plus "Day Rune" 17px/600), then nav items Focus, Stats, Themes, Settings. Item: padding 9px 12px, radius 8, 14px/500. Active: `--surface-0` background and `--text`; inactive: transparent and `--text-2`. Footer line (13px, `--text-2`): "2h 05m focused today". The rune glyph is a stroked path (vertical stem with a diagonal-bowl, stroke 3, round caps) with a linear gradient from `--accent-2` through `--accent` to `--accent-3`.

**Timer ring.** 300×300 SVG, radius 128, stroke 16, round caps, starts at 12 o'clock and runs clockwise. Track: `--surface-0`. Progress: gradient from `--accent-2`, `--accent`, `--accent-3`. Digits centred (68px/600) with the current task name beneath (13px, `--text-2`). No glow, no shadow.

**Mode switch.** Segmented control: Pomodoro, Short break, Long break. Container `--mantle`, padding 3, radius 10. Item min-height 36, padding 0 16, radius 8. Active: `--surface-1` with `--text`.

**Session indicator.** Row of 4: completed = 10px dot in `--accent`; current = 40px pill on `--surface-1` with an inner fill in `--accent` showing progress; upcoming = 10px dot on `--surface-1`.

**Transport buttons.** Round, 1px `--surface-0` border, `--surface-0`-tinted fill. Pause/Play 64px, Reset and Skip 44px, 22px stroke icons (stroke 2, round caps and joins) in `--text`.

**Task row.** 48px, top border `--surface-0`. Round checkbox (20px, 2px `--surface-2` outline). Checked: fill `--accent`, outline `--accent`, check mark drawn in `--base`. Label 14px; done tasks use `--text-2` with strikethrough. Right side: pomodoro count "2/3" (13px, `--text-2`).

**Add-task bar.** Pinned to the bottom of the task column. `--mantle` background, 1px `--surface-0` border, radius 14, padding 8 8 8 16. Borderless input (14px), plus a 36px round `--accent` button with a plus icon in `--base`.

**Grouped settings card.** Label above (13px/600, `--text-2`), card `--mantle` with 1px `--surface-0` border and radius 14. Rows are 48px with 0 16px padding and 1px `--surface-0` dividers.

**Number field.** 64px wide, 34px tall, centred text, `--base` background, 1px `--surface-0` border, radius 8, tabular digits. The unit sits in a fixed 30px slot to the right so fields align in a column even when a row has no unit.

**Toggle.** 44×26, radius 13. Off: `--surface-2`. On: `--accent`. Knob 20px white at 3px inset.

**Slider.** Native range input, accent colour `--accent`, value label 14px `--text-2` ("1.00×").

**Accent dots.** 28px circles, selected one has a 2px outline in its own colour with 3px offset.

**Theme card.** `--mantle` card, radius 12, 1.5px border (`--accent` when selected, `--surface-0` otherwise). Contains a mini preview (that theme's crust and base, an accent pill and a text line) plus the theme name and 5 colour dots.

**Stats.** Four-column strip card (Today, This week, This month, All time), a weekly bar chart (bars radius 6, today's bar uses a vertical gradient from `--accent` to `--accent-2`, other bars `--surface-1`), and a 12-week heatmap of 15px tiles, radius 3, gap 4, five levels from `--mantle` to `--text` with a faint inset top highlight.

## 6. Motion

Motion is part of the product. It must feel smooth, fast and physical, and it must never block input.

### 6.1 Tokens

```css
:root {
  --speed: 1; /* user setting "Animation speed", 0.5 to 2; divide durations by it */
  --ease-out: cubic-bezier(.16, 1, .3, 1);      /* default for entrances and layout */
  --ease-standard: cubic-bezier(.2, 0, 0, 1);   /* colour and opacity changes */
  --ease-spring: cubic-bezier(.34, 1.56, .64, 1); /* small overshoot: toggles, checks, pops */
  --dur-micro: calc(120ms / var(--speed));
  --dur-fast: calc(200ms / var(--speed));
  --dur-base: calc(320ms / var(--speed));
  --dur-slow: calc(600ms / var(--speed));
}
```

### 6.2 Rules

- Animate only `transform`, `opacity` and SVG `stroke-dashoffset` (plus colour transitions on theme change). Never animate width, height, top or left on large elements. Use FLIP for list reordering.
- Hold 60fps. Use `will-change` only during an animation.
- Interactions respond in under 100ms (pressed state is instant; the animation completes after).
- Entrances use `--ease-out`; exits are about 60% of the entrance duration.
- Stagger lists by 30ms per item, capped at 8 items.
- Never loop idle animations. The only continuous motion is the running timer.

### 6.3 Specification

**Timer ring.**
- Progress is derived from an absolute end timestamp, updated every animation frame (`requestAnimationFrame`) so the arc moves continuously, not in one-second jumps. Never accumulate `setInterval` ticks.
- Start: the arc grows from its current length with `--dur-slow` / `--ease-out`.
- Pause: arc and digits fade to 60% opacity in `--dur-fast`; resume restores them.
- Mode change (focus to break): the arc resets by sweeping back to 0 in `--dur-base` while the gradient colours cross-fade to the new mode's colours.
- Completion: the ring pulses once (scale 1 to 1.03 to 1 over 600ms, `--ease-spring`), then the digits and mode switch to the next mode.

**Digits.** Each digit is its own slot. On change, the old digit slides up 100% and fades while the new one slides in from below (translateY, `--dur-fast`, `--ease-out`). Seconds change every second; minutes only when they change.

**Pause/Play button.** Icon morphs between the two glyphs in `--dur-fast`. Pressed state scales to 0.96 in `--dur-micro`.

**Session indicator.** The current pill's inner fill follows timer progress. When a session completes, the pill collapses to a dot and the next dot expands to a pill (`--dur-base`, `--ease-spring`).

**Task checkbox.** Fill scales from 0 to 1 (`--dur-fast`, `--ease-spring`). The check mark draws with `stroke-dashoffset` (160ms, starting 60ms in). The strikethrough sweeps left to right (`--dur-fast`). After 400ms the row fades to 55% opacity and moves below the open tasks with a FLIP animation (`--dur-base`, `--ease-out`). Unchecking reverses it.

**Add task.** The new row grows in at the top: `opacity 0 to 1` and `translateY(-8px) to 0` over `--dur-fast`, while the rows below shift down via FLIP. The input keeps focus. Deleting a task slides it out to the right and fades (`--dur-fast`), then the rows close the gap with FLIP.

**Navigation.**
- The active-item background in the sidebar is one shared element that slides between items (`--dur-base`, `--ease-out`).
- On screen change, the outgoing content fades out (100ms), then the new content fades in with `translateY(8px) to 0` (`--dur-base`), and its direct children stagger by 30ms.

**Theme change.**
- All colour tokens change via `transition: background-color, border-color, color, fill, stroke var(--dur-base) var(--ease-standard)` on `body` and its descendants.
- Where `document.startViewTransition` exists, use a circular reveal from the clicked theme card: `clip-path: circle(0 at x y)` to `circle(150% at x y)` over `--dur-slow`. If it does not exist (some Linux webviews), the colour transition alone is the fallback.
- Selected theme-card border animates from `--surface-0` to `--accent` over `--dur-fast`.

**Stats.**
- Stat numbers count up from 0 over 600ms (`--ease-out`).
- Bars grow from 0 with `transform: scaleY` (origin bottom) over `--dur-slow`, staggered 40ms.
- Heatmap tiles fade and scale from 0.6 in with a diagonal stagger of 8ms per tile, capped at 400ms total.
- The weekly chart range switch cross-fades (`--dur-base`).

**Settings.**
- Toggle knob translates 18px with `--dur-fast` / `--ease-spring`; the track colour transitions in the same time.
- Slider value label updates live without animation.
- Number field: on focus, the border colour animates to `--accent` over `--dur-micro`.
- Segmented controls use a sliding highlight, like the sidebar.

**Focus rings.** Keyboard focus draws a 2px `--accent` outline with 2px offset, fading in over `--dur-micro`.

### 6.4 Reduced motion

If `prefers-reduced-motion: reduce` or the in-app "Reduce motion" setting is on: remove all translate and scale, keep only 100ms opacity fades, show the ring and bars in their final state, disable digit rolling and view transitions. The ring still updates continuously because that is information, not decoration.

## 7. Accessibility

- All controls are real `<button>`, `<input>` and `<label>` elements. Icon-only buttons have `aria-label`.
- Timer digits are in an element with `role="timer"`; announce the remaining time only on start, pause and completion (not every second).
- Full keyboard use: Space start/pause, R reset, N new task, 1 to 4 for screens. Show visible focus on every control.
- Colour is never the only signal: checked tasks also use a check mark and strikethrough.

## 8. Source of truth

- Pixel reference screens: `design/` (HTML files with inline styles). Read them for exact sizes, spacing and structure.
  - `Main.dc.html`: Focus screen, Catppuccin Mocha
  - `Stats.dc.html`, `Themes.dc.html`, `Settings.dc.html`
  - `Gruvbox-Main.dc.html`, `Nord-Main.dc.html`, `Everforest-Main.dc.html`: Focus screen in other themes
- If this document and a screen disagree, the screen wins for layout and values, and this document wins for motion.
- Not designed yet: break state, empty task list, compact mini-timer window. Build them from the components above; use `--ok` for the break ring.
