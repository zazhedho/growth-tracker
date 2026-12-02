---
name: zegrow
description: A shared growth keepsake where each child is a beloved character in the family's own catalog.
colors:
  paper: "#fff6e8"
  sheet: "#fffdf8"
  keyline: "#ffffff"
  ink: "#2a2f5a"
  muted: "#565777"
  line: "#e4d8db"
  control: "#8a819a"
  chart-reference: "#787799"
  pink: "#ff6ba7"
  pink-hover: "#ff89b7"
  lilac: "#ede4ff"
  lilac-tone: "#7045a6"
  mint: "#e6f7ef"
  mint-tone: "#24694f"
  sky: "#e3f1ff"
  sky-tone: "#235e9f"
  butter: "#fff0b8"
  butter-tone: "#835500"
  blush: "#ffe3ec"
  blush-tone: "#a63365"
  focus: "#6d409d"
  focus-on-ink: "#ff98c1"
  danger: "#852744"
  unobserved-ground: "#e5e2e6"
  unobserved-ink: "#504e61"
typography:
  display:
    fontFamily: "Baloo 2, sans-serif"
    fontSize: "clamp(2.5rem, 5vw, 4.5rem)"
    fontWeight: 800
    lineHeight: 1.05
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "Baloo 2, sans-serif"
    fontSize: "clamp(1.6rem, 2.6vw, 2rem)"
    fontWeight: 800
    lineHeight: 1.05
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Baloo 2, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 800
    lineHeight: 1.05
    letterSpacing: "-0.02em"
  body:
    fontFamily: "Nunito, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
    fontFeature: "tnum"
  label:
    fontFamily: "Nunito, sans-serif"
    fontSize: "1rem"
    fontWeight: 750
    lineHeight: 1.5
    fontFeature: "tnum"
  figure:
    fontFamily: "Nunito, sans-serif"
    fontSize: "1.15rem"
    fontWeight: 900
    lineHeight: 1.5
    fontFeature: "tnum"
rounded:
  ribbon: "0.35rem"
  field: "0.75rem"
  control: "0.8rem"
  portrait: "0.85rem"
  card: "1.15rem"
  sheet: "1.5rem"
  panel: "2rem"
  pill: "999px"
spacing:
  2xs: "0.35rem"
  xs: "0.5rem"
  sm: "0.75rem"
  md: "1rem"
  lg: "1.5rem"
  sheet-padding: "clamp(0.9rem, 2vw, 1.65rem)"
  page-padding: "clamp(1.25rem, 3.2vw, 3.1rem)"
  target: "2.75rem"
