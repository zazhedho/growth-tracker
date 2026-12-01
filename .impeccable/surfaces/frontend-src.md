---
version: 1
slug: "frontend-src"
primary_target: "frontend/src"
related_targets: []
---

# Surface: Catatan Tumbuh dashboard and account screens

**Scope:** `frontend/src`. Covers login, register, forgot and reset password, Google sign-in, profile and security, the family sidebar, the child dashboard (growth chart and measurement history), and milestones.

**Mode:** Operate.

**Audience and task:** two parents. The task they open it for most is reviewing how a child is growing. They also record measurements quickly on a phone. The current design feels too stiff and formal; the owner wants it to feel like "kenangan tumbuh", a growth keepsake.

**Constraints:**
- All copy is in Bahasa Indonesia.
- Accessibility for caregivers of any age: high contrast, at least 16px body text, 44px touch targets.
- No invented claims.
- The WHO curves stay accurate.

**Chosen direction:** the owner adopted the Character Goods Catalog world, a challenger the roll had declined.

**Memorable moment:** each child is a character card with a name plate, birthday chip and note, and owns a ribbon colour that follows them through the chart and the stamps.

**Unresolved:**
- The anti-goals are still unknown, because the owner had not yet seen the whole UI.
- The Google sign-in client ID needs configuring.

## Direction contract

**THESIS:** each child is a beloved character in the family's own catalog, not a row in a medical form. This refuses the white-card SaaS dashboard with a single blue accent.

**OWN-WORLD:**
- Palette:
  - cream ground `#FFF6E8`;
  - ink `#2A2F5A` for text and the sidebar shell;
  - ribbon pink `#FF6BA7` for primary actions;
  - child ribbon colours drawn from lilac `#EDE4FF`, mint `#E6F7EF`, sky `#E3F1FF`, butter `#FFF0B8` and blush `#FFE3EC`, each with a saturated partner tone used for its line and dot.
- Type: a rounded bubble display face for name plates and headings, a rounded body face, tabular figures for data.
- Components: soft paper cards with white keylines, pill tabs and filters, numbered ribbon tabs.

**STORY:** a parent opens the app and recognises their child's character card at once. They read how the child is growing on the WHO curve drawn in the child's ribbon colour. They record a new measurement in one step. Milestones read as a collection being filled in.

**FIRST VIEWPORT:**
- An ink sidebar with the brand and one child card per child (character face, name plate, age chip). The selected card is lifted and outlined in its ribbon colour. Family and account sit at the bottom.
- The main area opens with the child's name plate as a bubble heading, the birthday chip, a one-line note on the latest growth, and a ribbon-pink "Catat pengukuran" button at the right.
- Below that: the WHO chart card with pill tabs for weight, length and head on the left two-thirds, and latest figures plus history on the right.
- On phones the cards become a horizontal strip and the action stays reachable.

**FORM:** Character Goods Catalog (challenger `pop-culture-shelf-character-goods-catalog`, adopted by the owner over the assigned grounded direction 7, the growth passbook). seed:185b29eba7d2d0a7.

**Signature move:** each child is a character card with a code-drawn rounded animal face (assigned deterministically, never claimed as a photo) and one ribbon colour reused across the selection, chart line, dots and milestone ribbons. Milestones are numbered ribbon tabs: a seen milestone takes the ribbon colour, not seen is outlined, and not yet observed prints in greyscale.

**Motion:** one small bounce when a character card takes focus or a milestone is marked. Respect `prefers-reduced-motion`.

**FINISH:** unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance.
