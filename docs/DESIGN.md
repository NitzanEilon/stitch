---
name: Atelier Editorial
colors:
  surface: '#eefcfd'
  surface-dim: '#cfdddd'
  surface-bright: '#eefcfd'
  surface-container-lowest: '#ffffff'
  surface-container-low: '#e9f6f7'
  surface-container: '#e3f0f1'
  surface-container-high: '#ddebec'
  surface-container-highest: '#d8e5e6'
  on-surface: '#121e1f'
  on-surface-variant: '#43474c'
  inverse-surface: '#263334'
  inverse-on-surface: '#e6f3f4'
  outline: '#74777d'
  outline-variant: '#c4c6cd'
  surface-tint: '#4e6073'
  primary: '#162839'
  on-primary: '#ffffff'
  primary-container: '#2c3e50'
  on-primary-container: '#96a9be'
  inverse-primary: '#b5c8df'
  secondary: '#5e5e5b'
  on-secondary: '#ffffff'
  secondary-container: '#e1dfdb'
  on-secondary-container: '#63635f'
  tertiary: '#56000c'
  on-tertiary: '#ffffff'
  tertiary-container: '#7f0017'
  on-tertiary-container: '#ff8181'
  error: '#ba1a1a'
  on-error: '#ffffff'
  error-container: '#ffdad6'
  on-error-container: '#93000a'
  primary-fixed: '#d1e4fb'
  primary-fixed-dim: '#b5c8df'
  on-primary-fixed: '#091d2e'
  on-primary-fixed-variant: '#36485b'
  secondary-fixed: '#e4e2dd'
  secondary-fixed-dim: '#c8c6c2'
  on-secondary-fixed: '#1b1c19'
  on-secondary-fixed-variant: '#474744'
  tertiary-fixed: '#ffdad8'
  tertiary-fixed-dim: '#ffb3b1'
  on-tertiary-fixed: '#410007'
  on-tertiary-fixed-variant: '#92001c'
  background: '#eefcfd'
  on-background: '#121e1f'
  surface-variant: '#d8e5e6'
typography:
  display-lg:
    fontFamily: Playfair Display
    fontSize: 48px
    fontWeight: '700'
    lineHeight: 56px
    letterSpacing: -0.02em
  display-md:
    fontFamily: Playfair Display
    fontSize: 36px
    fontWeight: '700'
    lineHeight: 44px
  headline-lg:
    fontFamily: Playfair Display
    fontSize: 32px
    fontWeight: '600'
    lineHeight: 40px
  headline-lg-mobile:
    fontFamily: Playfair Display
    fontSize: 24px
    fontWeight: '600'
    lineHeight: 32px
  headline-md:
    fontFamily: Playfair Display
    fontSize: 24px
    fontWeight: '500'
    lineHeight: 32px
  body-lg:
    fontFamily: Inter
    fontSize: 18px
    fontWeight: '400'
    lineHeight: 28px
  body-md:
    fontFamily: Inter
    fontSize: 16px
    fontWeight: '400'
    lineHeight: 24px
  label-md:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: '600'
    lineHeight: 20px
    letterSpacing: 0.05em
  label-sm:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: '500'
    lineHeight: 16px
rounded:
  sm: 0.25rem
  DEFAULT: 0.5rem
  md: 0.75rem
  lg: 1rem
  xl: 1.5rem
  full: 9999px
spacing:
  unit: 4px
  container-max: 1280px
  gutter: 24px
  margin-desktop: 48px
  margin-mobile: 16px
  stack-sm: 8px
  stack-md: 16px
  stack-lg: 32px
---

## Brand & Style

The design system is crafted for a high-end sewing magazine catalog, blending the tactile warmth of a physical workshop with the precision of modern digital curation. It targets enthusiasts and professionals who value craftsmanship, requiring an interface that feels both like a premium coffee-table book and a high-performance database.