components:
  button-primary:
    backgroundColor: "{colors.pink}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0.5rem 0.9rem"
    height: "{spacing.target}"
  button-primary-hover:
    backgroundColor: "{colors.pink-hover}"
  button-primary-disabled:
    backgroundColor: "{colors.lilac}"
    textColor: "{colors.muted}"
  button-secondary:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.ink}"
    rounded: "{rounded.control}"
    padding: "0.5rem 0.9rem"
    height: "{spacing.target}"
  button-secondary-hover:
    backgroundColor: "{colors.lilac}"
  button-danger:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.sheet}"
    rounded: "{rounded.control}"
    height: "{spacing.target}"
  button-danger-hover:
    backgroundColor: "{colors.blush}"
    textColor: "{colors.danger}"
  button-danger-outline:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.danger}"
    rounded: "{rounded.control}"
    height: "{spacing.target}"
  button-danger-outline-hover:
    backgroundColor: "{colors.blush}"
  button-quiet:
    textColor: "{colors.focus}"
    rounded: "{rounded.control}"
    height: "{spacing.target}"
  input:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.ink}"
    rounded: "{rounded.field}"
    padding: "0.45rem 0.7rem"
    height: "{spacing.target}"
  sheet:
    backgroundColor: "{colors.sheet}"
    rounded: "{rounded.sheet}"
    padding: "{spacing.sheet-padding}"
  character-card:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.ink}"
    rounded: "{rounded.card}"
    padding: "0.5rem"
    height: "6.5rem"
  character-card-selected:
    backgroundColor: "{colors.lilac}"
  name-plate:
    backgroundColor: "{colors.lilac}"
    textColor: "{colors.lilac-tone}"
    rounded: "{rounded.pill}"
    padding: "0.12em 0.45em"
  chip:
    backgroundColor: "{colors.lilac}"
    textColor: "{colors.lilac-tone}"
    rounded: "{rounded.panel}"
    padding: "0.16rem 0.65rem"
  immunization-status:
    backgroundColor: "{colors.lilac}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    padding: "0.15rem 0.55rem"
  immunization-status-ready:
    backgroundColor: "{colors.sky}"
    textColor: "{colors.ink}"
  immunization-status-late:
    backgroundColor: "{colors.butter}"
    textColor: "{colors.ink}"
  immunization-status-expired:
    backgroundColor: "{colors.blush}"
    textColor: "{colors.danger}"
  immunization-status-done:
    backgroundColor: "{colors.mint}"
    textColor: "{colors.mint-tone}"
  pill-tab:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.panel}"
    padding: "0.45rem 0.7rem"
    height: "{spacing.target}"
  pill-tab-selected:
    backgroundColor: "{colors.lilac}"
  nav-item:
    textColor: "{colors.paper}"
    rounded: "{rounded.control}"
    typography: "{typography.label}"
    height: "{spacing.target}"
  nav-item-active:
    backgroundColor: "{colors.lilac}"
    textColor: "{colors.ink}"
  sidebar-rail:
    backgroundColor: "{colors.ink}"
    width: "5.75rem"
  rail-tooltip:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.paper}"
    typography: "{typography.label}"
    rounded: "{rounded.ribbon}"
    padding: "0.35rem 0.65rem"
  child-dialog:
    backgroundColor: "{colors.sheet}"
    rounded: "{rounded.sheet}"
    width: "30rem"
  immunization-dialog:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.ink}"
    rounded: "{rounded.sheet}"
    padding: "{spacing.sheet-padding}"
    width: "30rem"
  bottom-tabs:
    backgroundColor: "{colors.ink}"
    height: "3.25rem"
  invitation-banner:
    backgroundColor: "{colors.lilac}"
    textColor: "{colors.ink}"
    rounded: "{rounded.control}"
  milestone-ribbon-seen:
    backgroundColor: "{colors.lilac-tone}"
    textColor: "{colors.keyline}"
    rounded: "{rounded.ribbon}"
    width: "2.2rem"
    height: "2.65rem"
  milestone-ribbon-not-seen:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.lilac-tone}"
    rounded: "{rounded.ribbon}"
    width: "2.2rem"
    height: "2.65rem"
  milestone-ribbon-unobserved:
    backgroundColor: "{colors.unobserved-ground}"
    textColor: "{colors.unobserved-ink}"
    rounded: "{rounded.ribbon}"
    width: "2.2rem"
    height: "2.65rem"
  immunization-row:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.ink}"
    padding: "0.85rem 0"
---

# Design System: zegrow

## Overview

**Creative North Star: "The Family Character Catalog"**

Each child is a beloved character in the family's own catalog, not a row in a medical form. The system is a shelf of character goods: soft paper cards with white keylines on a cream ground faintly sprinkled with dots, a deep ink shell that holds the cast, and rounded bubble lettering for every name. Each child owns one ribbon colour, and that colour follows them everywhere: their card, their name plate, their birthday chip, their line and dots on the WHO chart, and their milestone ribbons.

The density is calm. The dashboard is a familiar sidebar, chart and history, but every container is rounded, keylined and gently lifted, so the screen reads as a keepsake rather than a clinical form. Data stays exact: all figures use tabular numerals, the WHO reference curves are drawn in a quiet neutral, and only the child's own line carries colour.

This world replaces the white-card SaaS dashboard with a single blue accent. It came from the owner adopting the catalog challenger `pop-culture-shelf-character-goods-catalog` (Character Goods Catalog).

**Key Characteristics:**
- Cream paper ground (with faint two-tone dot sprinkles) under white-keylined paper sheets.
- An ink sidebar that holds one character card per child.
- One ribbon colour per child, assigned deterministically from the child ID, with a light ground and a saturated tone.
- Code-drawn rounded animal faces (six, inline SVG), never presented as photos.
- Rounded bubble display type for names and headings; rounded body type at 16px; tabular figures everywhere.
- Numbered ribbon tabs for milestones, filled, outlined or greyscale by status.
- One small settle bounce and a short sidebar width transition.

## Colors

A warm cream-and-ink base with one candy-pink action colour and five pastel ribbons, each paired with a deep tone that carries text, lines and filled marks.

### Primary
- **Ribbon Pink** (pink): every primary action, such as "Catat pengukuran", "Simpan" and "Masuk". Text on it is always ink, never white. Hover lightens to **Soft Ribbon Pink** (pink-hover). The brand sparkle in the sidebar also uses it.

### Secondary: the child ribbons
Each ribbon has a light ground and a saturated partner tone. The ground fills the selected card, portrait, name plate, chip and selected pill tab. The tone carries the name-plate text and border, the chart line and dots, filled milestone ribbons, and pill-tab borders.
- **Lilac** (lilac / lilac-tone): the default ribbon, and the ground for the empty panel and disabled buttons.
- **Mint** (mint / mint-tone): also the ground of success notices.
- **Sky** (sky / sky-tone).
- **Butter** (butter / butter-tone).
- **Blush** (blush / blush-tone): also the ground of error notices and the text-selection colour.

### Neutral
- **Cream Paper** (paper): the page ground, and the resting fill of pill tabs.
- **Warm Sheet** (sheet): cards, sheets, inputs and secondary buttons.
- **Keyline White** (keyline): the 2-3px border around every paper surface and character card.
- **Catalog Ink** (ink): all body text, the sidebar shell, the auth intro panel and text on pink.
- **Dusk Muted** (muted): secondary text, dates, measurement labels and chart axis labels.
- **Rose Rule** (line): table rules, list dividers, chart gridlines and the header rule.
- **Control Grey** (control): input, select and pill borders.
- **Reference Slate** (chart-reference): the WHO median and ±2 SD curves. The median is solid and the ±2 SD curves are dashed.
- **Unobserved Grey** (unobserved-ground / unobserved-ink): the greyscale "not yet observed" milestone ribbon.

### Feedback
- **Focus Violet** (focus): the 3px focus outline and link colour on light surfaces. On the ink sidebar the focus colour switches to **Focus Pink** (focus-on-ink).
- **Wine Danger** (danger): field errors, invalid borders, error-notice text and the border and text of outlined danger triggers.

### Named Rules
**The One Ribbon Rule.** A child's ribbon colour is set once on the child's panel and card (as the `--ribbon` and `--ribbon-tone` pair) and every child-owned mark inherits it. Never hand-pick a ribbon colour for a single element.

**The Ink-On-Pink Rule.** Ribbon pink is a ground for ink text, never for white text.

**The Quiet Reference Rule.** The WHO curves are always Reference Slate, and only the child's own line and dots carry colour.

## Typography

**Display Font:** Baloo 2 (with sans-serif fallback), loaded through `next/font` as `--font-display`
**Body Font:** Nunito (with sans-serif fallback), loaded through `next/font` as `--font-body`

**Character:** Bubble lettering on the names and a soft rounded sans for everything else. Together they read like the label on a character toy box, while tabular figures keep every number exact.

### Hierarchy
- **Display** (800, clamp(2.5rem, 5vw, 4.5rem), 1.05): the child's name plate heading and the auth headings. Balanced wrap, breaking anywhere for long names.
- **Headline** (800, clamp(1.6rem, 2.6vw, 2rem), 1.05): section headings in sheets ("Perkembangan", chart and history titles).
- **Title** (800, 1.25rem, 1.05): character names inside cards. Milestone ribbon numerals also use the display face at this size.
- **Body** (400, 16px, 1.5): all running copy, with paragraphs capped at 68ch. The 16px floor is a hard accessibility commitment.
- **Label** (750 to 850, 1rem): form labels, chips, buttons (850) and disclosure summaries (850).