The visual style is **Modern Tactile**. It leverages a clean, grid-based structure rooted in editorial design but introduces subtle physical metaphors—soft paper-like surfaces, "stitched" dividers, and layered elevations—to evoke the feeling of handling fabric and patterns. The emotional response is one of organized inspiration: calm, professional, and sophisticated.

## Colors

This design system utilizes a palette inspired by the materials of the trade. 

- **Primary (Tailor Blue):** Used for primary navigation, headings, and high-level structural elements. It provides a grounded, professional anchor.
- **Secondary (Linen & Cream):** These warm neutrals serve as the "canvas." Use the secondary color for page backgrounds and surface containers to reduce eye strain and mimic high-quality paper.
- **Accent (Thread Red):** Reserved strictly for Call-to-Action buttons, critical notifications, and active states that require immediate attention.
- **Status (Extracted/Pending):** Use desaturated versions of green and amber to maintain the sophisticated aesthetic while ensuring functional clarity for pattern processing statuses.

## Typography

The typography strategy follows a "High-Contrast Pairing" model. 

**Playfair Display** is used for all editorial touchpoints—headers, article titles, and magazine names—to establish a classic, literary authority. **Inter** is the functional workhorse, used for all UI elements, pattern metadata, and technical descriptions to ensure maximum legibility at small sizes. 

For labels and technical specs, use `label-md` with uppercase styling to create a clear visual distinction from narrative body text. Ensure all body text maintains a line height of at least 1.5x to preserve the "airy" magazine feel.

## Layout & Spacing

The system uses a **12-column Fixed Grid** for desktop to mimic the structured layout of a printed magazine. Content is centered with a max-width of 1280px.

- **Library Grid:** Magazine covers and pattern cards should follow a 4-column span on desktop, 2-column on tablet, and 1-column on mobile.
- **Rhythm:** Use an 8px base unit for all spatial relationships. 
- **White Space:** Emphasize generous margins (`stack-lg`) between sections to prevent the data-heavy catalog from feeling cluttered. Gutters are fixed at 24px to provide clear breathing room between technical drawings.

## Elevation & Depth

Depth is achieved through **Tonal Layering** and soft, ambient shadows. 

1.  **Base Layer:** The `secondary_color` (Linen) acts as the floor.
2.  **Surface Layer:** Cards and containers use a pure white (`#FFFFFF`) to pop against the linen background.
3.  **Shadows:** Use a "Low-and-Slow" shadow profile: `0 4px 20px rgba(44, 62, 80, 0.08)`. Shadows should feel like the weight of a physical book resting on a table, rather than a floating digital element.
4.  **Interaction:** Upon hover, cards should slightly lift (increase shadow spread) to provide tactile feedback.

## Shapes

The shape language is **Rounded (Level 2)**. 

The 0.5rem (8px) base radius strikes a balance between the precision of a professional tool and the approachable nature of a lifestyle magazine. 
- **Buttons & Inputs:** Follow the 8px standard.
- **Large Cards:** Use `rounded-lg` (16px) to soften the presence of large magazine cover images.
- **Chips/Status Tags:** Use pill-shaped (100px) rounding to distinguish them from interactive buttons.

## Components

- **Buttons:** Primary buttons use `primary_color` with white text. For "Add to Library" or CTAs, use the `tertiary_color`. All buttons should have a subtle 1px inner border to enhance the tactile feel.
- **Pattern Cards:** Feature a high-aspect ratio image of the pattern or cover. The footer of the card should contain a status chip (Extracted/Pending) and metadata in `label-sm`.
- **Filtering Chips:** Use a light grey outline for inactive states and `primary_color` with white text for active states.
- **Input Fields:** Soft cream background with a 1px border in `neutral_color`. On focus, the border shifts to `primary_color`.
- **Status Toggles:** A custom toggle that mimics a physical switch, using `status_success` when "Extracted" is active.
- **Technical Drawings:** Images should be framed in a light-grey container with a subtle "blueprint" grid texture background if possible.