### Named Rules
**The Tabular Everything Rule.** `font-variant-numeric: tabular-nums` is set on the root, so every date, age and measurement aligns. Don't switch it off locally.

**The Bubble Is For Names Rule.** The display face is for name plates, headings, the brand and ribbon numerals. Controls, labels and data stay in the body face. The sidebar's small section headings deliberately use the body face.

## Layout

- **Workspace:** a two-column grid. The ink sidebar is clamp(16.5rem, 21vw, 19rem) wide, sticky, and full viewport height. The content column is padded clamp(1.25rem, 3.2vw, 3.1rem) and capped at 90rem.
- **Workspace card grid:** at 54rem of available workspace content, account and family sheets use 3fr / 2fr columns with top-aligned cards and the 1.5rem panel gap. Page headings span both columns. Akun stacks Profil and Perangkat aktif in the wider left column, with the password card at the top of the right column. The stacked layout keeps the same reading and keyboard order. Keluarga places Undang anggota above Buat keluarga for owners. The measurement editor and upcoming immunizations with fewer than two entries cap at 42rem at the same threshold. Below the threshold, the stacked family page caps at 34.5rem above the mobile breakpoint.
- **Child panel:** the header row holds the name plate, birthday chip and a one-line growth note, with the pink record button on the right. On Catatan, the full-width Pertumbuhan chart sits above Riwayat pengukuran and Perkembangan. History shows the newest measurement first. At 38rem of available sheet content, history uses a table with the secondary toggle at the top right. At narrower widths, the toggle spans the width below the card list.
- **Auth:** a single 61rem panel split 1.15fr / 1fr. The ink intro shows three ribbon-backed animal faces and the form sits on the sheet.
- **Rhythm:** gaps step through 0.35rem, 0.5rem, 0.75rem, 1rem and 1.5rem. Sheets pad at clamp(0.9rem, 2vw, 1.65rem).
- **Targets:** every button, input, select, pill and summary is at least 2.75rem (44px) tall.
- **Breakpoints:** at 48rem or less the workspace and auth panel go single-column, the family switcher and horizontal scroll-snapping character strip (12.9rem cards) sit at the top, navigation tabs sit at the bottom, and the child header sticks to the top with a full-width record button. At 25rem or less the record form drops to one column.

## Elevation & Depth

Depth is soft and ambient: paper sheets sit slightly off the cream ground with a low, ink-tinted diffuse shadow and a white keyline. Character cards on the ink sidebar carry a stronger, darker shadow so they read as objects on a shelf. Selection lifts a card by 0.12rem and deepens its shadow. No surface uses hard offset shadows.

### Shadow Vocabulary
- **Paper** (`box-shadow: 0 5px 18px #2a2f5a13`): sheets and the auth panel, defined as `--shadow`.
- **Shelf** (`box-shadow: 0 3px 9px #0c123f4d`): character cards at rest on the ink sidebar.
- **Shelf Lifted** (`box-shadow: 0 6px 14px #0c123f75`): the selected character card, together with `translateY(-0.12rem)`.

### Named Rules
**The Keyline Rule.** Every paper surface (sheet, auth panel, character card, auth portrait) carries a white keyline (2px, or 3px on the auth panel). A soft shadow without the keyline is not this world.

## Shapes

Everything is rounded, and radius grows with the size of the object: fields at 0.75rem, buttons at 0.8rem, portraits at 0.85rem, character cards at 1.15rem, sheets at 1.5rem and the auth panel at 2rem. Pills (tabs, chips) are fully rounded and name plates use a 999px capsule. Auth portraits are squircles (32%). The one non-round silhouette is the milestone ribbon: a tab with a rounded top (0.35rem) and a notched swallowtail bottom (`clip-path: polygon(0 0, 100% 0, 100% 100%, 50% 85%, 0 100%)`).

## Components

### Buttons
Soft, chunky and confident.
- **Shape:** gently rounded (0.8rem), with a 2.75rem minimum height and width.
- **Primary:** ribbon pink with ink text, weight 850, padding 0.5rem 0.9rem. Hover is soft ribbon pink. Disabled is lilac with muted text and a wait cursor.
- **Secondary:** a warm sheet fill with a control-grey border and ink text. Hover is lilac.
- **Quiet:** a transparent, underlined text action in focus violet. Hover fills lilac with ink text. On the sidebar it is cream text.
- **Danger:** the final confirmation button uses a wine fill with warm sheet text. Hover uses a blush fill with wine text and border. Disabled uses lilac with muted text.
- **Outlined danger:** a confirmation trigger uses a warm sheet fill with wine text and a 1px wine border. Hover and keyboard focus use a blush fill. Keyboard focus also shows the focus-violet outline.
- **Focus:** a 3px focus-violet outline offset 3px (focus pink on the sidebar).

### Chips and Name Plates
- **Name plate:** a capsule in the ribbon ground, with ribbon-tone text and a 1px ribbon-tone border, wrapped around the child's name in the display face (on cards and as the page h1).
- **Birthday / age chip:** a pill in the ribbon ground with ribbon-tone text at weight 800. Inside the selected card it flips to a sheet ground.
- **Status chip:** a lilac pill with lilac-tone text at weight 800 for passive labels like “Terpilih” and “Perangkat ini”. Immunization states pair an outline icon and text label, with waiting in lilac, ready in sky, late in butter, past cutoff in blush with wine text, and recorded doses in the child's ribbon ground and tone. Colour never carries status alone.

### Pill Tabs
- **Style:** a cream pill with a control-grey border and ink text, at least 44px. Used for the metric switch (weight, length, head) and the milestone status radios.
- **State:** hover and selected take the ribbon ground and ribbon-tone border. Selected adds a 1px inset ribbon-tone ring. Milestone status uses native radios (arrow keys work) with the focus outline drawn on the label.

### Cards / Containers
- **Sheet:** a warm sheet fill, 1.5rem radius, 2px white keyline and the paper shadow, padded clamp(0.9rem, 2vw, 1.65rem).
- **Notices:** a mint ground (or a blush ground with wine text for errors), 0.8rem radius.
- **Empty panel:** a lilac ground, 1.5rem radius, with generous clamp padding.

### Inputs / Fields
- **Style:** a warm sheet fill, 1px control-grey border, 0.75rem radius and ink text, at least 2.75rem tall. Selects use a custom chevron and date inputs use an ink calendar icon. Both fall back to native rendering in forced-colours mode.
- **Focus:** the global 3px focus-violet outline with a violet caret.
- **Error:** a wine border (`aria-invalid`) with a wine message at weight 750 beside the field.

### Navigation
- **Sidebar:** the ink shell holds the chick-mark brand, family selector, character cards, add-child action, and primary navigation. Keluar sits at the bottom.
- **Nav item:** Catatan, Imunisasi, Keluarga and Akun use rounded 1.75px outline icons and 44px minimum targets. The current route has a lilac fill, ink text, white keyline and `aria-current="page"`.
- **Rail:** the 5.75rem ink rail keeps the brand mark, child faces, add-child action, navigation and Keluar. Icon-only controls keep an accessible name.
- **Rail tooltip:** show the control name on hover and keyboard focus. Place it outside the rail in an ink bubble with cream text, a 1px white keyline, and a 0.35rem radius.
- **Bottom tabs:** at 48rem or less, four equally wide icon-and-label links—Catatan, Imunisasi, Keluarga and Akun—sit in an ink bar with a bottom safe-area inset. The family selector and child strip stay at the top, with a plus card at the end.

### Dialog and Invitation Banner

- **Add-child dialog:** a warm sheet with a white keyline, paper shadow, ink backdrop, and a labelled heading. A native modal keeps the keyboard on the form and returns focus to its trigger.
- **Destructive confirmation:** a native modal focuses Batal on open. Permanent profile and family deletions require a full name match, ignoring case and surrounding spaces.
- **Immunization record dialog:** the same native sheet and ink backdrop, with date, vaccine and optional note fields. A mint preview names every dose a combination vaccine will record before the save action.
- **Invitation banner:** a lilac notice with ink text and a white keyline. The pink accept action sits beside the message and wraps below it when space is tight.

### Character Card (signature)
The world's signature: each child is a character card. A 4.25rem square portrait in the ribbon ground holds a code-drawn rounded animal face (one of six, picked deterministically from the child ID with one of five ribbons). Next to it sit the name plate, the age chip and the birthday. At rest it is a warm sheet with a white keyline and the shelf shadow. Hover takes the ribbon ground. When selected it lifts, fills with the ribbon ground, turns its portrait and chip to sheet, and gains a 2px ribbon-ground outline offset 2px. On phones the cards line up in a horizontal snap strip.

### Growth Chart
The chart is a canvas filling clamp(15rem, 28vw, 22rem) of height. It has rose-rule gridlines on round 1/2/5×10ⁿ steps and 15px muted axis labels in the body face. The WHO median is a solid line and the ±2 SD curves are dashed (5/4), all 1.3px in Reference Slate. The child's line is 3px in the ribbon tone, with 3.5px dots and a 5.5px latest dot. The legend uses short rounded key bars.

### Milestone Ribbon (signature)
Milestones are numbered ribbon tabs within the selected age band, so the list reads like a collection being filled in. **Seen** is filled with the ribbon tone and a white numeral. **Not seen** is an outline: a ribbon-tone edge around a sheet interior, with a ribbon-tone numeral. **Not yet observed** prints in greyscale (unobserved-ground and unobserved-ink).

### Immunization Schedule
The next-doses sheet leads with up to two entries side by side on desktop and one column on phones. The full schedule also stays in warm-sheet age bands, separated by a fine rose rule. Each row keeps its numbered ribbon, vaccine and timing together; a recorded date sits below. Status and programme tags stay with the dose, while actions move under its details on narrow screens and return to the row on wide screens.

### Motion
The **settle bounce** (`ribbon-settle`, 0.32s, `cubic-bezier(.22, 1, .36, 1)`) adds a lift of 0.24rem with a -2° tilt, then a 0.06rem overshoot, then rest. It plays when a character card becomes selected, when a focused card's face is shown, and when a milestone ribbon is newly marked. It only runs under `prefers-reduced-motion: no-preference`. The sidebar width transitions over 240ms under the same motion preference.

## Do's and Don'ts

### Do:
- **Do** give every child-owned mark the child's ribbon pair through `--ribbon` / `--ribbon-tone` on the child's container (`.ribbon-<name>`).
- **Do** keep primary actions ribbon pink with ink text, at least 2.75rem tall.
- **Do** wrap every paper surface in a white keyline with the soft paper shadow (`0 5px 18px #2a2f5a13`).
- **Do** use Baloo 2 at weight 800 for names and headings, and Nunito at 16px or larger with tabular figures for everything else.
- **Do** draw characters as code-drawn inline SVG animal faces, assigned deterministically, and present them as characters, not photos.
- **Do** keep the WHO curves in Reference Slate (median solid, ±2 SD dashed) so the child's ribbon line is the only colour on the chart.
- **Do** gate the settle bounce and sidebar width transition on `prefers-reduced-motion`.

### Don't:
- **Don't** return to a white-card SaaS dashboard with a single blue accent.
- **Don't** put white text on ribbon pink or on the pastel ribbon grounds. Text on a ribbon ground uses its ribbon tone or ink.
- **Don't** use hard offset shadows or square corners on paper surfaces.
- **Don't** present an animal face as a photo of the child, or invent testimonials, counts or endorsements.
- **Don't** colour the WHO reference curves with a ribbon tone, or alter their values.
- **Don't** drop body text below 16px or touch targets below 44px.
